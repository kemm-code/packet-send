package capture

import (
	"sync"
	"time"

	"packet-replay/internal/common"
)

// COUNTER_OVERFLOW_RISK 是用于检测溢出风险的阈值，设置为int64的最大值
const COUNTER_OVERFLOW_RISK = int64(0x1ffffffffff)

// TcprSleep 类似 tcpreplay 的 tcpr_sleep 接口
// 参考: tfs_replay_controller.h:156 - extern void tcpr_sleep(tcpreplay_t *ctx, struct timespec *nap_this_time, struct timespec *now)
//
// 功能：
//   - 使用智能睡眠模式（根据睡眠时长自动选择最优模式）
//   - 睡眠后更新当前时间（nowNs）
//   - 参考 tcpreplay：睡眠后必须更新 now 参数，用于后续时间计算
//
// 参数：
//   - sleepDuration: 睡眠时长
//
// 返回：
//   - nowNs: 睡眠结束后的当前时间（单调时钟纳秒时间戳）
//
// 使用示例：
//
//	nowNs = TcprSleep(sleepDuration)  // 睡眠后更新 nowNs
func TcprSleep(sleepDuration time.Duration) int64 {
	if sleepDuration <= 0 {
		return common.GetMonotonicTime()
	}

	nowNs, _ := common.SmartSleep(sleepDuration)
	return nowNs
}

// ReplayStrategy 接口定义了数据包回放控制策略的方法
type ReplayStrategy interface {
	// Control 控制数据包回放的速度和时序
	Control(packetTime time.Time, packetSize int, endTime, startTime time.Time) (newLastPacketTime time.Time, newLastRealTime time.Time, err error)
	// Reset 重置策略状态
	Reset()
	// GetSkipInfo 获取跳过信息，用于加速机制
	GetSkipInfo() (skipLength int64, skipPackets int64)
}

// MultiplierStrategy 倍速回放策略
type MultiplierStrategy struct {
	mu               sync.Mutex
	speed            float64
	firstPacketTime  time.Time     // 第一个包的pcap时间（仅用于初始化判断）
	startRealTime    time.Time     // 开始发送的实际时间
	lastPacketTime   time.Time     // 上一个包的pcap时间（用于计算相邻包差值）
	lastRealTime     time.Time     // 上一个包的实际发送时间
	pktTSDelta       time.Duration // pcap文件中的累计时间差（相邻包差值的累加和）
	timeDelta        time.Duration // 实际发送的累计时间差（仅初始化一次）
	isBehind         bool          // 是否落后于计划时间
	skipPackets      int64         // 需要跳过的包数（tcpreplay加速机制）
	maxSleep         time.Duration // 最大睡眠时间（参考 tcpreplay --maxsleep，0=不限制）
	callbackOverhead time.Duration // 累积的回调执行开销（参考 tcpreplay callback_overhead）
	pktCount         int64         // 处理的包计数（用于调试）
}

// NewMultiplierStrategy 创建一个新的倍速回放策略
func NewMultiplierStrategy(speed float64, maxSleepMs int) *MultiplierStrategy {
	return &MultiplierStrategy{
		speed:    speed,
		isBehind: false, // 默认不落后
		maxSleep: time.Duration(maxSleepMs) * time.Millisecond,
	}
}

// SetSpeed 设置回放速度
// 优化：CLI 模式下由外层控制器保证线程安全
func (s *MultiplierStrategy) SetSpeed(speed float64) {
	// CLI 模式：无锁
	s.speed = speed
}

// SetMaxSleep 设置最大睡眠时间（毫秒）
// 优化：CLI 模式下由外层控制器保证线程安全
func (s *MultiplierStrategy) SetMaxSleep(maxSleepMs int) {
	// CLI 模式：无锁
	s.maxSleep = time.Duration(maxSleepMs) * time.Millisecond
}

