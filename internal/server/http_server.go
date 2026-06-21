package server

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"packet-replay/internal/capture"
	"packet-replay/internal/config"
	"packet-replay/internal/i18n"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// HTTPServer HTTP 服务器结构体
type HTTPServer struct {
	app *App
}

// NewHTTPServer 创建新的 HTTP 服务器实例
func NewHTTPServer(cfg *config.Config, sender *capture.Sender) *HTTPServer {
	app := NewApp(cfg, sender)
	return &HTTPServer{
		app: app,
	}
}

// unzip 解压 zip 文件到指定目录
func unzip(src, dest string) error {
	// 打开 zip 文件
	reader, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer reader.Close()

	// 确保目标目录存在
	if err := os.MkdirAll(dest, 0755); err != nil {
		return err
	}

	// 遍历 zip 文件中的所有文件
	for _, file := range reader.File {
		// 构建目标文件路径
		path := filepath.Join(dest, file.Name)

		// 确保目录存在
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(path, file.Mode()); err != nil {
				return err
			}
			continue
		}

		// 确保父目录存在
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}

		// 打开 zip 文件中的文件
		srcFile, err := file.Open()
		if err != nil {
			return err
		}

		// 创建目标文件
		destFile, err := os.Create(path)
		if err != nil {
			srcFile.Close()
			return err
		}

		// 复制内容
		if _, err := io.Copy(destFile, srcFile); err != nil {
			srcFile.Close()
			destFile.Close()
			return err
		}

		// 关闭文件
		srcFile.Close()
		destFile.Close()

		// 设置文件权限
		if err := os.Chmod(path, file.Mode()); err != nil {
			return err
		}
	}

	return nil
}

// Start 启动 HTTP 服务器
func (hs *HTTPServer) Start(ip string, port int) error {
	// 检查并解压 dist.zip
	distZip := filepath.Join(".", "dist.zip")
	// 直接解压到当前目录，避免嵌套的 dist 目录
	if _, err := os.Stat(distZip); err == nil {
		log.Println("Found dist.zip, extracting...")
		if err := unzip(distZip, "."); err != nil {
			log.Printf("Error extracting dist.zip: %v", err)
		} else {
			log.Println("dist.zip extracted successfully")
		}
	}

	// 设置 Gin 模式
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建 Gin 路由
	r := gin.Default()

	// 配置 CORS
	r.Use(cors.Default())

	// API 路由组
	api := r.Group("/api")
	{
		// v1 版本路由
		v1 := api.Group("/v1")
		{
			// 获取网络接口列表
			v1.GET("/interfaces", hs.getInterfaces)

			// 获取发送状态
			v1.GET("/stats", hs.getStats)

			// 开始发送数据包
			v1.POST("/start", hs.startSending)

			// 停止发送
			v1.POST("/stop", hs.stopSending)

			// 文件系统操作
			v1.GET("/files", hs.listFiles)

			// 获取配置
			v1.GET("/config", hs.getConfig)

			// 语言设置
			v1.GET("/language", hs.getLanguage)
			v1.POST("/language", hs.setLanguage)
		}
	}

	// 静态文件服务
	tempDistDir := filepath.Join(".", "frontend", "dist")
	if _, err := os.Stat(tempDistDir); os.IsNotExist(err) {
		// 检查当前目录是否有 index.html
		if _, err := os.Stat(filepath.Join(".", "index.html")); err == nil {
			// 如果当前目录有 index.html，使用当前目录
			tempDistDir = "."
		} else {
			// 否则使用 dist 目录
			tempDistDir = filepath.Join(".", "dist")
		}
	}
	// 使用 tempDistDir 作为最终的 distDir
	distDir := tempDistDir

	// 使用 NoRoute 处理器来处理静态文件，避免与 API 路由冲突
	r.NoRoute(func(c *gin.Context) {
		// 获取语言设置
		if langStr := c.Query("lang"); langStr != "" {
			if langStr == "en" {
				i18n.SetLanguage(i18n.LangEnglish)
			} else {
				i18n.SetLanguage(i18n.LangChinese)
			}
		}

		// 尝试从静态文件目录中查找文件
		filePath := filepath.Join(distDir, c.Request.URL.Path)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			// 如果文件不存在，返回 404
			c.JSON(http.StatusNotFound, gin.H{
				"error": i18n.T(i18n.ErrFileNotFound),
			})
			return
		}

		// 提供静态文件
		c.File(filePath)
	})

	// 特别处理根路径，返回 index.html
	r.GET("/", func(c *gin.Context) {
		// 获取语言设置
		if langStr := c.Query("lang"); langStr != "" {
			if langStr == "en" {
				i18n.SetLanguage(i18n.LangEnglish)
			} else {
				i18n.SetLanguage(i18n.LangChinese)
			}
		}

		indexPath := filepath.Join(distDir, "index.html")
		if _, err := os.Stat(indexPath); os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": i18n.T(i18n.ErrIndexFileNotFound),
			})
			return
		}
		c.File(indexPath)
	})

	// 启动服务器
	serverAddr := fmt.Sprintf("%s:%d", ip, port)
	log.Printf("HTTP server started on %s", serverAddr)
	return r.Run(serverAddr)
}

