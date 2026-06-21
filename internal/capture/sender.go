package capture

import (
	"context"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/gopacket/pcap"

	"packet-replay/internal/common"
	"packet-replay/internal/config"
	"packet-replay/internal/netio"
)

// ReplayStats 回放统计信息结构体
type ReplayStats struct {
	bytesSent int64     // 发送的字节数 (atomic)
	pktsSent  int64     // 发送的数据包数 (atomic)
	failed    int64     // 失败的数据包数 (atomic)
	truncated int64     // 截断的数据包数 (atomic)
	startTime time.Time // 开始时间
	endTime   time.Time // 结束时间
}

// Reset 重置统计信息
func (rs *ReplayStats) Reset() {
	rs.bytesSent = 0
	rs.pktsSent = 0
	rs.failed = 0
	rs.truncated = 0
	rs.startTime = time.Time{}
	rs.endTime = time.Time{}
}

// PacketReplay 数据包回放结构体
type PacketReplay struct {
	stats            ReplayStats      // 统计信息
	replayController ReplayController // 回放控制器
	skipPackets      int64            // 跳过的数据包数
	skipLength       int64            // 跳过的字节数
	usePktLen        bool             // 是否使用pkthdr长度
	formatter        common.Formatter // 格式化器
	firstTime        bool             // 是否是第一次发送
	loopStartTime    time.Time        // 循环开始时间
	loopEndTime      time.Time        // 循环结束时间
	totalPktsSent    int              // 总发包数
	totalFailed      int              // 总失败数
}

// Reset 重置数据包回放状态
func (pr *PacketReplay) Reset() {
	pr.stats.Reset()
	pr.replayController.Reset()
	pr.skipPackets = 0
	pr.skipLength = 0
	pr.firstTime = true
}

// Sender 报文发送器
type Sender struct {
	device     string
	senderType string
	sender     common.PacketSender
	isRunning  bool
	mu         sync.RWMutex // 使用读写锁替代互斥锁
	replay     PacketReplay // 数据包回放
	// 控制参数
	loopCount     int   // 循环次数，0表示无限循环
	loopDelay     int   // 循环之间的延迟 (ms)
	mtu           int   // 最大传输单元
	debug         int   // 调试级别，0表示关闭调试，1表示开启调试
	truncateMTU   bool  // 是否在数据包超过MTU时截断发送
	topspeed      bool  // 是否为最高速度模式（性能优化）
	limitSend     int64 // 限制发送的数据包数量（0=不限制）
	duration      int   // 限制发送的持续时间（秒）(0=不限制)
	statsInterval int   // 统计打印间隔（秒），0=不打印
	maxSleep      int   // 最大睡眠时间（毫秒），参考 tcpreplay --maxsleep (0=不限制)

	// 进度信息
	currentFileIndex        int    // 当前发送的文件索引
	totalFiles              int    // 总文件数
	currentFile             string // 当前发送的文件名
	currentFilePacketsSent  int    // 当前文件已发送的数据包数
	currentFileTotalPackets int    // 当前文件的总数据包数
	currentLoop             int    // 当前循环次数
	totalLoops              int    // 总循环次数（0表示无限循环）

	// 配置选项
	frontTypeIsGUI bool // 前端类型是否为GUI（GUI版本需要锁保护，CLI单线程版本可禁用锁提升性能）

	// 统计打印相关
	lastStatsPrintTime time.Time // 上次打印统计的时间
}

// NewSender 创建新的报文发送器
func NewSender(cfg *config.Config) *Sender {
	// 默认创建 CLI 版本控制器（无锁，极致性能）
	// GUI 版本可通过 SetFrontTypeIsGUI(true) 切换
	controller := NewDefaultReplayController(1.0, 0, false) // isGUI=false, 默认CLI无锁版本

	// 默认采用最高速度模式
	controller.SetTopspeed(true)

	return &Sender{
		device:         "",
		senderType:     cfg.Network.SenderType,
		isRunning:      false,
		frontTypeIsGUI: true, // 默认GUI版本需要锁，CLI版本可通过 SetFrontTypeIsGUI(false) 禁用
		// 初始化数据包回放
		replay: PacketReplay{
			stats: ReplayStats{
				bytesSent: 0,
				pktsSent:  0,
				failed:    0,
				truncated: 0,
				startTime: time.Time{},
				endTime:   time.Time{},
			},
			replayController: controller,
			formatter:        common.DefaultFormatterInstance,
			loopStartTime:    time.Time{},
			loopEndTime:      time.Time{},
			totalPktsSent:    0,
			totalFailed:      0,
		},
		// 默认控制参数
		loopCount:   1,    // 执行一次
		loopDelay:   1000, // 1秒延迟
		mtu:         cfg.Network.MTU,
		truncateMTU: false, // 默认不截断MTU
		debug:       0,     // 默认关闭调试
		// 初始化进度信息
		currentFileIndex:        0,
		totalFiles:              0,
		currentFile:             "",
		currentFilePacketsSent:  0,
		currentFileTotalPackets: 0,
		currentLoop:             0,
		totalLoops:              0,
	}
}