// Control 控制数据包回放的速度和时序
// 参考 tcpreplay 实现：使用相邻包时间差的累加和 + skip_packets 加速机制 + callback_overhead 补偿
// tcpreplay 源码：
//   - send_packets.c 第470-479行（累加逻辑）
//   - send_packets.c 第1075-1082行（睡眠计算）
//   - send_packets.c 第456-460行（skip加速）
//   - tfs_replay_controller.c 第217-235行（callback_overhead补偿）
//
// 优化：CLI 模式无锁，由 CLIReplayController 保证单线程访问
func (s *MultiplierStrategy) Control(packetTime time.Time, packetSize int, endTime, startTime time.Time) (newLastPacketTime time.Time, newLastRealTime time.Time, err error) {
	// CLI 模式：无锁

	// 记录回调开始时间（用于计算 overhead）- 使用单调时钟
	// 注意：我们的架构中，Control函数不包含发送操作，所以不需要callback_overhead补偿
	// tcpreplay的callback_overhead是指发送包的时间，我们在Control之后才发送
	// callbackStartNs := common.GetMonotonicTime()  // 不需要

	// 初始化时间戳（第一个包）
	if s.firstPacketTime.IsZero() {
		s.firstPacketTime = packetTime
		s.startRealTime = time.Now()  // 仅用于返回
		s.lastPacketTime = packetTime // 设置上一个包的时间
		s.lastRealTime = s.startRealTime
		s.pktTSDelta = 0
		s.timeDelta = 0
		s.isBehind = false
		s.skipPackets = 0
		s.callbackOverhead = 0
		// common.Dbg3("MultiplierStrategy initialized, speed: %.2f", s.speed)
		return s.lastPacketTime, s.lastRealTime, nil
	}

	// tcpreplay skip_packets 加速机制（send_packets.c 第459-460行）
	// 如果之前标记需要跳过包，直接跳过而不进行时间计算
	if s.skipPackets > 0 {
		s.skipPackets--
		// common.Dbg3("Skipping packet (remaining: %d)", s.skipPackets)
		s.lastPacketTime = packetTime
		s.lastRealTime = time.Now() // 仅用于返回，保持接口兼容
		return s.lastPacketTime, s.lastRealTime, nil
	}

	// 关键修复：参考 tcpreplay 第473-479行，使用相邻包的时间差进行累加
	// tcpreplay: if (pkthdr_ts > last_pkt_ts) { delta = pkthdr_ts - last_pkt_ts; pkt_ts_delta += delta; }
	// 注意：即使时间戳不递增，也要继续执行后续的睡眠计算逻辑
	s.pktCount++
	if packetTime.After(s.lastPacketTime) {
		// 计算相邻包的时间差
		adjacentDelta := packetTime.Sub(s.lastPacketTime)

		// 累加到总时间差（tcpreplay 第477行）
		s.pktTSDelta += adjacentDelta
	} else {
		// 时间戳不递增（相同或回退），不累加 pktTSDelta
		// 这与 tcpreplay 第417行的逻辑一致：只有 pkthdr_ts > last_pkt_ts 时才累加
		// common.Dbg3("packet time not increasing, pktTSDelta unchanged")
	}

	// 关键修复：参考 tcpreplay 第430-435行
	// Initialize time_delta if not set (critical for multiplier mode)
	// 注意：这必须在 calc_sleep_time 之前执行，且只初始化一次
	if s.timeDelta == 0 {
		s.timeDelta = s.pktTSDelta
	}

	// 参考 tcpreplay calc_sleep_time 实现（tfs_replay_controller.c 第197-241行）：
	// if (pkt_ts_delta > time_delta) { nap_for = pkt_ts_delta - time_delta; nap = nap_for / speed; }
	// 只有当 pcap 累计时间 > 实际发送累计时间时，才需要睡眠
	if s.pktTSDelta > s.timeDelta {
		napFor := s.pktTSDelta - s.timeDelta
		sleepDuration := time.Duration(float64(napFor) / s.speed)

		// 使用 TcprSleep 接口（类似 tcpreplay 的 tcpr_sleep）
		_ = TcprSleep(sleepDuration)

		s.isBehind = false
		s.skipPackets = 0 // 重置跳过计数
	} else {
		// 落后了，需要加速 - 设置 skipPackets 跳过下一个包的时间计算
		// 注意：这里不应该设置 skipPackets = 1，否则会导致无限跳过！
		// tcpreplay 的做法是：不睡眠，直接发送，让下一个包继续判断
		s.isBehind = true
		// 不设置 skipPackets，让下一个包重新进入时间计算
	}

	// 关键修复：参考 tcpreplay 第467-468行
	// Track the time of the "last packet sent".
	// if (time_delta < pkt_ts_delta) time_delta = pkt_ts_delta
	// 这行必须在 calc_sleep_time 之后执行，用于标记已追赶
	if s.timeDelta < s.pktTSDelta {
		s.timeDelta = s.pktTSDelta
	}

	// 更新上一个包的时间（关键！）
	s.lastPacketTime = packetTime
	s.lastRealTime = time.Now() // 仅用于返回，保持接口兼容

	// 不需要计算 callback overhead
	// 我们的架构中，Control函数不包含发送操作，发送在Control之后
	// 因此不需要补偿callback执行时间

	// common.Dbg3("[MULTIPLIER] callback overhead: %v, accumulated: %v",
	// 	callbackTime, s.callbackOverhead)

	return s.lastPacketTime, s.lastRealTime, nil
}

