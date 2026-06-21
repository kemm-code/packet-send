package capture

import (
	"sync"
	"time"
)

// ReplayController 接口定义了数据包回放控制的方法
type ReplayController interface {
	// ControlReplay 控制数据包回放的速度和时序
	// 参数 nowNs: 单调时钟时间戳（纳秒），由调用方传入并更新
	// 返回: (是否需要重新获取now, 更新后的now时间, 更新后的nowNs, 错误)
	ControlReplay(packetTime time.Time, packetSize int, endTime, startTime, now time.Time, nowNs int64) (bool, time.Time, int64, error)
	// Reset 重置回放控制器的状态
	Reset()
	// SetReplaySpeed 设置回放速度
	SetReplaySpeed(speed float64)
	// SetMaxSleep 设置最大睡眠时间（毫秒）
	SetMaxSleep(maxSleepMs int)
	// SetPPS 设置数据包/秒模式
	SetPPS(pps float64)
	// SetMbps 设置Mbps模式
	SetMbps(mbps float64)
	// SetTopspeed 设置最高速度模式
	SetTopspeed(topspeed bool)
	// GetCurrentMode 获取当前的回放模式和参数
	GetCurrentMode() (mode string, params map[string]interface{})
	// GetSkipInfo 获取跳过信息，用于加速机制
	GetSkipInfo() (skipLength int64, skipPackets int64)
	// ShouldSkipPacket 判断是否应该跳过当前数据包（tcpreplay加速机制）
	ShouldSkipPacket() bool
	// UpdateSendTime 更新实际发送时间（参考 tcpreplay 使用发送后时间计算下一次）
	// 这个方法在 SendPacket() 完成后调用，用于补偿发送延迟
	UpdateSendTime(actualSendTimeNs int64)
}

// CLIReplayController CLI专用控制器（无锁版本，极致性能）
// 参考 tcpreplay 单线程设计：CLI 模式不需要锁保护
type CLIReplayController struct {
	strategy      ReplayStrategy
	multiplierStr *MultiplierStrategy
	ppsStr        *PPSStrategy
	mbpsStr       *MbpsStrategy
	topspeedStr   *TopspeedStrategy
	skipLength    int64
	skipPackets   int64
	remainingSkip int64
}

// GUIReplayController GUI专用控制器（线程安全版本）
// GUI 模式需要锁保护以支持并发查询
type GUIReplayController struct {
	mu  sync.RWMutex
	cli CLIReplayController // 内部使用 CLI 版本，外层加锁
}

// DefaultReplayController 是 ReplayController 接口的默认实现
type DefaultReplayController struct {
	mu            sync.RWMutex
	strategy      ReplayStrategy
	multiplierStr *MultiplierStrategy
	ppsStr        *PPSStrategy
	mbpsStr       *MbpsStrategy
	topspeedStr   *TopspeedStrategy
	skipLength    int64
	skipPackets   int64
	remainingSkip int64 // 剩余需要跳过的包数
}

// NewDefaultReplayController 创建一个新的 ReplayController 实例
// isGUI: true=GUI版本（线程安全），false=CLI版本（极致性能）
func NewDefaultReplayController(speed float64, maxSleepMs int, isGUI bool) ReplayController {
	if !isGUI {
		// CLI 版本：无锁，极致性能
		return NewCLIReplayController(speed, maxSleepMs)
	}
	// GUI 版本：线程安全
	return NewGUIReplayController(speed, maxSleepMs)
}

// NewCLIReplayController 创建 CLI 专用控制器（无锁版本）
func NewCLIReplayController(speed float64, maxSleepMs int) *CLIReplayController {
	multiplierStr := NewMultiplierStrategy(speed, maxSleepMs)
	ppsStr := NewPPSStrategy(0)
	mbpsStr := NewMbpsStrategy(0)
	topspeedStr := NewTopspeedStrategy()

	return &CLIReplayController{
		multiplierStr: multiplierStr,
		ppsStr:        ppsStr,
		mbpsStr:       mbpsStr,
		topspeedStr:   topspeedStr,
		strategy:      multiplierStr,
	}
}

// NewGUIReplayController 创建 GUI 专用控制器（线程安全版本）
func NewGUIReplayController(speed float64, maxSleepMs int) *GUIReplayController {
	return &GUIReplayController{
		cli: *NewCLIReplayController(speed, maxSleepMs),
	}
}

