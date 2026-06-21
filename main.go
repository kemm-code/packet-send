package main

import (
	"embed"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"packet-replay/internal/capture"
	"packet-replay/internal/common"
	"packet-replay/internal/config"
	"packet-replay/internal/i18n"
	"packet-replay/internal/server"
	"packet-replay/internal/version"
)

//go:embed all:frontend/dist
var assets embed.FS

// 构建类型，通过构建标签或环境变量设置
var buildType = config.BuildTypeDesktop

// 通过构建标签设置构建类型
// 服务器版本的构建标签在 main_server.go 文件中处理

func main() {
	// 单实例检查
	if err := common.CheckSingleInstance(); err != nil {
		if buildType == config.BuildTypeDesktop {
			// 在桌面版本中，使用提示框显示错误
			common.ShowErrorDialog("应用程序错误", err.Error())
			// 这里我们先退出，因为单实例检查失败意味着已经有一个实例在运行
			os.Exit(1)
		} else {
			// 在服务器版本中，仍然使用 log.Fatalf
			log.Fatalf("%v", err)
		}
	}

	// 先设置默认语言，确保i18n系统初始化
	i18n.SetLanguage(i18n.LangChinese)

	// 加载配置
	// 检查配置文件是否存在
	_, err := os.Stat("config.json")
	configExists := !os.IsNotExist(err)

	cfg, err := config.Load("config.json")
	if err != nil {
		log.Printf("警告: 加载配置文件失败: %v, 使用默认配置", err)
		cfg = config.Default()
	}

	// 根据配置更新语言设置
	if cfg.App.Language == "en" {
		i18n.SetLanguage(i18n.LangEnglish)
	} else {
		i18n.SetLanguage(i18n.LangChinese)
	}
	log.Printf("信息: 语言设置为: %s", cfg.App.Language)

	// 如果配置文件不存在，创建默认配置并写入文件
	if !configExists {
		err = cfg.Save("config.json")
		if err != nil {
			log.Printf("警告: 创建默认配置文件失败: %v", err)
		} else {
			log.Printf("信息: 创建默认配置文件成功: config.json")
		}
	}

	// 创建报文发送器
	sender := capture.NewSender(cfg)

	// 处理信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("Received interrupt signal, shutting down...")

		// 停止发送
		sender.Stop()

		// 释放单实例锁
		common.ReleaseSingleInstance()

		os.Exit(0)
	}()

	// 根据构建类型启动服务
	if buildType == config.BuildTypeServer {
		// 解析命令行参数
		var (
			ip   string
			port int
		)

		flag.StringVar(&ip, "ip", cfg.HTTP.IP, "服务器监听 IP 地址")
		flag.IntVar(&port, "port", cfg.HTTP.Port, "服务器监听端口")
		flag.Parse()

		// 启动 HTTP 服务器
		log.Printf("Running as server mode, starting HTTP server (version: %s)...", version.Version)
		httpServer := server.NewHTTPServer(cfg, sender)
		err = httpServer.Start(ip, port)
		if err != nil {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	} else {
		// 启动 Wails 桌面应用
		log.Printf("Running as desktop mode, starting Wails app (version: %s)...", version.Version)
		app := server.NewApp(cfg, sender)

		// 创建Wails应用
		err = wails.Run(&options.App{
			Title:             cfg.App.Title[cfg.App.Language],
			Width:             cfg.App.Width,
			Height:            cfg.App.Height,
			MinWidth:          800,
			MinHeight:         600,
			DisableResize:     false,
			Fullscreen:        false,
			Frameless:         false,
			StartHidden:       false,
			HideWindowOnClose: false,
			BackgroundColour:  &options.RGBA{R: 27, G: 38, B: 54, A: 1},
			AssetServer: &assetserver.Options{
				Assets: assets,
			},
			Menu:             nil,
			Logger:           nil,
			LogLevel:         logger.DEBUG,
			OnStartup:        app.Startup,
			OnDomReady:       nil,
			OnBeforeClose:    nil,
			OnShutdown:       app.Shutdown,
			WindowStartState: options.Normal,
			Bind: []interface{}{
				app,
			},
			Windows: &windows.Options{
				WebviewIsTransparent:              false,
				WindowIsTranslucent:               false,
				DisableWindowIcon:                 false,
				DisableFramelessWindowDecorations: false,
				WebviewUserDataPath:               "",
				WebviewBrowserPath:                "",
				Theme:                             windows.SystemDefault,
			},
			Mac: &mac.Options{
				TitleBar: &mac.TitleBar{
					TitlebarAppearsTransparent: true,
					HideTitle:                  true,
					HideTitleBar:               false,
					FullSizeContent:            false,
					UseToolbar:                 false,
					HideToolbarSeparator:       true,
				},
				Appearance:           mac.NSAppearanceNameDarkAqua,
				WebviewIsTransparent: true,
				WindowIsTranslucent:  true,
				About: &mac.AboutInfo{
					Title:   cfg.App.Title[cfg.App.Language],
					Message: i18n.T("about.message"),
				},
			},
			Linux: &linux.Options{},
		})

		if err != nil {
			log.Fatal(err)
		}
	}

	// 释放单实例锁
	common.ReleaseSingleInstance()
}