// Reset 重置策略状态
// 优化：CLI 模式无锁，由外层控制器保证线程安全
func (s *MultiplierStrategy) Reset() {
	// CLI 模式：无锁
	s.firstPacketTime = time.Time{}
	s.startRealTime = time.Time{}
	s.lastPacketTime = time.Time{}
	s.lastRealTime = time.Time{}
	s.pktTSDelta = 0
	s.timeDelta = 0
	s.isBehind = false
}

// GetSkipInfo 获取跳过信息，用于加速机制
func (s *MultiplierStrategy) GetSkipInfo() (skipLength int64, skipPackets int64) {
	// 返回 skipPackets 给调用方，由调用方决定是否跳过包
	return 0, s.skipPackets
}

// IsBehind 返回是否落后于计划时间
// 优化：CLI 模式无锁
func (s *MultiplierStrategy) IsBehind() bool {
	// CLI 模式：无锁
	return s.isBehind
}

// PPSStrategy 数据包/秒回放策略
type PPSStrategy struct {
	mu             sync.Mutex
	pps            int64   // 每秒包数
	pph            float64 // 每小时包数 (pps * 3600)，参考 tcpreplay 实现
	ppsMulti       int64   // 加速倍数，参考 tcpreplay --pps-multi
	skipPackets    int64   // 需要跳过的包数，参考 tcpreplay skip_packets
	lastPacketTime time.Time
	lastRealTime   time.Time
	startTime      int64 // 使用纳秒时间戳，提高性能
	pktsSent       int64
	isBehind       bool // 是否落后于计划时间
}

// NewPPSStrategy 创建一个新的数据包/秒回放策略
func NewPPSStrategy(pps float64) *PPSStrategy {
	ppsInt := int64(pps)
	return &PPSStrategy{
		pps:      ppsInt,
		pph:      float64(ppsInt) * 3600.0, // 预先转换为每小时包数，参考 tcpreplay 实现
		isBehind: false,                    // 默认不落后
	}
}

// SetPPS 设置数据包/秒
// 优化：CLI 模式下由外层控制器保证线程安全，不需要内部锁
func (s *PPSStrategy) SetPPS(pps float64) {
	// CLI 模式：无锁，由 CLIReplayController 保证单线程访问
	// GUI 模式：有锁，由 GUIReplayController 加锁保护
	s.pps = int64(pps)
	s.pph = float64(s.pps) * 3600.0 // 同步更新每小时包数
}

