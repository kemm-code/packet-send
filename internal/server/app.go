package server

import (
	"context"
	"fmt"
	"log"
	"os"

	"packet-replay/internal/capture"
	"packet-replay/internal/common"
	"packet-replay/internal/config"
	"packet-replay/internal/i18n"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App 应用结构体
type App struct {
	cfg        *config.Config
	sender     *capture.Sender
	ctx        context.Context
	cancel     context.CancelFunc
	filePaths  []string        // 要发送的文件或文件夹路径
	runtimeCtx context.Context // Wails运行时上下文
}

// NewApp 创建新的应用实例
func NewApp(cfg *config.Config, sender *capture.Sender) *App {
	ctx, cancel := context.WithCancel(context.Background())
	return &App{
		cfg:    cfg,
		sender: sender,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Startup 应用启动时执行
func (a *App) Startup(ctx context.Context) {
	log.Println("Application started")
	// 保存Wails运行时上下文
	a.runtimeCtx = ctx
}

// Shutdown 应用关闭时执行
func (a *App) Shutdown(ctx context.Context) {
	log.Println("Application shutting down")
	// 停止发送
	a.sender.Stop()
	// 取消上下文
	a.cancel()
}

// GetDevices 获取所有可用的网卡设备
func (a *App) GetDevices() map[string]interface{} {
	devices, err := capture.GetDevices()
	if err != nil {
		return map[string]interface{}{
			"error": err.Error(),
			"data":  []string{},
		}
	}
	return map[string]interface{}{
		"error": nil,
		"data":  devices,
	}
}

// SetDevice 设置发送网卡
func (a *App) SetDevice(device string) error {
	return a.sender.SetDevice(device)
}

// SetFilePaths 设置要发送的文件或文件夹路径
func (a *App) SetFilePaths(paths []string) {
	a.filePaths = paths
}

// StartSending 开始发送数据包
// 接受三个参数：网卡名称、文件路径列表、控制选项
func (a *App) StartSending(interfaceName string, files []string, options map[string]interface{}) error {
	fmt.Printf("StartSending: %s, %v, %v\n", interfaceName, files, options)

	// 检查文件列表是否存在
	if len(files) == 0 {
		return fmt.Errorf("%s", i18n.T(i18n.ErrNoFiles))
	}

	// 保存文件路径
	a.filePaths = files

	// 处理网卡参数
	if interfaceName == "" {
		return fmt.Errorf("%s", i18n.T(i18n.ErrEmptyInterface))
	}
	if err := a.sender.SetDevice(interfaceName); err != nil {
		return fmt.Errorf("%s: %v", i18n.T(i18n.ErrOpenDeviceFailed), err)
	}

	// 处理控制参数
	if err := a.sender.SetControlParams(options); err != nil {
		return fmt.Errorf("%s: %v", i18n.T(i18n.ErrSetControlParams), err)
	}

	// 尝试打开设备，确保设备可以正常使用
	if err := a.sender.OpenDevice(); err != nil {
		return fmt.Errorf("%s: %v", i18n.T(i18n.ErrOpenDeviceFailed), err)
	}

	// 打印回放参数
	fmt.Printf("回放参数:\n")
	fmt.Printf("  - 网卡: %s\n", a.sender.GetDevice())

	// 获取控制参数
	controlParams := options

	// 回放模式
	mode := ""
	if val, ok := controlParams["mode"]; ok {
		if m, ok := val.(string); ok {
			mode = m
		}
	}

	// 依据回放模式打印倍速值，数据包/秒，带宽速率
	switch mode {
	case "multiplier":
		multiplier := 1.0
		if val, ok := controlParams["multiplier"]; ok {
			if m, ok := val.(float64); ok {
				multiplier = m
			}
		}
		fmt.Printf("  - 倍速: %.2f\n", multiplier)
	case "pps":
		pps := 1.0
		if val, ok := controlParams["pps"]; ok {
			if m, ok := val.(float64); ok {
				pps = m
			}
		}
		fmt.Printf("  - 数据包/秒: %.2f\n", pps)
	case "mbps":
		mbps := 1.0
		if val, ok := controlParams["mbps"]; ok {
			if m, ok := val.(float64); ok {
				mbps = m
			}
		}
		fmt.Printf("  - 带宽速率: %.2f Mbps\n", mbps)
	case "topspeed":
		fmt.Printf("  - 最高速度模式\n")
	default:
		return fmt.Errorf("%s: %s", i18n.T(i18n.ErrUnknownMode), mode)
	}

	// 从控制参数中获取循环次数和延迟
	loopCount := 0
	if val, ok := controlParams["loop_count"]; ok {
		if lc, ok := val.(int); ok {
			loopCount = lc
		}
	}
	fmt.Printf("  - 循环次数: %d\n", loopCount)
	if loopCount != 1 {
		loopDelay := 0
		if val, ok := controlParams["loop_delay"]; ok {
			if ld, ok := val.(int); ok {
				loopDelay = ld
			}
		}
		fmt.Printf("  - 循环延迟: %d\n", loopDelay)
	}

	// 设置调试级别
	// common.SetDefaultDebugLevel(common.DebugLevel(3))

	// 重新创建上下文
	a.ctx, a.cancel = context.WithCancel(context.Background())

	// 检查文件和目录参数
	var packetFiles []string

	// 遍历所有参数
	for _, arg := range a.filePaths {
		// 检查路径是否存在
		info, err := os.Stat(arg)
		if os.IsNotExist(err) {
			return fmt.Errorf("%s: %s", i18n.T(i18n.ErrFileNotFound), arg)
		}

		if info.IsDir() {
			// 是目录，递归查找pcap文件
			dirFiles, err := common.FindPcapFiles(arg)
			if err != nil {
				return fmt.Errorf("%s: %v", i18n.T("err_scan_directory_failed"), err)
			}
			packetFiles = append(packetFiles, dirFiles...)
		} else {
			// 是文件，直接添加
			packetFiles = append(packetFiles, arg)
		}
	}

	// 检查是否找到任何pcap文件
	if len(packetFiles) == 0 {
		return fmt.Errorf("%s", i18n.T("err_no_pcap_files_found"))
	}

	// 打印找到的文件
	fmt.Printf("找到 %d 个 pcap文件:\n", len(packetFiles))
	for _, file := range packetFiles {
		fmt.Printf("  - %s\n", file)
	}
	fmt.Printf("将从所有 %d 个文件发送数据包\n", len(packetFiles))

	// 异步发送
	go func() {
		// 发送所有找到的pcap文件
		if err := a.sender.SendPacketsFromFiles(a.ctx, packetFiles...); err != nil {
			fmt.Printf("发送数据包失败: %v", err)
		}
	}()

	return nil
}

// StopSending 停止发送数据包
func (a *App) StopSending() {
	// 取消上下文
	a.cancel()
	// 停止发送
	a.sender.Stop()
	// 重新创建上下文
	a.ctx, a.cancel = context.WithCancel(context.Background())
}

// GetStats 获取发送统计信息
func (a *App) GetStats() (map[string]interface{}, error) {
	packetCount, _, totalBytes, duration, totalPktsSent, totalFailed := a.sender.GetStats()

	// 计算持续时间和速率
	var durationStr string
	var bytesSec int64
	var mbSec int64
	var mbSec100ths int
	var mbSec1000ths int
	var pktsSec int64
	var pktsSec100ths int

	diffUs := int64(duration.Microseconds())
	if diffUs > 0 && packetCount > 0 && totalBytes > 0 {
		var bytesSecX10 int64
		var pktsSecX100 int64

		if totalBytes > 1000*1000*1000 && diffUs > 1000*1000 {
			bytesSecX10 = (totalBytes * 10 * 1000) / (diffUs / 1000)
			pktsSecX100 = (packetCount * 100 * 1000) / (diffUs / 1000) // 移除 int64 转换
		} else {
			bytesSecX10 = (totalBytes * 10 * 1000 * 1000) / diffUs
			pktsSecX100 = (packetCount * 100 * 1000 * 1000) / diffUs // 移除 int64 转换
		}

		bytesSec = bytesSecX10 / 10

		mbSecX1000 := (bytesSec * 8) / 1000
		mbSecX100 := mbSecX1000 / 10
		mbSec = mbSecX1000 / 1000
		mbSec100ths = int(mbSecX100 % 100)
		mbSec1000ths = int(mbSecX1000 % 1000)

		pktsSec = pktsSecX100 / 100
		pktsSec100ths = int(pktsSecX100 % 100)
	}

	loopDuration := a.sender.GetLoopDuration()
	loopDurationUs := int64(loopDuration.Microseconds())
	if loopDurationUs >= 1000*1000 {
		// 大于等于1秒，显示到小数点后3位
		durationStr = fmt.Sprintf("%d.%03d 秒", int(loopDuration.Seconds()), int(loopDuration.Microseconds()/1000))
	} else {
		// 小于1秒，显示到小数点后6位
		durationStr = fmt.Sprintf("0.%06d 秒", int(loopDuration.Microseconds()))
	}

	pktsSecStr := fmt.Sprintf("%d.%02d pps", pktsSec, pktsSec100ths)
	var mbpsStr string
	if mbSec >= 1 {
		mbpsStr = fmt.Sprintf("%d.%02d Mbps", mbSec, mbSec100ths)
	} else {
		mbpsStr = fmt.Sprintf("%d.%03d Mbps", mbSec, mbSec1000ths)
	}

	// 检查发送是否完成
	isCompleted := !a.sender.IsRunning()

	// 获取进度信息
	progressInfo := a.sender.GetProgressInfo()

	// 构建返回结果
	result := map[string]interface{}{
		"packet_count":               totalPktsSent,
		"failed_count":               totalFailed,
		"total_bytes":                totalBytes,
		"duration":                   durationStr,
		"pps":                        pktsSecStr,
		"mbps":                       mbpsStr,
		"is_completed":               isCompleted,
		"current_file":               progressInfo["current_file"],
		"current_file_index":         progressInfo["current_file_index"],
		"total_files":                progressInfo["total_files"],
		"file_progress":              progressInfo["file_progress"],
		"current_file_packets_sent":  progressInfo["current_file_packets_sent"],
		"current_file_total_packets": progressInfo["current_file_total_packets"],
		"packet_progress":            progressInfo["packet_progress"],
		"current_loop":               progressInfo["current_loop"],
		"total_loops":                progressInfo["total_loops"],
		"loop_progress":              progressInfo["loop_progress"],
	}

	return result, nil
}

// UpdateControlParams 更新控制参数
func (a *App) UpdateControlParams(params map[string]interface{}) error {
	return a.sender.SetControlParams(params)
}

// GetControlParams 获取控制参数
func (a *App) GetControlParams() map[string]interface{} {
	return a.sender.GetControlParams()
}

// UpdateConfig 更新配置
func (a *App) UpdateConfig(newConfig map[string]interface{}) error {
	// 保存配置
	return a.cfg.Save("config.json")
}

// GetConfig 获取当前配置
func (a *App) GetConfig() *config.Config {
	return a.cfg
}

// GetLanguage 获取当前语言设置
func (a *App) GetLanguage() map[string]interface{} {
	return map[string]interface{}{
		"error": nil,
		"data": map[string]string{
			"language": a.cfg.App.Language,
		},
	}
}

// SetLanguage 设置语言
func (a *App) SetLanguage(language string) map[string]interface{} {
	// 验证语言值
	if language != "zh" && language != "en" {
		return map[string]interface{}{
			"error": i18n.T("err_invalid_language"),
			"data":  nil,
		}
	}

	// 更新配置
	a.cfg.App.Language = language

	// 保存配置
	if err := a.cfg.Save("config.json"); err != nil {
		log.Printf("Error saving config: %v", err)
		return map[string]interface{}{
			"error": i18n.T("err_save_language_failed"),
			"data":  nil,
		}
	}

	// 设置当前语言
	if language == "en" {
		i18n.SetLanguage(i18n.LangEnglish)
	} else {
		i18n.SetLanguage(i18n.LangChinese)
	}

	// 更新窗口标题
	if a.runtimeCtx != nil {
		runtime.WindowSetTitle(a.runtimeCtx, a.cfg.App.Title[language])
	}

	return map[string]interface{}{
		"error": nil,
		"data": map[string]string{
			"language": language,
		},
	}
}

// 打开单个文件
func (a *App) OpenSingleFile() (string, error) {
	filePath, err := runtime.OpenFileDialog(a.runtimeCtx, runtime.OpenDialogOptions{
		Title:            i18n.T("select_packet_file"),
		DefaultDirectory: "", // 空字符串表示默认目录
		Filters: []runtime.FileFilter{
			{
				DisplayName: i18n.T("packet_files"),
				Pattern:     "*.pcap;*.pcapng;*.cap",
			},
			{
				DisplayName: i18n.T("all_files"),
				Pattern:     "*.*",
			},
		},
	})

	if err != nil {
		return "", fmt.Errorf("%s: %v", i18n.T(i18n.ErrFileSelectionFailed), err)
	}

	return filePath, nil
}

// 打开多个文件或目录
func (a *App) OpenMultipleFiles() ([]string, error) {
	filePaths, err := runtime.OpenMultipleFilesDialog(a.runtimeCtx, runtime.OpenDialogOptions{
		Title: i18n.T("select_packet_files_or_dir"),
		Filters: []runtime.FileFilter{
			{
				DisplayName: i18n.T("packet_files"),
				Pattern:     "*.pcap;*.pcapng;*.cap",
			},
			{
				DisplayName: i18n.T("all_files"),
				Pattern:     "*.*",
			},
		},
	})

	if err != nil {
		return nil, fmt.Errorf("%s: %v", i18n.T(i18n.ErrFileSelectionFailed), err)
	}

	return filePaths, nil
}

// OpenDirectory 打开文件夹选择对话框
func (a *App) OpenDirectory() (string, error) {
	// 配置文件夹选择对话框
	options := runtime.OpenDialogOptions{
		Title: i18n.T("select_folder"),
	}

	// 打开文件夹选择对话框
	path, err := runtime.OpenDirectoryDialog(a.runtimeCtx, options)
	if err != nil {
		return "", err
	}

	return path, nil
}