// GetDevices 获取所有可用的网卡设备
func GetDevices() ([]string, error) {
	// 使用netio.List()获取详细的网卡信息
	interfaces, err := netio.List()
	if err != nil {
		// 如果出错，返回空切片和nil错误，这样前端至少会显示一个空的下拉列表
		return []string{}, nil
	}

	var deviceNames []string
	for _, iface := range interfaces {
		// 使用描述作为显示名称，如果没有描述则使用名称
		deviceNames = append(deviceNames, iface.Name)
	}
	// deviceNames 排序，确保一致的显示顺序
	sort.Strings(deviceNames)
	return deviceNames, nil
}

// CountPacketsInFile 计算pcap文件中的数据包总数
func CountPacketsInFile(filePath string) (int, error) {
	// 打开pcap文件
	handle, err := pcap.OpenOffline(filePath)
	if err != nil {
		return 0, fmt.Errorf("failed to open pcap file: %v", err)
	}
	defer handle.Close()

	// 使用 ZeroCopyReadPacketData 避免 gopacket 通道和 Packet 分配开销
	count := 0
	for {
		_, _, err := handle.ZeroCopyReadPacketData()
		if err != nil {
			break
		}
		count++
	}

	return count, nil
}

// SetDevice 设置发送网卡
func (s *Sender) SetDevice(deviceDescription string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 如果正在运行，先停止
	if s.isRunning {
		return fmt.Errorf("正在运行，无法修改网卡设备")
	}

	// 关闭旧的handle
	if s.sender != nil {
		s.sender.Close()
		s.sender = nil
	}

	// 根据描述找到对应的网卡名称
	interfaces, err := netio.List()
	if err != nil {
		return err
	}

	var deviceName string
	for _, iface := range interfaces {
		if iface.Description == deviceDescription || iface.Name == deviceDescription {
			deviceName = iface.Name
			break
		}
	}

	if deviceName == "" {
		return fmt.Errorf("device not found: %s", deviceDescription)
	}

	s.device = deviceName
	return nil
}

// SetSenderType 设置发送器类型
func (s *Sender) SetSenderType(senderType string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 如果正在运行，不允许修改
	if s.isRunning {
		return fmt.Errorf("正在运行，无法修改发送器类型")
	}

	// 验证发送器类型
	validTypes := map[string]bool{
		"tx-ring":   true,
		"pf-packet": true,
		"bpf":       true,
		"pcap":      true,
	}

	if !validTypes[senderType] {
		return fmt.Errorf("invalid sender type: %s (valid: tx-ring, pf-packet, bpf, pcap)", senderType)
	}

	s.senderType = senderType
	return nil
}

// OpenDevice 打开网卡设备
func (s *Sender) OpenDevice() error {
	if s.device == "" {
		return fmt.Errorf("no device selected")
	}

	sender, err := common.NewPacketSender(s.device, s.mtu, s.senderType)
	if err != nil {
		return fmt.Errorf("failed to open device %s: %v", s.device, err)
	}

	s.sender = sender
	return nil
}

// CloseDevice 关闭网卡设备
func (s *Sender) CloseDevice() error {
	if s.sender != nil {
		if err := s.sender.Close(); err != nil {
			return err
		}
		s.sender = nil
	}
	return nil
}

// SendPacket 发送单个数据包
func (s *Sender) SendPacket(data []byte) (int, error) {
	// // 记录开始时间
	// startTime := time.Now()
	// defer func() {
	// 	// 记录结束时间并打印耗时
	// 	endTime := time.Now()
	// 	duration := endTime.Sub(startTime)
	// 	common.Dbg1("SendPacket took: %v, packet size: %d bytes", duration, len(data))
	// }()

	if s.sender == nil {
		if err := s.OpenDevice(); err != nil {
			return 0, err
		}
	}

	// 检查数据包大小是否超过MTU
	pktLen := len(data)
	if pktLen > s.mtu {
		if s.truncateMTU {
			// 截断数据包到MTU大小
			// 注意：这会破坏数据包的完整性，但至少可以发送
			fmt.Printf("警告: 数据包大小超过MTU大小，数据包长 %d bytes, MTU: %d bytes，截断后继续发送\n", len(data), s.mtu)
			data = data[:s.mtu]
			pktLen = s.mtu
			s.replay.stats.truncated++
		} else {
			// 不截断，直接返回错误
			return 0, fmt.Errorf("错误：数据包大小超过MTU大小，数据包长 %d bytes, MTU: %d bytes", len(data), s.mtu)
		}
	}

	// 参考tcpreplay的实现，添加重试机制
	for attempt := 0; attempt < 3; attempt++ {
		err := s.sender.Send(data)
		if err == nil {
			// 发送成功
			return pktLen, nil
		}

		// 检查是否是可重试的错误
		errStr := err.Error()
		if strings.Contains(errStr, "EAGAIN") || strings.Contains(errStr, "ENOBUFS") {
			// 缓冲区满或达到物理速度限制，重试
			time.Sleep(1 * time.Millisecond)
			continue
		}

		// 其他错误，直接返回
		return 0, err
	}

	// 多次重试后仍然失败
	return 0, fmt.Errorf("发送数据包失败，多次重试后仍然失败\n")
}