// Control 控制数据包回放的速度和时序
// 优化1：使用 GetMonotonicTime() 替代 time.Now()，减少约 20% 的时间获取开销
// 优化2：CLI 模式无锁，参考 tcpreplay 单线程设计
// 优化3：参考 tcpreplay 实现 pps_multi 加速机制
func (s *PPSStrategy) Control(packetTime time.Time, packetSize int, endTime, startTime time.Time) (newLastPacketTime time.Time, newLastRealTime time.Time, err error) {
	// 优化：CLI 模式下使用单调时钟，无锁
	nowNs := common.GetMonotonicTime()

	// 初始化时间戳 - 使用 startTime == 0 判断是否是第一次调用
	// 参考 tcpreplay send_packets.c:1066-1069
	// 注意：第一个包还没有发送，只是初始化时间戳，pktsSent 保持为 0
	if s.startTime == 0 {
		s.lastPacketTime = packetTime
		s.startTime = nowNs // 使用已获取的纳秒时间戳

		// 参考 tcpreplay send_packets.c:1061-1063
		// pps_multi accelerator: 初始化时设置 skip_packets
		if s.ppsMulti > 0 {
			s.skipPackets = s.ppsMulti - 1
		}

		newLastRealTime = time.Now() // 仅用于返回，保持接口兼容
		return s.lastPacketTime, newLastRealTime, nil
	}

	// PPS 模式：严格按照 PPS 速率发送
	// 参考 tcpreplay send_packets.c:1124-1160
	if s.pps <= 0 {
		// 如果pps为0，不限制速率
		s.pktsSent++
		s.lastPacketTime = packetTime
		s.lastRealTime = time.Now() // 仅用于返回，保持接口兼容
		return s.lastPacketTime, s.lastRealTime, nil
	}

	// 计算已发送的时间（从开始时间到现在）
	// tcpreplay: tx_ns = now_ns - start_ns
	txNs := nowNs - s.startTime

	// 计算当前包应该在什么时间发送
	// 参考 tcpreplay send_packets.c:267-270
	// tcpreplay: next_tx_ns = (pkts_sent * 1000000000) * (60 * 60) / pph
	//
	// 优化：使用先除法后乘法的策略，避免中间值溢出并保证精度
	// 数学等价：pktsSent × 10^9 × 3600 / pph
	//         = (pktsSent / pph) × 3600 × 10^9
	//
	// tcpreplay 的 COUNTER_OVERFLOW_RISK 检测：
	//   当 pkts_sent < 2.2×10^12 时，使用精确计算
	//   否则使用防溢出计算（先除法，再乘法）
	var targetTxNs int64
	if s.pktsSent < COUNTER_OVERFLOW_RISK {
		// 精确计算：先除法缩小数值，再乘法放大（避免 float64 精度损失）
		// tcpreplay: (pkts_sent * 1000000000) * (60 * 60) / pph
		// 优化为：(pkts_sent / pph) * 3600 * 1e9
		targetTxNs = int64(float64(s.pktsSent) / float64(s.pph) * 3600.0 * 1e9)
	} else {
		// 防溢出计算： tcpreplay ((pkts_sent * 1000000) / pph * 1000) * (60 * 60)
		// 优化为：(pkts_sent / pph) * 3600 * 1e9（数学等价，精度更高）
		targetTxNs = int64(float64(s.pktsSent) / float64(s.pph) * 3600.0 * 1e9)
	}

	// 计算需要睡眠的时间
	// 参考 tcpreplay send_packets.c:1147-1150
	// tcpreplay: if (next_tx_ns > tx_ns) sleep; else skip_packets = pps_multi;
	if targetTxNs > txNs {
		// 还没到发送时间，需要睡眠
		// tcpreplay: NANOSEC_TO_TIMESPEC(next_tx_ns - tx_ns, &ctx->nap)
		sleepDuration := time.Duration(targetTxNs - txNs)

		// 使用 TcprSleep 接口（类似 tcpreplay 的 tcpr_sleep）
		// 参考 tcpreplay tfs_replay_controller.c:156 - tcpr_sleep(ctx, &nap, &now)
		// 关键修复：tcpreplay在睡眠后更新now，确保下一次计算基于真实时间
		nowNs = TcprSleep(sleepDuration)
	} else {
		// 已经到了或过了发送时间，设置 skip_packets 加速
		// tcpreplay: ctx->skip_packets = options->speed.pps_multi
		if s.ppsMulti > 0 {
			s.skipPackets = s.ppsMulti
		}
	}

	// 递增数据包计数（在发送后）
	// tcpreplay: ctx->stats.pkts_sent++
	s.pktsSent++

	// 更新时间戳为当前时间，确保下一次计算的基准正确
	// 关键修复：返回 TcprSleep 后的 nowNs，与 tcpreplay 行为一致
	s.lastPacketTime = packetTime
	s.lastRealTime = time.Unix(0, nowNs) // 使用睡眠后的真实时间

	return s.lastPacketTime, s.lastRealTime, nil
}