// ==================== CLIReplayController 实现 ====================

// ControlReplay 控制数据包回放的速度和时序（CLI无锁版本）
func (c *CLIReplayController) ControlReplay(packetTime time.Time, packetSize int, endTime, startTime, now time.Time, nowNs int64) (bool, time.Time, int64, error) {
	// 对于 topspeed 模式，避免不必要的 time.Now() 调用
	if _, isTopspeed := c.strategy.(*TopspeedStrategy); isTopspeed {
		// topspeed 模式完全不需要时间控制
		return false, now, nowNs, nil
	}

	now = time.Now()
	now_is_now := true

	// 调用策略的Control方法
	c.skipLength = 0
	c.skipPackets = 0
	_, newLastRealTime, err := c.strategy.Control(packetTime, packetSize, endTime, startTime)
	if err != nil {
		return now_is_now, now, nowNs, err
	}
	if !newLastRealTime.IsZero() {
		now = newLastRealTime
		// 关键修复：将 time.Time 转换回纳秒，返回给调用方
		// 这样 sender.go 可以获取 TcprSleep 后的精确时间
		nowNs = newLastRealTime.UnixNano()
	}

	// 获取跳过信息，用于加速机制
	skipLength, skipPackets := c.strategy.GetSkipInfo()
	c.skipLength = skipLength
	c.skipPackets = skipPackets

	// 更新 remainingSkip（tcpreplay skip_packets 机制）
	if c.skipPackets > 0 {
		c.remainingSkip = c.skipPackets
	}

	return now_is_now, now, nowNs, nil
}

// Reset 重置回放控制器的状态（CLI无锁版本）
func (c *CLIReplayController) Reset() {
	c.multiplierStr.Reset()
	c.ppsStr.Reset()
	c.mbpsStr.Reset()
	c.topspeedStr.Reset()
	c.skipLength = 0
	c.skipPackets = 0
}

// SetReplaySpeed 设置回放速度（CLI无锁版本）
func (c *CLIReplayController) SetReplaySpeed(speed float64) {
	c.multiplierStr.SetSpeed(speed)
	c.strategy = c.multiplierStr
}

// SetMaxSleep 设置最大睡眠时间（毫秒）（CLI无锁版本）
func (c *CLIReplayController) SetMaxSleep(maxSleepMs int) {
	c.multiplierStr.SetMaxSleep(maxSleepMs)
}

// SetPPS 设置数据包/秒模式（CLI无锁版本）
func (c *CLIReplayController) SetPPS(pps float64) {
	c.ppsStr.SetPPS(pps)
	c.strategy = c.ppsStr
}

// SetMbps 设置Mbps模式（CLI无锁版本）
func (c *CLIReplayController) SetMbps(mbps float64) {
	c.mbpsStr.SetMbps(mbps)
	c.strategy = c.mbpsStr
}

// SetTopspeed 设置最高速度模式（CLI无锁版本）
func (c *CLIReplayController) SetTopspeed(topspeed bool) {
	c.strategy = c.topspeedStr
}

// GetCurrentMode 获取当前的回放模式和参数（CLI无锁版本）
func (c *CLIReplayController) GetCurrentMode() (mode string, params map[string]interface{}) {
	params = make(map[string]interface{})

	switch s := c.strategy.(type) {
	case *MultiplierStrategy:
		speed := s.speed
		return "multiplier", map[string]interface{}{"speed": speed}
	case *PPSStrategy:
		pps := s.pps
		return "pps", map[string]interface{}{"pps": pps}
	case *MbpsStrategy:
		mbps := s.bps / 1000000
		return "mbps", map[string]interface{}{"mbps": mbps}
	case *TopspeedStrategy:
		return "topspeed", map[string]interface{}{}
	default:
		return "unknown", map[string]interface{}{}
	}
}

// GetSkipInfo 获取跳过信息，用于加速机制（CLI无锁版本）
func (c *CLIReplayController) GetSkipInfo() (skipLength int64, skipPackets int64) {
	return c.strategy.GetSkipInfo()
}