// getInterfaces 获取网络接口列表
func (hs *HTTPServer) getInterfaces(c *gin.Context) {
	// 获取语言设置
	if langStr := c.Query("lang"); langStr != "" {
		if langStr == "en" {
			i18n.SetLanguage(i18n.LangEnglish)
		} else {
			i18n.SetLanguage(i18n.LangChinese)
		}
	}

	devices, err := capture.GetDevices()
	if err != nil {
		log.Printf("Error getting interfaces: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": i18n.T(i18n.ErrGetInterfacesFailed),
			"data":  []string{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error": nil,
		"data":  devices,
	})
}

// getStats 获取发送进度
func (hs *HTTPServer) getStats(c *gin.Context) {
	// 获取语言设置
	if langStr := c.Query("lang"); langStr != "" {
		if langStr == "en" {
			i18n.SetLanguage(i18n.LangEnglish)
		} else {
			i18n.SetLanguage(i18n.LangChinese)
		}
	}

	stats, err := hs.app.GetStats()
	if err != nil {
		log.Printf("Error getting stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": i18n.T(i18n.ErrGetStatsFailed),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// startSending 开始发送数据包
func (hs *HTTPServer) startSending(c *gin.Context) {
	// 获取语言设置
	if langStr := c.Query("lang"); langStr != "" {
		if langStr == "en" {
			i18n.SetLanguage(i18n.LangEnglish)
		} else {
			i18n.SetLanguage(i18n.LangChinese)
		}
	}

	// 解析请求体
	var req struct {
		Interface string                 `json:"interface"`
		Files     []string               `json:"files"`
		Options   map[string]interface{} `json:"options"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": i18n.T(i18n.ErrInvalidRequest),
		})
		return
	}

	// 处理文件路径，使用根目录
	rootDir := hs.app.GetConfig().HTTP.FileSystem.RootDirectory
	if rootDir == "" {
		rootDir = "."
	}

	// 清理根目录路径
	rootDirClean := filepath.Clean(rootDir)

	// 确保根目录是绝对路径
	var err error
	if !filepath.IsAbs(rootDirClean) {
		rootDirClean, err = filepath.Abs(rootDirClean)
		if err != nil {
			log.Printf("Error getting absolute root directory: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": i18n.T(i18n.ErrGetRootDirFailed),
			})
			return
		}
	}

	// 构建完整路径
	var processedFiles []string
	for _, file := range req.Files {
		fullPath := file
		if !filepath.IsAbs(file) {
			fullPath = filepath.Join(rootDir, file)
		}

		// 清理路径，防止路径穿越
		fullPath = filepath.Clean(fullPath)

		// 确保完整路径是绝对路径
		if !filepath.IsAbs(fullPath) {
			fullPath, err = filepath.Abs(fullPath)
			if err != nil {
				log.Printf("Error getting absolute file path: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": i18n.T(i18n.ErrGetFilePathFailed),
				})
				return
			}
		}

		// 检查路径是否在根目录内
		if !strings.HasPrefix(fullPath, rootDirClean) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": i18n.T(i18n.ErrAccessDenied),
			})
			return
		}

		processedFiles = append(processedFiles, fullPath)
	}

	// 开始发送
	err = hs.app.StartSending(req.Interface, processedFiles, req.Options)
	if err != nil {
		log.Printf("Error starting sending: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": i18n.T(i18n.ErrStartSendingFailed),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error": nil,
	})
}

// stopSending 停止发送
func (hs *HTTPServer) stopSending(c *gin.Context) {
	hs.app.StopSending()
	c.JSON(http.StatusOK, gin.H{
		"error": nil,
	})
}

// listFiles 列出文件和文件夹
func (hs *HTTPServer) listFiles(c *gin.Context) {
	// 获取语言设置
	if langStr := c.Query("lang"); langStr != "" {
		if langStr == "en" {
			i18n.SetLanguage(i18n.LangEnglish)
		} else {
			i18n.SetLanguage(i18n.LangChinese)
		}
	}

	// 获取路径参数
	path := c.Query("path")
	if path == "" {
		path = "."
	}

	// 获取根目录
	rootDir := hs.app.GetConfig().HTTP.FileSystem.RootDirectory
	if rootDir == "" {
		rootDir = "."
	}

	// 构建完整路径
	fullPath := path
	if !filepath.IsAbs(path) {
		fullPath = filepath.Join(rootDir, path)
	}

	// 清理路径，防止路径穿越
	fullPath = filepath.Clean(fullPath)

	// 检查路径是否在根目录内
	rootDirClean := filepath.Clean(rootDir)

	// 确保根目录是绝对路径
	var err error
	if !filepath.IsAbs(rootDirClean) {
		rootDirClean, err = filepath.Abs(rootDirClean)
		if err != nil {
			log.Printf("Error getting absolute root directory: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": i18n.T(i18n.ErrGetRootDirFailed),
				"data":  []map[string]interface{}{},
			})
			return
		}
	}

	// 确保完整路径是绝对路径
	if !filepath.IsAbs(fullPath) {
		fullPath, err = filepath.Abs(fullPath)
		if err != nil {
			log.Printf("Error getting absolute file path: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": i18n.T(i18n.ErrGetFilePathFailed),
				"data":  []map[string]interface{}{},
			})
			return
		}
	}

	// 检查路径是否在根目录内
	if !strings.HasPrefix(fullPath, rootDirClean) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": i18n.T(i18n.ErrAccessDenied),
			"data":  []map[string]interface{}{},
		})
		return
	}

	// 列出文件和文件夹
	files, err := os.ReadDir(fullPath)
	if err != nil {
		log.Printf("Error reading directory: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": i18n.T(i18n.ErrListFilesFailed),
			"data":  []map[string]interface{}{},
		})
		return
	}

	// 构建响应数据
	var result []map[string]interface{}
	for _, file := range files {
		info, err := file.Info()
		if err != nil {
			continue
		}

		// 如果是文件，只返回 pcap、pcapng 和 cap 格式的文件
		if !file.IsDir() {
			ext := filepath.Ext(file.Name())
			if ext != ".pcap" && ext != ".pcapng" && ext != ".cap" {
				continue
			}
		}

		fileInfo := map[string]interface{}{
			"name":     file.Name(),
			"path":     filepath.Join(path, file.Name()),
			"isFolder": file.IsDir(),
			"size":     info.Size(),
			"modTime":  info.ModTime().Format("2006-01-02 15:04:05"),
		}
		result = append(result, fileInfo)
	}

	c.JSON(http.StatusOK, gin.H{
		"error": nil,
		"data":  result,
		"path":  path,
	})
}

// getConfig 获取配置
func (hs *HTTPServer) getConfig(c *gin.Context) {
	config := hs.app.GetConfig()
	c.JSON(http.StatusOK, config)
}

// getLanguage 获取当前语言设置
func (hs *HTTPServer) getLanguage(c *gin.Context) {
	result := hs.app.GetLanguage()
	c.JSON(http.StatusOK, result)
}

// setLanguage 设置语言
func (hs *HTTPServer) setLanguage(c *gin.Context) {
	var req struct {
		Language string `json:"language"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": i18n.T(i18n.ErrInvalidRequest),
		})
		return
	}

	result := hs.app.SetLanguage(req.Language)
	if result["error"] != nil {
		c.JSON(http.StatusBadRequest, result)
		return
	}

	c.JSON(http.StatusOK, result)
}