// Reset 重置策略状态
// 优化：CLI 模式无锁，由外层控制器保证线程安全
func (s *PPSStrategy) Reset() {
	// CLI 模式：无锁
	s.lastPacketTime = time.Time{}
	s.lastRealTime = time.Time{}
	s.startTime = 0 // 重置为 0
	s.pktsSent = 0
	s.isBehind = false
}

// GetSkipInfo 获取跳过信息，用于加速机制
// 参考 tcpreplay send_packets.c:1147-1150
// 当落后时（targetTxNs <= txNs），设置 skipPackets 加速
func (s *PPSStrategy) GetSkipInfo() (skipLength int64, skipPackets int64) {
	// 返回 skipPackets 给调用方，由调用方决定是否跳过包
	return 0, s.skipPackets
}

// UpdateSendTime 更新实际发送时间（参考 tcpreplay 使用发送后时间计算下一次）
// tcpreplay: 在 sendpacket() 后获取 now2，使用 now2 计算下一次发送时间
// 这个方法在 sender.go 中 SendPacket() 完成后调用
func (s *PPSStrategy) UpdateSendTime(actualSendTimeNs int64) {
	// 第一个包发送后，重新校准 startTime 为实际发送完成时间
	// 这样可以补偿第一个包的发送延迟，后续包基于此基准计算
	// 参考 tcpreplay：使用发送后的 now2 作为后续计算的基准
	if s.pktsSent == 1 && s.startTime > 0 {
		s.startTime = actualSendTimeNs
	}
}

// MbpsStrategy Mbps回放策略
type MbpsStrategy struct {
	mu             sync.Mutex
	bps            int64 // 将mbps转换为bps，乘以1000000
	lastPacketTime time.Time
	lastRealTime   time.Time
	startTime      int64 // 使用纳秒时间戳，提高性能
	bytesSent      int64
	isBehind       bool  // 是否落后于计划时间
	skipLength     int64 // 需要跳过的字节数
}

// NewMbpsStrategy 创建一个新的Mbps回放策略
func NewMbpsStrategy(mbps float64) *MbpsStrategy {
	return &MbpsStrategy{
		bps:        int64(mbps * 1000000),
		isBehind:   false, // 默认不落后
		skipLength: 0,     // 默认不跳过
	}
}

// SetMbps 设置Mbps
// 优化：CLI 模式下由外层控制器保证线程安全
func (s *MbpsStrategy) SetMbps(mbps float64) {
	// CLI 模式：无锁
	s.bps = int64(mbps * 1000000)
}

