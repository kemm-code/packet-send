//go:build linux && !cgo

package common

import (
	"fmt"
)

// TXRingPacketSender TX_RING 零拷贝数据包发送器（非 CGO 存根）
type TXRingPacketSender struct {
	fd     int
	device string
	stats  SendStats
}

// Send 发送数据包
func (s *TXRingPacketSender) Send(data []byte) error {
	return fmt.Errorf("TX_RING requires CGO, please rebuild with CGO enabled")
}

// Close 关闭发送器
func (s *TXRingPacketSender) Close() error {
	return fmt.Errorf("TX_RING requires CGO, please rebuild with CGO enabled")
}

// GetStats 获取发送统计信息
func (s *TXRingPacketSender) GetStats() *SendStats {
	return &s.stats
}

// NewTXRingPacketSender 创建 TX_RING 零拷贝数据包发送器（非 CGO 存根）
func NewTXRingPacketSender(device string, mtu int) (*TXRingPacketSender, error) {
	return nil, fmt.Errorf("TX_RING requires CGO, please rebuild with CGO enabled")
}