// Stop 停止发送
// 注意：只设置状态，不关闭设备
// 关闭设备由调用方在打印完统计信息后调用 CloseDevice()
func (s *Sender) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 只设置状态，不关闭 sender
	s.isRunning = false
	s.replay.stats.endTime = time.Now() // 设置endTime为当前时间
}

// SetDebug 设置调试级别
func (s *Sender) SetDebug(debug int) {
	s.debug = debug
}

// SetFrontTypeIsGUI 设置前端类型是否为GUI
// GUI 版本：设置为 true，启用锁保护保证线程安全
// CLI 版本：设置为 false，禁用锁提升性能
func (s *Sender) SetFrontTypeIsGUI(isGUI bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 如果已经设置过相同的值，不需要重新创建
	if s.frontTypeIsGUI == isGUI {
		return
	}

	s.frontTypeIsGUI = isGUI

	// 重新创建控制器以匹配前端类型
	// 保留当前的模式设置
	mode, params := s.replay.replayController.GetCurrentMode()

	var newController ReplayController
	if isGUI {
		// GUI 版本：线程安全
		newController = NewGUIReplayController(1.0, 0)
	} else {
		// CLI 版本：极致性能
		newController = NewCLIReplayController(1.0, 0)
	}

	// 恢复模式设置
	switch mode {
	case "multiplier":
		if speed, ok := params["speed"].(float64); ok {
			newController.SetReplaySpeed(speed)
		}
	case "pps":
		if pps, ok := params["pps"].(float64); ok {
			newController.SetPPS(pps)
		}
	case "mbps":
		if mbps, ok := params["mbps"].(float64); ok {
			newController.SetMbps(mbps)
		}
	case "topspeed":
		newController.SetTopspeed(true)
	}

	s.replay.replayController = newController
}

// GetStats 获取发送统计信息
func (s *Sender) GetStats() (int64, int64, int64, time.Duration, int, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 如果startTime是零值，返回0作为持续时间
	var duration time.Duration
	if !s.replay.stats.startTime.IsZero() {
		// 发送已完成，使用endTime或当前时间
		if !s.replay.stats.endTime.IsZero() {
			duration = s.replay.stats.endTime.Sub(s.replay.stats.startTime)
		} else {
			// 如果endTime为零值，使用当前时间
			duration = time.Since(s.replay.stats.startTime)
		}
	}
	return s.replay.stats.pktsSent, s.replay.stats.failed, s.replay.stats.bytesSent, duration, s.replay.totalPktsSent, s.replay.totalFailed
}

func (s *Sender) GetLoopDuration() time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 如果startTime是零值，返回0作为持续时间
	if s.loopCount > 1 || s.loopCount == 0 {
		var duration time.Duration
		if !s.replay.loopStartTime.IsZero() {
			// 发送已完成，使用endTime或当前时间
			if !s.replay.loopEndTime.IsZero() {
				duration = s.replay.loopEndTime.Sub(s.replay.loopStartTime)
			} else {
				// 如果endTime为零值，使用当前时间
				duration = time.Since(s.replay.loopStartTime)
			}
		}
		return duration
	} else {
		// 如果startTime是零值，返回0作为持续时间
		var duration time.Duration
		if !s.replay.stats.startTime.IsZero() {
			// 发送已完成，使用endTime或当前时间
			if !s.replay.stats.endTime.IsZero() {
				duration = s.replay.stats.endTime.Sub(s.replay.stats.startTime)
			} else {
				// 如果endTime为零值，使用当前时间
				duration = time.Since(s.replay.stats.startTime)
			}
		}
		return duration
	}
}

