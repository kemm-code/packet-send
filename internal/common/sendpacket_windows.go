//go:build windows

package common

import (
	"fmt"
)

// NewBPFPacketSender 创建BPF数据包发送器（Windows版本）
// Windows不支持BPF，返回错误信息
func NewBPFPacketSender(device string, mtu int) (*BPFPacketSender, error) {
	return nil, fmt.Errorf("BPF not supported on Windows, please use PCAP sender")
}

// Send 发送数据包
func (s *BPFPacketSender) Send(data []byte) error {
	return fmt.Errorf("BPF not supported on Windows systems")
}

// Close 关闭发送器
func (s *BPFPacketSender) Close() error {
	return fmt.Errorf("BPF not supported on Windows systems")
}

// GetStats 获取发送统计信息
func (s *BPFPacketSender) GetStats() *SendStats {
	return &SendStats{}
}

// PF_PACKETPacketSender PF_PACKET实现的数据包发送器
type PF_PACKETPacketSender struct {
	fd     int
	device string
	stats  SendStats // 发送统计信息
}

// Send 发送数据包
func (s *PF_PACKETPacketSender) Send(data []byte) error {
	return fmt.Errorf("PF_PACKET not supported on Windows systems")
}

// Close 关闭发送器
func (s *PF_PACKETPacketSender) Close() error {
	return fmt.Errorf("PF_PACKET not supported on Windows systems")
}

// GetStats 获取发送统计信息
func (s *PF_PACKETPacketSender) GetStats() *SendStats {
	return &s.stats
}

// NewPF_PACKETPacketSender 创建PF_PACKET数据包发送器（Windows版本）
// Windows不支持PF_PACKET，返回错误信息
func NewPF_PACKETPacketSender(device string, mtu int) (*PF_PACKETPacketSender, error) {
	return nil, fmt.Errorf("PF_PACKET not supported on Windows systems, please use PCAP sender")
}

// TXRingPacketSender TX_RING 零拷贝数据包发送器（Windows 存根）
type TXRingPacketSender struct {
	fd     int
	device string
	stats  SendStats
}

// Send 发送数据包
func (s *TXRingPacketSender) Send(data []byte) error {
	return fmt.Errorf("TX_RING not supported on Windows systems")
}

// Close 关闭发送器
func (s *TXRingPacketSender) Close() error {
	return fmt.Errorf("TX_RING not supported on Windows systems")
}

// GetStats 获取发送统计信息
func (s *TXRingPacketSender) GetStats() *SendStats {
	return &s.stats
}

// NewTXRingPacketSender 创建 TX_RING 零拷贝数据包发送器（Windows 存根）
func NewTXRingPacketSender(device string, mtu int) (*TXRingPacketSender, error) {
	return nil, fmt.Errorf("TX_RING not supported on Windows systems, please use PCAP sender")
}