// ShouldSkipPacket 判断是否应该跳过当前数据包（CLI无锁版本）
func (c *CLIReplayController) ShouldSkipPacket() bool {
	// 关键修复：不要使用 isBehind 作为跳过条件！
	// tcpreplay 的 skip_packets 是一个计数器，每次减1
	// 而我们的 isBehind 是状态标志，会导致后续所有包都被跳过
	// 正确做法：只检查 skipPackets 计数器
	if c.multiplierStr != nil {
		_, skipPackets := c.multiplierStr.GetSkipInfo()
		if skipPackets > 0 {
			return true
		}
	}
	return false
}

// UpdateSendTime 更新实际发送时间（CLI无锁版本）
// 参考 tcpreplay 使用发送后时间计算下一次发送
func (c *CLIReplayController) UpdateSendTime(actualSendTimeNs int64) {
	// 调用当前策略的 UpdateSendTime 方法
	if c.strategy != nil {
		if updater, ok := c.strategy.(interface{ UpdateSendTime(int64) }); ok {
			updater.UpdateSendTime(actualSendTimeNs)
		}
	}
}

// ==================== GUIReplayController 实现 ====================

// ControlReplay 控制数据包回放的速度和时序（GUI线程安全版本）
func (g *GUIReplayController) ControlReplay(packetTime time.Time, packetSize int, endTime, startTime, now time.Time, nowNs int64) (bool, time.Time, int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.cli.ControlReplay(packetTime, packetSize, endTime, startTime, now, nowNs)
}

// Reset 重置回放控制器的状态（GUI线程安全版本）
func (g *GUIReplayController) Reset() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cli.Reset()
}

// SetReplaySpeed 设置回放速度（GUI线程安全版本）
func (g *GUIReplayController) SetReplaySpeed(speed float64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cli.SetReplaySpeed(speed)
}

// SetMaxSleep 设置最大睡眠时间（毫秒）（GUI线程安全版本）
func (g *GUIReplayController) SetMaxSleep(maxSleepMs int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cli.SetMaxSleep(maxSleepMs)
}

// SetPPS 设置数据包/秒模式（GUI线程安全版本）
func (g *GUIReplayController) SetPPS(pps float64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cli.SetPPS(pps)
}

// SetMbps 设置Mbps模式（GUI线程安全版本）
func (g *GUIReplayController) SetMbps(mbps float64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cli.SetMbps(mbps)
}

// SetTopspeed 设置最高速度模式（GUI线程安全版本）
func (g *GUIReplayController) SetTopspeed(topspeed bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cli.SetTopspeed(topspeed)
}

// GetCurrentMode 获取当前的回放模式和参数（GUI线程安全版本）
func (g *GUIReplayController) GetCurrentMode() (mode string, params map[string]interface{}) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.cli.GetCurrentMode()
}

// GetSkipInfo 获取跳过信息，用于加速机制（GUI线程安全版本）
func (g *GUIReplayController) GetSkipInfo() (skipLength int64, skipPackets int64) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.cli.GetSkipInfo()
}

// ShouldSkipPacket 判断是否应该跳过当前数据包（GUI线程安全版本）
func (g *GUIReplayController) ShouldSkipPacket() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.cli.ShouldSkipPacket()
}

// UpdateSendTime 更新实际发送时间（GUI线程安全版本）
// 参考 tcpreplay 使用发送后时间计算下一次发送
func (g *GUIReplayController) UpdateSendTime(actualSendTimeNs int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cli.UpdateSendTime(actualSendTimeNs)
}

// ControlReplay 控制数据包回放的速度和时序
func (r *DefaultReplayController) ControlReplay(packetTime time.Time, packetSize int, endTime, startTime, now time.Time, nowNs int64) (bool, time.Time, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 对于 topspeed 模式，避免不必要的 time.Now() 调用
	if _, isTopspeed := r.strategy.(*TopspeedStrategy); isTopspeed {
		// topspeed 模式完全不需要时间控制
		return false, now, nowNs, nil
	}

	now = time.Now()
	now_is_now := true

	// 调用策略的Control方法
	r.skipLength = 0
	r.skipPackets = 0
	_, newLastRealTime, err := r.strategy.Control(packetTime, packetSize, endTime, startTime)
	if err != nil {
		return now_is_now, now, nowNs, err
	}
	if !newLastRealTime.IsZero() {
		now = newLastRealTime
		// 关键修复：将 time.Time 转换回纳秒，返回给调用方
		// 这样 sender.go 可以获取 TcprSleep 后的精确时间
		nowNs = newLastRealTime.UnixNano()
		// common.Dbg4("newLastRealTime: %d", newLastRealTime.UnixNano())
	}

	// 获取跳过信息，用于加速机制
	skipLength, skipPackets := r.strategy.GetSkipInfo()
	r.skipLength = skipLength
	r.skipPackets = skipPackets

	// 更新 remainingSkip（tcpreplay skip_packets 机制）
	if r.skipPackets > 0 {
		r.remainingSkip = r.skipPackets
		// common.Dbg3("Controller: skipPackets=%d, skipLength=%d, remainingSkip=%d", r.skipPackets, r.skipLength, r.remainingSkip)
	}

	return now_is_now, now, nowNs, nil
}