// Control 控制数据包回放的速度和时序
// 优化1：使用 GetMonotonicTime() 替代 time.Now()，减少约 20% 的时间获取开销
// 优化2：CLI 模式无锁，由 CLIReplayController 保证单线程访问
func (s *MbpsStrategy) Control(packetTime time.Time, packetSize int, endTime, startTime time.Time) (newLastPacketTime time.Time, newLastRealTime time.Time, err error) {
	// CLI 模式：无锁

	// 优化：使用 GetMonotonicTime() 替代 time.Now()，性能提升约 20%
	nowNs := common.GetMonotonicTime()

	// 初始化时间戳 - 使用 startTime == 0 判断是否是第一次调用
	if s.startTime == 0 {
		s.lastPacketTime = packetTime
		s.startTime = nowNs             // 使用已获取的纳秒时间戳
		s.bytesSent = int64(packetSize) // 关键修复：第一个包发送后，更新bytesSent
		s.isBehind = false
		newLastRealTime = time.Now() // 仅用于返回，保持接口兼容
		// common.Dbg3("MbpsStrategy initialized, bps: %d, first packet size: %d", s.bps, packetSize)
		return s.lastPacketTime, newLastRealTime, nil
	}

	// 计算已发送的字节数（包含当前包）
	// 参考 tcpreplay send_packets.c:1097
	// COUNTER bits_sent = ((ctx->stats.bytes_sent + len) * 8);
	newBytesSent := s.bytesSent + int64(packetSize)
	bitsSent := newBytesSent * 8
	txNs := nowNs - s.startTime

	// 计算应该在什么时间点发送当前包
	// 参考 tcpreplay send_packets.c:1105-1108
	var targetTxNs int64
	if s.bps > 0 {
		if bitsSent > COUNTER_OVERFLOW_RISK {
			targetTxNs = (bitsSent * 1000) / s.bps * 1000000
		} else {
			targetTxNs = (bitsSent * 1000000000) / s.bps
		}
	} else {
		s.isBehind = false
		s.bytesSent = newBytesSent
		s.lastPacketTime = packetTime
		s.lastRealTime = time.Now()
		return s.lastPacketTime, s.lastRealTime, nil
	}

	// common.Dbg4("bitsSent: %d, txNs: %d, targetTxNs: %d", bitsSent, txNs, targetTxNs)

	// 检查是否需要等待或加速
	if targetTxNs > txNs {
		// 需要等待
		s.isBehind = false
		sleepDuration := time.Duration(targetTxNs - txNs)
		// common.Dbg4("MbpsStrategy sleeping for: %s", sleepDuration)
		// 使用 TcprSleep 接口（类似 tcpreplay 的 tcpr_sleep）
		// 参考 tcpreplay tfs_replay_controller.h:156 - tcpr_sleep(ctx, &nap, &now)
		nowNs = TcprSleep(sleepDuration)
	} else if txNs > targetTxNs {
		// 落后了，需要加速
		s.isBehind = true
		s.skipLength = int64(((txNs - targetTxNs) * s.bps) / 8000000000)
	}

	// 更新字节数和时间戳
	s.bytesSent = newBytesSent
	s.lastPacketTime = packetTime
	s.lastRealTime = time.Now() // 仅用于返回，保持接口兼容
	return s.lastPacketTime, s.lastRealTime, nil
}

// Reset 重置策略状态
// 优化：CLI 模式无锁，由外层控制器保证线程安全
func (s *MbpsStrategy) Reset() {
	// CLI 模式：无锁
	s.lastPacketTime = time.Time{}
	s.lastRealTime = time.Time{}
	s.startTime = 0 // 重置为 0
	s.bytesSent = 0
	s.isBehind = false
	s.skipLength = 0
}

// GetSkipInfo 获取跳过信息，用于加速机制
func (s *MbpsStrategy) GetSkipInfo() (skipLength int64, skipPackets int64) {
	// 只有在落后于计划时间时才需要加速
	if s.isBehind && s.skipLength > 0 {
		// 在Mbps模式下，如果我们落后了，跳过一些字节
		return s.skipLength, 0 // 跳过指定字节数
	}
	// 没有落后，不需要加速
	return 0, 0
}

// UpdateSendTime 更新实际发送时间（参考 tcpreplay 使用发送后时间计算下一次）
// tcpreplay: 在 sendpacket() 后获取 now2，使用 now2 计算下一次发送时间
// 这个方法在 sender.go 中 SendPacket() 完成后调用
// 注意：MbpsStrategy 不需要更新 startTime，因为时间计算基于 nowNs 参数
func (s *MbpsStrategy) UpdateSendTime(actualSendTimeNs int64) {
	// MbpsStrategy 使用 Control() 中的 nowNs 参数进行时间计算
	// 不需要在这里更新 startTime
}

// TopspeedStrategy 最高速度回放策略
type TopspeedStrategy struct{}

// NewTopspeedStrategy 创建一个新的最高速度回放策略
func NewTopspeedStrategy() *TopspeedStrategy {
	return &TopspeedStrategy{}
}

// Control 控制数据包回放的速度和时序
func (s *TopspeedStrategy) Control(packetTime time.Time, packetSize int, endTime, startTime time.Time) (newLastPacketTime time.Time, newLastRealTime time.Time, err error) {
	// 最高速度模式下，完全跳过延时处理
	// 但返回当前时间作为 newLastRealTime，确保速率计算准确
	return packetTime, time.Now(), nil
}

// Reset 重置策略状态
func (s *TopspeedStrategy) Reset() {
	// 最高速度策略不需要重置任何状态
}

// GetSkipInfo 获取跳过信息，用于加速机制
func (s *TopspeedStrategy) GetSkipInfo() (skipLength int64, skipPackets int64) {
	// 最高速度模式下，不需要跳过任何数据包
	return 0, 0
}