// GetStatsString 获取格式化的发送统计信息
func (s *Sender) GetStatsString() string {
	s.mu.RLock()
	startTime := s.replay.stats.startTime
	endTime := s.replay.stats.endTime
	packetCount := s.replay.stats.pktsSent
	totalBytes := s.replay.stats.bytesSent
	failed := s.replay.stats.failed
	truncated := s.replay.stats.truncated
	s.mu.RUnlock()

	// 如果 endTime 是零值，使用当前时间
	if endTime.IsZero() {
		endTime = time.Now()
	}

	// 计算时间差
	diff := endTime.Sub(startTime)

	var durationStr string
	var bytesSec int64
	var bytesSec10ths int
	var mbSec int64
	var mbSec100ths int
	var mbSec1000ths int
	var pktsSec int64
	var pktsSec100ths int

	// diff 已经在前面定义
	diffUs := int64(diff.Microseconds())
	// common.Dbg4("diffUs: %d", diffUs)

	// 防御性检查：如果时间差为负数或零，使用最小值
	if diffUs <= 0 {
		diffUs = 1 // 避免除零错误
	}

	if diffUs > 0 && packetCount > 0 && totalBytes > 0 {
		var bytesSecX10 int64
		var pktsSecX100 int64

		if totalBytes > 1000*1000*1000 && diffUs > 1000*1000 {
			bytesSecX10 = (totalBytes * 10 * 1000) / (diffUs / 1000)
			pktsSecX100 = (int64(packetCount) * 100 * 1000) / (diffUs / 1000)
		} else {
			bytesSecX10 = (totalBytes * 10 * 1000 * 1000) / diffUs
			pktsSecX100 = (int64(packetCount) * 100 * 1000 * 1000) / diffUs
		}

		bytesSec = bytesSecX10 / 10
		bytesSec10ths = int(bytesSecX10 % 10)

		mbSecX1000 := (bytesSec * 8) / 1000
		mbSecX100 := mbSecX1000 / 10
		mbSec = mbSecX1000 / 1000
		mbSec100ths = int(mbSecX100 % 100)
		mbSec1000ths = int(mbSecX1000 % 1000)

		pktsSec = pktsSecX100 / 100
		pktsSec100ths = int(pktsSecX100 % 100)
	}

	if diffUs >= 1000*1000 {
		// 大于等于1秒，显示到小数点后2位（与tcpreplay一致）
		seconds := int64(diff.Seconds())
		microseconds := diff.Microseconds() % 1000000 // 取微秒的小数部分
		centiseconds := microseconds / 10000          // 百分之一秒（10ms精度）
		durationStr = fmt.Sprintf("%d.%02d", seconds, centiseconds)
	} else {
		// 小于1秒，显示到小数点后3位（毫秒精度）
		microseconds := diff.Microseconds()
		milliseconds := microseconds / 1000
		durationStr = fmt.Sprintf("0.%03d", milliseconds)
	}

	var ratedStr string
	if mbSec >= 1 {
		ratedStr = fmt.Sprintf("%d.%d Bps, %d.%02d Mbps, %d.%02d pps",
			bytesSec, bytesSec10ths, mbSec, mbSec100ths, pktsSec, pktsSec100ths)
	} else {
		ratedStr = fmt.Sprintf("%d.%d Bps, %d.%03d Mbps, %d.%02d pps",
			bytesSec, bytesSec10ths, mbSec, mbSec1000ths, pktsSec, pktsSec100ths)
	}

	result := fmt.Sprintf("实际发送: %d 个数据包 (%d 字节) 在 %s 秒内\n速率: %s",
		packetCount, totalBytes, durationStr, ratedStr)

	if failed > 0 {
		result += fmt.Sprintf("\n发送失败数据包: %d", failed)
	}
	if truncated > 0 {
		result += fmt.Sprintf("\n数据包超过MTU截断发送: %d", truncated)
	}

	return result
}

// SetControlParams 设置控制参数
func (s *Sender) SetControlParams(params map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 处理速度控制模式
	if mode, ok := params["mode"].(string); ok {
		switch mode {
		case "multiplier":
			if speed, ok := params["speed"].(float64); ok {
				s.replay.replayController.SetReplaySpeed(speed)
			}
			// 设置 maxSleep
			if maxSleep, ok := params["max_sleep"].(float64); ok {
				s.replay.replayController.SetMaxSleep(int(maxSleep))
			}
			s.topspeed = false
		case "pps":
			if pps, ok := params["pps"].(float64); ok {
				s.replay.replayController.SetPPS(pps)
			}
			s.topspeed = false
		case "mbps":
			if mbps, ok := params["mbps"].(float64); ok {
				s.replay.replayController.SetMbps(mbps)
			}
			s.topspeed = false
		case "topspeed":
			s.replay.replayController.SetTopspeed(true)
			s.topspeed = true // 设置 topspeed 标志用于性能优化
		default:
			return fmt.Errorf("未知模式: %s", mode)
		}
	}

	// 处理其他控制参数
	if loopCount, ok := params["loop_count"].(float64); ok {
		s.loopCount = int(loopCount)
	}
	if loopDelay, ok := params["loop_delay"].(float64); ok {
		s.loopDelay = int(loopDelay)
	}
	if mtu, ok := params["mtu"].(float64); ok {
		s.mtu = int(mtu)
	}
	if truncateMTU, ok := params["truncate_mtu"].(bool); ok {
		s.truncateMTU = truncateMTU
	}
	if limitSend, ok := params["limit_send"].(float64); ok {
		s.limitSend = int64(limitSend)
	}
	if duration, ok := params["duration"].(float64); ok {
		s.duration = int(duration)
	}
	if statsInterval, ok := params["stats_interval"].(float64); ok {
		s.statsInterval = int(statsInterval)
	}
	if maxSleep, ok := params["max_sleep"].(float64); ok {
		s.maxSleep = int(maxSleep)
	}

	return nil
}

// GetControlParams 获取控制参数
func (s *Sender) GetControlParams() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 获取当前回放模式和参数
	mode, modeParams := s.replay.replayController.GetCurrentMode()

	// 构建返回结果
	params := map[string]interface{}{
		"mode":         mode,
		"loop_count":   s.loopCount,
		"loop_delay":   s.loopDelay,
		"mtu":          s.mtu,
		"truncate_mtu": s.truncateMTU,
	}

	// 添加模式特定的参数
	for k, v := range modeParams {
		params[k] = v
	}

	return params
}

