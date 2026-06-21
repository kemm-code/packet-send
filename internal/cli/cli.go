package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"packet-replay/internal/capture"
	"packet-replay/internal/common"
	"packet-replay/internal/config"
	"packet-replay/internal/version"
)

// CLI 命令行接口
type CLI struct {
	cfg     *config.Config
	sender  *capture.Sender
	version string
}

// Version 版本号
const Version = version.Version

// NewCLI 创建新的命令行接口
func NewCLI(cfg *config.Config) *CLI {
	sender := capture.NewSender(cfg)
	sender.SetFrontTypeIsGUI(false)
	return &CLI{
		cfg:     cfg,
		sender:  sender,
		version: version.Version,
	}
}

// Run 运行命令行接口
func (c *CLI) Run() error {
	// 解析命令行参数
	var (
		device      string
		multiplier  float64
		pps         int
		mbps        float64
		topspeed    bool
		loopCount   int
		loopDelay   int
		listDevices bool
		printStats  int
		debug       int
		showVersion bool
		truncateMTU bool
		limitSend   int64  // 限制发送的数据包数量
		duration    int    // 限制发送的持续时间（秒）
		senderType  string // 发送器类型：tx-ring, pf-packet, bpf, pcap
		maxSleep    int    // 最大睡眠时间（毫秒），参考 tcpreplay --maxsleep
	)

	// 创建自定义FlagSet
	fs := flag.NewFlagSet("packet-replay-cli", flag.ExitOnError)

	// 定义参数
	fs.StringVar(&device, "i", "", "网卡设备")
	fs.StringVar(&device, "interface", "", "网卡设备")
	fs.Float64Var(&multiplier, "x", 1.0, "倍速模式")
	fs.Float64Var(&multiplier, "multiplier", 1.0, "倍速模式")
	fs.IntVar(&pps, "p", 0, "数据包/秒模式")
	fs.IntVar(&pps, "pps", 0, "数据包/秒模式")
	fs.Float64Var(&mbps, "M", 0.0, "带宽速率模式 (Mbps)")
	fs.Float64Var(&mbps, "mbps", 0.0, "带宽速率模式 (Mbps)")
	fs.BoolVar(&topspeed, "t", false, "最大速度模式")
	fs.BoolVar(&topspeed, "topspeed", false, "最大速度模式")
	fs.IntVar(&loopCount, "l", 1, "循环次数，0表示无限循环")
	fs.IntVar(&loopCount, "loop", 1, "循环次数，0表示无限循环")
	fs.IntVar(&loopDelay, "d", 0, "循环之间的延迟 (ms)")
	fs.IntVar(&loopDelay, "loopdelay", 0, "循环之间的延迟 (ms)")
	fs.BoolVar(&listDevices, "L", false, "列出所有可用的网卡设备")
	fs.BoolVar(&listDevices, "list-nics", false, "列出所有可用的网卡设备")
	fs.IntVar(&printStats, "stats", 0, "打印统计信息的延时秒数 (0=不打印, 1-10=打印间隔)")
	fs.IntVar(&debug, "debug", 0, "调试级别 (0-5)")
	fs.BoolVar(&truncateMTU, "truncate-mtu", false, "数据包超过MTU截断发送")
	fs.BoolVar(&showVersion, "V", false, "显示版本号")
	fs.BoolVar(&showVersion, "version", false, "显示版本号")
	fs.Int64Var(&limitSend, "limit", 0, "限制发送的数据包数量 (0=不限制)")
	fs.IntVar(&duration, "duration", 0, "限制发送的持续时间（秒）(0=不限制)")
	fs.StringVar(&senderType, "sender-type", "", "发送器类型 (tx-ring, pf-packet, bpf, pcap，默认为平台最优)")
	fs.IntVar(&maxSleep, "maxsleep", 0, "最大睡眠时间（毫秒），参考 tcpreplay --maxsleep (0=不限制)")

	// 自定义Usage函数
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "packet-replay-cli - 从 pcap文件中的网络流量重放\n")
		fmt.Fprintf(os.Stderr, "Version: %s\n", c.version)
		fmt.Fprintf(os.Stderr, "Usage:  packet-replay-cli [ -<flag> [<val>] | --<name>[{=| }<val>] ]... <pcap_file(s)> | <pcap_dir(s)>\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		fmt.Fprintf(os.Stderr, "  -i, --interface string   网卡设备\n")
		fmt.Fprintf(os.Stderr, "  -x, --multiplier float   倍速模式 (default 1)\n")
		fmt.Fprintf(os.Stderr, "  -p, --pps int            数据包/秒模式\n")
		fmt.Fprintf(os.Stderr, "  -M, --mbps float         带宽速率模式 (Mbps)\n")
		fmt.Fprintf(os.Stderr, "  -t, --topspeed           最大速度模式\n")
		fmt.Fprintf(os.Stderr, "  -l, --loop int           循环次数，0表示无限循环 (default 1)\n")
		fmt.Fprintf(os.Stderr, "  -d, --loopdelay int      循环之间的延迟 (ms)\n")
		fmt.Fprintf(os.Stderr, "  -L  --list-nics          列出所有可用的网卡设备\n")
		fmt.Fprintf(os.Stderr, "  -V, --version            显示版本号\n")
		fmt.Fprintf(os.Stderr, "      --stats int          打印统计信息的延时秒数 (0=不打印, 1-10=打印间隔) (default 1)\n")
		fmt.Fprintf(os.Stderr, "      --debug int          调试级别 (0-5) (default 0)\n")
		fmt.Fprintf(os.Stderr, "      --truncate-mtu       数据包超过MTU时截断发送 (默认不截断)\n")
		fmt.Fprintf(os.Stderr, "      --limit int          限制发送的数据包数量 (0=不限制)\n")
		fmt.Fprintf(os.Stderr, "      --duration int       限制发送的持续时间（秒）(0=不限制)\n")
		fmt.Fprintf(os.Stderr, "      --sender-type string 发送器类型 (tx-ring, pf-packet, bpf, pcap)\n")
		fmt.Fprintf(os.Stderr, "      --maxsleep int       最大睡眠时间（毫秒），参考 tcpreplay --maxsleep (0=不限制)\n")
	}

	// 解析参数
	fs.Parse(os.Args[1:])

	// 显示版本号
	if showVersion {
		fmt.Printf("packet-replay-cli version %s\n", c.version)
		return nil
	}

	// 获取命令行参数中的文件或目录
	args := fs.Args()
	if len(args) == 0 && !listDevices {
		fs.Usage()
		return fmt.Errorf("未指定 pcap文件或目录")
	}

	// 列出所有可用的网卡设备
	if listDevices {
		devices, err := capture.GetDevices()
		if err != nil {
			return fmt.Errorf("获取网卡设备失败: %v", err)
		}

		fmt.Println("可用的网卡设备:")
		for _, dev := range devices {
			fmt.Printf("  - %s\n", dev)
		}
		return nil
	}

	// 检查网卡设备是否指定
	if device == "" {
		return fmt.Errorf("请使用 -list 列出所有可用的网卡设备")
	}

	// 检查互斥参数
	speedModes := 0
	if multiplier != 1.0 {
		speedModes++
	}
	if pps > 0 {
		speedModes++
	}
	if mbps > 0 {
		speedModes++
	}
	if topspeed {
		speedModes++
	}

	if speedModes > 1 {
		return fmt.Errorf("只能指定一种速度控制模式: multiplier, pps, mbps 或 topspeed")
	}

	// 检查loop参数
	if loopCount < 0 {
		return fmt.Errorf("loop参数必须大于等于0")
	}

	// 检查loopdelay参数
	if loopDelay < 0 {
		return fmt.Errorf("loopdelay参数必须大于等于0")
	}

	// 检查loopdelay参数是否与loop参数一起使用
	if loopDelay > 0 && loopCount <= 1 {
		return fmt.Errorf("loopdelay参数必须与loop参数一起使用，且loop参数必须大于1")
	}

	// 检查stats参数
	if printStats < 0 || printStats > 10 {
		return fmt.Errorf("stats参数必须在0-10之间")
	}

	// 检查debug参数
	if debug < 0 || debug > 5 {
		return fmt.Errorf("debug参数必须在0-5之间")
	}

	// 检查limit参数
	if limitSend < 0 {
		return fmt.Errorf("limit参数必须大于等于0")
	}

	// 检查duration参数
	if duration < 0 {
		return fmt.Errorf("duration参数必须大于等于0")
	}

	// 设置调试级别
	common.SetDefaultDebugLevel(common.DebugLevel(debug))

	// 更新Sender的控制参数
	controlParams := map[string]interface{}{
		"loop_count":     float64(loopCount),
		"loop_delay":     float64(loopDelay),
		"truncate_mtu":   truncateMTU,
		"limit_send":     float64(limitSend),
		"duration":       float64(duration),
		"stats_interval": float64(printStats), // 传递统计间隔
		"max_sleep":      float64(maxSleep),   // 传递最大睡眠时间（毫秒）
	}

	// 根据选择的模式设置速度参数
	if topspeed {
		// 最大速度模式
		controlParams["mode"] = "topspeed"
	} else if pps > 0 {
		// 数据包/秒模式
		controlParams["mode"] = "pps"
		controlParams["pps"] = float64(pps)
	} else if mbps > 0 {
		// 带宽速率模式
		controlParams["mode"] = "mbps"
		controlParams["mbps"] = mbps
	} else {
		// 倍速模式 (默认)
		controlParams["mode"] = "multiplier"
		controlParams["speed"] = multiplier
	}

	c.sender.SetControlParams(controlParams)

	// 设置网卡
	if err := c.sender.SetDevice(device); err != nil {
		return fmt.Errorf("设置网卡失败失败: %v", err)
	}

	// 设置发送器类型（如果指定了）
	if senderType != "" {
		if err := c.sender.SetSenderType(senderType); err != nil {
			return fmt.Errorf("设置发送器类型失败: %v", err)
		}
		fmt.Printf("使用发送器类型: %s\n", senderType)
	}

	// 尝试打开设备，确保设备可以正常使用
	if err := c.sender.OpenDevice(); err != nil {
		return fmt.Errorf("打开网卡设备失败: %v", err)
	}

	// 处理文件和目录参数
	var packetFiles []string

	// 遍历所有参数
	for _, arg := range args {
		// 检查路径是否存在
		info, err := os.Stat(arg)
		if os.IsNotExist(err) {
			return fmt.Errorf("路径不存在: %s", arg)
		}

		if info.IsDir() {
			// 是目录，递归查找pcap文件
			dirFiles, err := common.FindPcapFiles(arg)
			if err != nil {
				return fmt.Errorf("扫描目录失败: %v", err)
			}
			packetFiles = append(packetFiles, dirFiles...)
		} else {
			// 是文件，直接添加
			packetFiles = append(packetFiles, arg)
		}
	}

	// 检查是否找到任何pcap文件
	if len(packetFiles) == 0 {
		return fmt.Errorf("未找到任何pcap文件")
	}

	// 打印找到的文件
	fmt.Printf("找到 %d 个 pcap文件:\n", len(packetFiles))
	for _, file := range packetFiles {
		fmt.Printf("  - %s\n", file)
	}
	fmt.Printf("将从所有 %d 个文件发送数据包\n", len(packetFiles))

	// 处理信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(context.Background())

	// 启动发送
	sendDone := make(chan struct{})
	statsStarted := make(chan struct{})
	var testStartTime time.Time
	go func() {
		// 发送所有找到的pcap文件
		if err := c.sender.SendPacketsFromFilesWithCallback(ctx, func() {
			// 记录发送开始时间
			testStartTime = time.Now()
			// 通知统计打印 goroutine 开始打印
			close(statsStarted)
		}, packetFiles...); err != nil {
			fmt.Printf("发送数据包失败失败: %v", err)
		}
		close(sendDone)
	}()

	// 打印状态（改为基于包触发，不再需要独立的 goroutine）
	// 统计打印现在在发送循环中基于包触发，与 tcpreplay 一致
	if printStats > 0 {
		// 只需要打印 Test start
		go func() {
			<-statsStarted
			fmt.Printf("Test start: %s ...\n", testStartTime.Format("2006-01-02 15:04:05.000000000"))
		}()
	}

	// 等待发送完成或信号
	select {
	case <-sendDone:
		// 发送完成，正常退出
		cancel() // 确保取消context以释放资源
		// 统计信息和 Test complete 已经在 SendPacketsFromFilesWithCallback 中打印
		fmt.Printf("发送完成!\n")
	case <-sigCh:
		// 收到中断信号，停止发送
		fmt.Println("\n收到中断信号，正在关闭...")
		cancel()
		c.sender.Stop()
		// 等待发送 goroutine 完成（会打印统计信息）
		<-sendDone
		// 关闭设备（SendPacketsFromFilesWithCallback 中已经关闭，这里安全检查）
		c.sender.CloseDevice()
	}

	return nil
}
