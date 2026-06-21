package common

import (
	"fmt"

	"packet-replay/internal/netio"

	"github.com/google/gopacket/pcap"
)

// PacketSender 数据包发送接口（参考 tcpreplay sendpacket.c）
type PacketSender interface {
	// Send 发送数据包
	Send(data []byte) error
	// Close 关闭发送器
	Close() error
	// GetStats 获取发送统计信息
	GetStats() *SendStats
}

// SendStats 发送统计信息（参考 tcpreplay sendpacket_t 结构）
type SendStats struct {
	BytesSent     uint64 // 成功发送的字节数
	PacketsSent   uint64 // 成功发送的数据包数
	PacketsFailed uint64 // 发送失败的数据包数
	RetryENOBUFS  uint64 // 因 ENOBUFS 重试的次数
	RetryEAGAIN   uint64 // 因 EAGAIN 重试的次数
	TruncPackets  uint64 // 截断的数据包数（未完全发送）
}

// PCAPPacketSender PCAP实现的数据包发送器
type PCAPPacketSender struct {
	handle *pcap.Handle
	device string
	stats  SendStats // 发送统计信息
}

// Send 发送数据包（带统计和重试）
func (s *PCAPPacketSender) Send(data []byte) error {
	const maxRetries = 10
	var retries int

	for retries = 0; retries < maxRetries; retries++ {
		err := s.handle.WritePacketData(data)
		if err == nil {
			// 发送成功，更新统计
			s.stats.BytesSent += uint64(len(data))
			s.stats.PacketsSent++
			return nil
		}

		// 检查是否需要重试（类似 tcpreplay 的 EAGAIN/ENOBUFS 处理）
		// PCAP 错误信息中可能包含 "Resource temporarily unavailable" 或 "No buffer space available"
		errStr := err.Error()
		if containsRetryError(errStr) {
			if containsENOBUFS(errStr) {
				s.stats.RetryENOBUFS++
			} else {
				s.stats.RetryEAGAIN++
			}
			continue // 重试
		}

		// 不可重试的错误，直接返回失败
		s.stats.PacketsFailed++
		return err
	}

	// 达到最大重试次数
	s.stats.PacketsFailed++
	return fmt.Errorf("packet send failed after %d retries", maxRetries)
}

// containsRetryError 检查是否为可重试的错误
func containsRetryError(errStr string) bool {
	return containsEAGAIN(errStr) || containsENOBUFS(errStr)
}

// containsEAGAIN 检查是否为 EAGAIN 错误
func containsEAGAIN(errStr string) bool {
	return errStr == "resource temporarily unavailable" ||
		errStr == "temporary failure" ||
		errStr == "try again"
}

// containsENOBUFS 检查是否为 ENOBUFS 错误
func containsENOBUFS(errStr string) bool {
	return errStr == "no buffer space available" ||
		errStr == "no buffers"
}

// Close 关闭发送器
func (s *PCAPPacketSender) Close() error {
	fmt.Printf("关闭 PCAP 设备: %s\n", s.device)
	if s.handle != nil {
		s.handle.Close()
	}
	return nil
}

// GetStats 获取发送统计信息
func (s *PCAPPacketSender) GetStats() *SendStats {
	return &s.stats
}

// NewLibPcapPacketSender 创建PCAP数据包发送器
func NewLibPcapPacketSender(device string, mtu int) (*PCAPPacketSender, error) {
	pcapDeviceName, err := netio.GetPcapDeviceName(device)
	if err != nil {
		return nil, err
	}
	handle, err := pcap.OpenLive(pcapDeviceName, int32(mtu), true, pcap.BlockForever)
	if err != nil {
		return nil, err
	}
	fmt.Printf("打开 PCAP 设备: %s\n", device)
	return &PCAPPacketSender{handle: handle, device: device}, nil
}

// BPFPacketSender BPF实现的数据包发送器
type BPFPacketSender struct {
	fd     int
	device string
	stats  SendStats // 发送统计信息
}

// NewPacketSender 创建数据包发送器
// 参考tcpreplay的实现，按优先级选择发送方式
// sendType: 发送类型，可选值: "tx-ring", "pf-packet", "bpf", "pcap"，默认为"pcap"
// 注意：如果指定的发送器类型创建失败，会自动回退到其他可用类型
func NewPacketSender(device string, mtu int, sendType string) (PacketSender, error) {
	// 根据发送类型选择发送器
	switch sendType {
	case "tx-ring":
		// 使用TX_RING发送器
		txringSender, err := NewTXRingPacketSender(device, mtu)
		if err == nil {
			return txringSender, nil
		}
		// TX_RING 失败，回退到 PF_PACKET（Linux）或其他
		fmt.Printf("TX_RING 创建失败 (%v)，尝试回退到其他发送器...\n", err)
		fallthrough
	case "pf-packet":
		// 使用PF_PACKET发送器
		pfpacketSender, err := NewPF_PACKETPacketSender(device, mtu)
		if err == nil {
			return pfpacketSender, nil
		}
		// PF_PACKET 失败，回退到 PCAP
		fmt.Printf("PF_PACKET 创建失败 (%v)，尝试回退到 PCAP...\n", err)
		fallthrough
	case "bpf":
		// 使用BPF发送器
		bpfSender, err := NewBPFPacketSender(device, mtu)
		if err == nil {
			return bpfSender, nil
		}
		// BPF 失败，回退到 PCAP
		fmt.Printf("BPF 创建失败 (%v)，尝试回退到 PCAP...\n", err)
		fallthrough
	default:
		// 使用PCAP发送器（最终回退）
		pcapSender, err := NewLibPcapPacketSender(device, mtu)
		if err == nil {
			return pcapSender, nil
		}
		// PCAP 也失败了
		fmt.Printf("PCAP 创建失败 (%v)\n", err)
	}
	return nil, fmt.Errorf("未找到可用的数据包发送器实现 %s", device)
}