// PrintDeviceStats 打印设备级别的统计信息（类似 tcpreplay 格式）
func (s *Sender) PrintDeviceStats() {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 获取底层发送器的统计信息
	if s.sender == nil {
		return
	}

	stats := s.sender.GetStats()
	if stats == nil {
		return
	}

	// 打印设备统计信息（格式与 tcpreplay 一致）
	fmt.Printf("\nStatistics for network device: %s\n", s.device)
	fmt.Printf("        Successful packets:        %d\n", stats.PacketsSent)
	fmt.Printf("        Failed packets:            %d\n", stats.PacketsFailed)
	fmt.Printf("        Truncated packets:         %d\n", stats.TruncPackets)
	fmt.Printf("        Retried packets (ENOBUFS): %d\n", stats.RetryENOBUFS)
	fmt.Printf("        Retried packets (EAGAIN):  %d\n", stats.RetryEAGAIN)
}

// GetDevice 获取当前使用的网卡
func (s *Sender) GetDevice() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.device
}

// IsRunning 获取发送状态
func (s *Sender) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.isRunning
}

// ShouldPrintStats 检查是否应该打印统计信息（基于时间间隔）
// 参考 tcpreplay 实现：在每个包发送后检查是否超过了统计间隔
func (s *Sender) ShouldPrintStats() bool {
	if s.statsInterval <= 0 {
		return false
	}

	// CLI 版本（frontTypeIsGUI=false）：单线程，不需要锁
	// GUI 版本（frontTypeIsGUI=true）：多线程，需要锁保护
	var lastPrint time.Time
	var startTime time.Time
	if s.frontTypeIsGUI {
		s.mu.RLock()
		lastPrint = s.lastStatsPrintTime
		startTime = s.replay.stats.startTime
		s.mu.RUnlock()
	} else {
		lastPrint = s.lastStatsPrintTime
		startTime = s.replay.stats.startTime
	}

	// 如果还没有开始时间，不打印
	if startTime.IsZero() {
		return false
	}

	// 如果是第一次打印（lastPrint 为零值），检查是否已经过了一个统计间隔
	// 从 startTime 开始计算，确保至少经过 statsInterval 秒
	if lastPrint.IsZero() {
		elapsed := time.Since(startTime)
		return elapsed >= time.Duration(s.statsInterval)*time.Second
	}

	// 检查是否超过了统计间隔（从 lastPrint 开始计算）
	elapsed := time.Since(lastPrint)
	return elapsed >= time.Duration(s.statsInterval)*time.Second
}

// PrintStatsIfNeeded 如果需要打印统计，则打印并更新时间
// 返回是否打印了统计
func (s *Sender) PrintStatsIfNeeded() bool {
	if !s.ShouldPrintStats() {
		return false
	}

	// CLI 版本（frontTypeIsGUI=false）：单线程，不需要锁
	// GUI 版本（frontTypeIsGUI=true）：多线程，需要锁保护
	if s.frontTypeIsGUI {
		s.mu.Lock()
		// 在检查通过时立即记录 endTime，确保统计时间精确
		s.replay.stats.endTime = time.Now()
		s.lastStatsPrintTime = s.replay.stats.endTime
		s.mu.Unlock()
	} else {
		// 在检查通过时立即记录 endTime，确保统计时间精确
		s.replay.stats.endTime = time.Now()
		s.lastStatsPrintTime = s.replay.stats.endTime
	}

	// 打印统计信息（使用已记录的 endTime）
	fmt.Printf("%s\n", s.GetStatsString())
	return true
}