// Reset 重置回放控制器的状态
func (r *DefaultReplayController) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.multiplierStr.Reset()
	r.ppsStr.Reset()
	r.mbpsStr.Reset()
	r.topspeedStr.Reset()
	r.skipLength = 0
	r.skipPackets = 0
}

// SetReplaySpeed 设置回放速度
func (r *DefaultReplayController) SetReplaySpeed(speed float64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.multiplierStr.SetSpeed(speed)
	r.strategy = r.multiplierStr
}

// SetMaxSleep 设置最大睡眠时间（毫秒）
func (r *DefaultReplayController) SetMaxSleep(maxSleepMs int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.multiplierStr.SetMaxSleep(maxSleepMs)
}

// SetPPS 设置数据包/秒模式
func (r *DefaultReplayController) SetPPS(pps float64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.ppsStr.SetPPS(pps)
	r.strategy = r.ppsStr
}

// SetMbps 设置Mbps模式
func (r *DefaultReplayController) SetMbps(mbps float64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.mbpsStr.SetMbps(mbps)
	r.strategy = r.mbpsStr
}

// SetTopspeed 设置最高速度模式
func (r *DefaultReplayController) SetTopspeed(topspeed bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.strategy = r.topspeedStr
}

// GetCurrentMode 获取当前的回放模式和参数
func (r *DefaultReplayController) GetCurrentMode() (mode string, params map[string]interface{}) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	params = make(map[string]interface{})

	switch s := r.strategy.(type) {
	case *MultiplierStrategy:
		s.mu.Lock()
		speed := s.speed
		s.mu.Unlock()
		return "multiplier", map[string]interface{}{"speed": speed}
	case *PPSStrategy:
		s.mu.Lock()
		pps := s.pps
		s.mu.Unlock()
		return "pps", map[string]interface{}{"pps": pps}
	case *MbpsStrategy:
		s.mu.Lock()
		mbps := s.bps / 1000000
		s.mu.Unlock()
		return "mbps", map[string]interface{}{"mbps": mbps}
	case *TopspeedStrategy:
		return "topspeed", map[string]interface{}{}
	default:
		return "unknown", map[string]interface{}{}
	}
}

// GetSkipInfo 获取跳过信息，用于加速机制
func (r *DefaultReplayController) GetSkipInfo() (skipLength int64, skipPackets int64) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.strategy.GetSkipInfo()
}

// ShouldSkipPacket 判断是否应该跳过当前数据包（tcpreplay加速机制）
func (r *DefaultReplayController) ShouldSkipPacket() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// 关键修复：不要使用 isBehind 作为跳过条件！
	// tcpreplay 的 skip_packets 是一个计数器，每次减1
	// 而我们的 isBehind 是状态标志，会导致后续所有包都被跳过
	// 正确做法：只检查 skipPackets 计数器
	if r.multiplierStr != nil {
		_, skipPackets := r.multiplierStr.GetSkipInfo()
		if skipPackets > 0 {
			return true
		}
	}
	return false
}

// UpdateSendTime 更新实际发送时间（参考 tcpreplay 使用发送后时间计算下一次）
func (r *DefaultReplayController) UpdateSendTime(actualSendTimeNs int64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 调用当前策略的 UpdateSendTime 方法
	if r.strategy != nil {
		if updater, ok := r.strategy.(interface{ UpdateSendTime(int64) }); ok {
			updater.UpdateSendTime(actualSendTimeNs)
		}
	}
}