// GetProgressInfo 获取进度信息
func (s *Sender) GetProgressInfo() map[string]interface{} {
	// 仅GUI版本支持进度信息查询
	if !s.frontTypeIsGUI {
		return map[string]interface{}{
			"error": "仅支持GUI模式",
		}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	// 计算文件进度
	fileProgress := 0.0
	if s.totalFiles > 0 {
		fileProgress = float64(s.currentFileIndex) / float64(s.totalFiles) * 100
	}

	// 计算当前文件的数据包进度
	packetProgress := 0.0
	if s.currentFileTotalPackets > 0 {
		packetProgress = float64(s.currentFilePacketsSent) / float64(s.currentFileTotalPackets) * 100
	}

	// 计算循环进度
	loopProgress := 0.0
	if s.totalLoops > 0 {
		loopProgress = float64(s.currentLoop) / float64(s.totalLoops) * 100
	}

	return map[string]interface{}{
		"current_file":               s.currentFile,
		"current_file_index":         s.currentFileIndex,
		"total_files":                s.totalFiles,
		"file_progress":              fileProgress,
		"current_file_packets_sent":  s.currentFilePacketsSent,
		"current_file_total_packets": s.currentFileTotalPackets,
		"packet_progress":            packetProgress,
		"current_loop":               s.currentLoop,
		"total_loops":                s.totalLoops,
		"loop_progress":              loopProgress,
	}
}

// SendPacketsFromSingleFile 从单个pcap文件中读取并发送数据包
func (s *Sender) SendPacketsFromSingleFile(ctx context.Context, filePath string) error {
	// 打开pcap文件
	handle, err := pcap.OpenOffline(filePath)
	if err != nil {
		return fmt.Errorf("打开报文文件失败: %v", err)
	}
	defer handle.Close()

	// 加速机制相关变量
	pktNum := int64(0)
	pktLen := 0
	now_is_now := true
	now := time.Now()

	// 性能优化：外部传递 nowNs，模仿 tcpreplay 的时间传递机制
	// tcpreplay: 循环前获取一次 now，睡眠后更新 now，下一个包使用更新后的 now
	nowNs := common.GetMonotonicTime()

	// 性能优化：使用局部变量缓存统计信息，减少锁竞争
	// 在单线程发送循环中，直接操作局部变量，避免每次发包都加锁
	localBytesSent := int64(0)
	localPktsSent := int64(0)
	localFailed := int64(0)

	// 使用 ZeroCopyReadPacketData 直接读取数据包（避免 gopacket 通道和 Packet 对象分配开销）
	for {
		data, ci, err := handle.ZeroCopyReadPacketData()
		if err != nil {
			if err == io.EOF {
				break
			}
			// 其他读取错误，退出循环
			break
		}

		select {
		case <-ctx.Done():
			// context 被取消是正常退出（如 Ctrl+C 或 duration 限制）
			common.Dbg1("context canceled at packet %d", pktNum)
			return nil
		default:
			now_is_now = false
			pktNum++

			// 参考 tcpreplay 实现：在进入发送循环前设置 startTime
			if s.replay.firstTime {
				if s.frontTypeIsGUI {
					s.mu.Lock()
				}
				s.replay.firstTime = false
				s.replay.stats.startTime = now
				if s.frontTypeIsGUI {
					s.mu.Unlock()
				}
			}

			if s.replay.usePktLen {
				pktLen = ci.CaptureLength
			} else {
				pktLen = ci.Length
			}

			// 性能优化：topspeed 模式下完全跳过时间控制和 ShouldSkipPacket 检查
			if !s.topspeed {
				// tcpreplay skip_packets 加速机制
				shouldSkipTimeCalc := s.replay.replayController.ShouldSkipPacket()
				if !shouldSkipTimeCalc {
					packetTime := ci.Timestamp

					var newNowNs int64
					now_is_now, now, newNowNs, err = s.replay.replayController.ControlReplay(packetTime, pktLen,
						s.replay.stats.endTime, s.replay.stats.startTime, now, nowNs)
					if err != nil {
						fmt.Printf("Error controlling replay: %v", err)
					}
					if newNowNs > 0 {
						nowNs = newNowNs
					}
				}
			}

			// 发送数据包
			sendFailed := false
			sendPktLen := 0

			if !s.topspeed {
				if sendPktLen, err = s.SendPacket(data); err != nil {
					sendFailed = true
					fmt.Printf("%v\n", err)
				}

				// 记录发送后时间（参考 tcpreplay 使用发送后时间计算下一次）
				nowNs = common.GetMonotonicTime()
				s.replay.replayController.UpdateSendTime(nowNs)
			} else {
				// topspeed 模式：直接发送，不记录时间
				if sendPktLen, err = s.SendPacket(data); err != nil {
					sendFailed = true
					fmt.Printf("%v\n", err)
				}
			}

			// 性能优化：更新局部统计变量（无锁）
			if sendFailed {
				localFailed++
			} else {
				localBytesSent += int64(sendPktLen)
				localPktsSent++
			}

			// 性能优化：定期同步局部统计到结构体（仅在需要时加锁）
			statsPrinted := false
			if s.statsInterval > 0 {
				if s.frontTypeIsGUI {
					s.mu.Lock()
				}
				s.replay.stats.bytesSent += localBytesSent
				s.replay.stats.pktsSent += localPktsSent
				s.replay.stats.failed += localFailed
				s.replay.totalPktsSent += int(localPktsSent)
				s.replay.totalFailed += int(localFailed)
				s.currentFilePacketsSent += int(localPktsSent)
				localBytesSent = 0
				localPktsSent = 0
				localFailed = 0
				if s.frontTypeIsGUI {
					s.mu.Unlock()
				}

				statsPrinted = s.PrintStatsIfNeeded()
			}

			// 检查 limit_send 限制
			if s.limitSend > 0 {
				var totalSent int64
				if s.frontTypeIsGUI {
					s.mu.RLock()
					totalSent = s.replay.stats.pktsSent
					s.mu.RUnlock()
				} else {
					totalSent = s.replay.stats.pktsSent
				}

				if totalSent >= s.limitSend {
					fmt.Printf("达到发送数量限制: %d\n", s.limitSend)
					if s.frontTypeIsGUI {
						s.mu.Lock()
					}
					s.replay.stats.bytesSent += localBytesSent
					s.replay.stats.pktsSent += localPktsSent
					s.replay.stats.failed += localFailed
					s.replay.totalPktsSent += int(localPktsSent)
					s.replay.totalFailed += int(localFailed)
					s.currentFilePacketsSent += int(localPktsSent)
					if s.frontTypeIsGUI {
						s.mu.Unlock()
					}
					return nil
				}
			}

			// 更新 now 和 endTime
			if !now_is_now && !statsPrinted && !s.topspeed {
				now = time.Now()
				s.mu.Lock()
				s.replay.stats.endTime = now
				s.mu.Unlock()
			}

			// 检查 duration 限制
			if s.duration > 0 {
				var startTime time.Time
				if s.frontTypeIsGUI {
					s.mu.RLock()
					startTime = s.replay.stats.startTime
					s.mu.RUnlock()
				} else {
					startTime = s.replay.stats.startTime
				}
				if !startTime.IsZero() {
					elapsed := time.Since(startTime)
					if elapsed >= time.Duration(s.duration)*time.Second {
						fmt.Printf("达到发送时间限制: %d 秒\n", s.duration)
						if s.frontTypeIsGUI {
							s.mu.Lock()
						}
						s.replay.stats.bytesSent += localBytesSent
						s.replay.stats.pktsSent += localPktsSent
						s.replay.stats.failed += localFailed
						s.replay.totalPktsSent += int(localPktsSent)
						s.replay.totalFailed += int(localFailed)
						s.currentFilePacketsSent += int(localPktsSent)
						if s.statsInterval > 0 {
							s.replay.stats.endTime = time.Now()
							if s.frontTypeIsGUI {
								s.mu.Unlock()
							}
							fmt.Printf("%s\n", s.GetStatsString())
						} else {
							if s.frontTypeIsGUI {
								s.mu.Unlock()
							}
						}
						return nil
					}
				}
			}
		}
	}
	// 循环结束前，同步剩余的局部统计到结构体
	// 注意：即使 localPktsSent 为 0，也需要同步（可能之前已经同步过了，但要确保一致性）
	// common.Dbg1("Final sync: localPktsSent=%d, localBytesSent=%d", localPktsSent, localBytesSent)
	if s.frontTypeIsGUI {
		s.mu.Lock()
	}
	s.replay.stats.bytesSent += localBytesSent
	s.replay.stats.pktsSent += localPktsSent
	s.replay.stats.failed += localFailed
	s.replay.totalPktsSent += int(localPktsSent)
	s.replay.totalFailed += int(localFailed)
	s.currentFilePacketsSent += int(localPktsSent)
	if s.frontTypeIsGUI {
		s.mu.Unlock()
	}
	s.replay.stats.endTime = time.Now()
	// 注意：endTime 的更新已经移到循环内部，在包发送后根据是否需要打印统计来决定
	// 这样可以确保打印统计时使用精确的时间，而不是循环末尾的时间
	return nil
}

// SendPacketsFromFile 从多个pcap文件或文件夹中读取并发送数据包
func (s *Sender) SendPacketsFromFiles(ctx context.Context, paths ...string) error {
	return s.SendPacketsFromFilesWithCallback(ctx, nil, paths...)
}

// SendPacketsFromFilesWithCallback 从多个pcap文件或文件夹中读取并发送数据包，支持开始发送前的回调
func (s *Sender) SendPacketsFromFilesWithCallback(ctx context.Context, onStarted func(), paths ...string) error {
	if len(paths) == 0 {
		return fmt.Errorf("没有指定路径")
	}

	var packetFiles []string

	// 处理每个路径
	for _, path := range paths {
		// 检查路径是否存在
		info, err := os.Stat(path)
		if os.IsNotExist(err) {
			return fmt.Errorf("路径不存在: %s", path)
		}

		if info.IsDir() {
			// 是目录，递归查找pcap文件
			dirFiles, err := common.FindPcapFiles(path)
			if err != nil {
				return fmt.Errorf("扫描目录失败: %v", err)
			}
			packetFiles = append(packetFiles, dirFiles...)
		} else {
			// 是文件，直接添加
			packetFiles = append(packetFiles, path)
		}
	}

	// 检查是否找到任何pcap文件
	if len(packetFiles) == 0 {
		return fmt.Errorf("没有找到任何pcap文件")
	}

	// 发送数据包
	s.mu.Lock()
	if s.isRunning {
		s.mu.Unlock()
		return fmt.Errorf("已经正在运行，无法重复发送")
	}
	s.isRunning = true
	s.replay.Reset()

	// 初始化循环时间
	s.replay.loopStartTime = time.Time{}
	s.replay.loopEndTime = time.Time{}
	s.replay.totalPktsSent = 0
	s.replay.totalFailed = 0

	// 更新进度信息
	s.totalFiles = len(packetFiles)
	s.currentFileIndex = 0
	s.currentFile = ""
	s.currentFilePacketsSent = 0
	s.currentFileTotalPackets = 0
	s.currentLoop = 0
	s.totalLoops = s.loopCount
	s.replay.firstTime = true

	// 性能优化：根据配置决定是否预计算包数
	// GUI 版本：需要预计算以显示进度条
	// CLI 版本：跳过预计算以提升启动速度
	var filePacketCounts []int
	if s.frontTypeIsGUI {
		filePacketCounts = make([]int, len(packetFiles))
		for i, filePath := range packetFiles {
			totalPackets, err := CountPacketsInFile(filePath)
			if err != nil {
				filePacketCounts[i] = 0
				fmt.Printf("警告：无法计算文件 %s 的数据包数量: %v\n", filePath, err)
			} else {
				filePacketCounts[i] = totalPackets
			}
		}
	} else {
		// CLI 版本：不预计算，所有文件的总包数设为 0
		filePacketCounts = make([]int, len(packetFiles))
	}

	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.isRunning = false
		s.mu.Unlock()
	}()

	if s.sender == nil {
		if err := s.OpenDevice(); err != nil {
			return err
		}
	}

	// 通知外部发送即将开始
	if onStarted != nil {
		onStarted()
	}

	// 循环发送数据包
	loopCount := s.loopCount
	if loopCount <= 0 {
		// 无限循环
		loopCounter := 0
		s.replay.loopStartTime = time.Now() // 记录循环开始时间
		for {
			select {
			case <-ctx.Done():
				// 上下文被取消，退出循环
				break
			default:
				// 重置数据包回放状态，以便下一次循环
				s.replay.Reset()

				loopCounter++
				s.mu.Lock()
				s.currentLoop = loopCounter
				s.mu.Unlock()
				fmt.Printf("Loop #%d\n", loopCounter)
				common.Dbg1("Loop #%d started at: %s", loopCounter, common.DefaultFormatterInstance.FormatTime(s.replay.loopStartTime))

				// 发送每个文件中的数据包
				for i, filePath := range packetFiles {
					// 更新当前文件信息（仅GUI版本需要）
					if s.frontTypeIsGUI {
						s.mu.Lock()
						s.currentFileIndex = i + 1
						s.currentFile = filePath
						s.currentFilePacketsSent = 0
						s.currentFileTotalPackets = 0 // 默认值
						s.currentFileTotalPackets = filePacketCounts[i]
						s.mu.Unlock()
					}

					// 从文件中读取数据包
					err := s.SendPacketsFromSingleFile(ctx, filePath)
					if err != nil {
						// context canceled 是正常退出，不打印错误
						if err == context.Canceled {
							common.Dbg1("%s: %v", filePath, err)
						} else {
							fmt.Printf("错误：%s %v\n", filePath, err)
						}
					}
				}

				// 循环延迟
				if s.loopDelay > 0 {
					fmt.Printf("%s\n", s.GetStatsString())
					s.PrintDeviceStats()
					time.Sleep(time.Duration(s.loopDelay) * time.Millisecond)
				}
			}
		}
	} else {
		// 有限循环
		s.replay.loopStartTime = time.Now() // 记录循环开始时间
		for i := 0; i < loopCount; i++ {
			select {
			case <-ctx.Done():
				// 上下文被取消，退出循环
				break
			default:
				// 重置数据包回放状态，以便下一次循环
				s.replay.Reset()

				// 更新当前循环次数
				s.mu.Lock()
				s.currentLoop = i + 1
				s.mu.Unlock()

				// 只有在循环次数大于1时才打印循环次数
				if loopCount > 1 {
					fmt.Printf("Loop #%d\n", i+1)
				}
				common.Dbg1("Loop #%d started at: %s", i+1, common.DefaultFormatterInstance.FormatTime(s.replay.loopStartTime))

				// 发送每个文件中的数据包
				for i, filePath := range packetFiles {
					// 更新当前文件信息（仅GUI版本需要）
					if s.frontTypeIsGUI {
						s.mu.Lock()
						s.currentFileIndex = i + 1
						s.currentFile = filePath
						s.currentFilePacketsSent = 0
						s.currentFileTotalPackets = 0 // 默认值
						if i < len(filePacketCounts) {
							s.currentFileTotalPackets = filePacketCounts[i]
						}
						s.mu.Unlock()
					}

					// 从文件中读取数据包
					err := s.SendPacketsFromSingleFile(ctx, filePath)
					if err != nil {
						// context canceled 是正常退出，不打印错误
						if err == context.Canceled {
							common.Dbg1("%s: %v", filePath, err)
						} else {
							fmt.Printf("错误：%s %v\n", filePath, err)
						}
					}
				}

				// 循环延迟（最后一次循环后不需要延迟）
				if i < loopCount-1 && s.loopDelay > 0 {
					fmt.Printf("%s\n", s.GetStatsString())
					s.PrintDeviceStats()
					time.Sleep(time.Duration(s.loopDelay) * time.Millisecond)
				}
			}
		}
		// 记录循环结束时间
		s.replay.loopEndTime = time.Now()
	}

	// 打印 Test complete 时间
	if s.statsInterval > 0 {
		testEndTime := s.replay.stats.endTime
		fmt.Printf("Test complete: %s\n", testEndTime.Format("2006-01-02 15:04:05.000000000"))
	}

	// 打印 tcpreplay 格式的统计（Actual/Rated）
	fmt.Printf("%s\n", s.GetStatsString())

	// 打印设备级别的统计信息（类似 tcpreplay），在关闭设备之前
	s.PrintDeviceStats()

	// 关闭设备
	if err := s.CloseDevice(); err != nil {
		return err
	}
	return nil
}
