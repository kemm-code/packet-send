//go:build linux

package common

import (
	"fmt"
	"net"
	"syscall"
)

// BPF版本常量
const (
	BPF_MAJOR_VERSION = 1
	BPF_MINOR_VERSION = 1
)

// BPF版本结构体
type bpfVersion struct {
	bvMajor uint16
	bvMinor uint16
}

// NewBPFPacketSender 创建BPF数据包发送器（Linux版本）
// 参考tcpreplay的sendpacket_open_bpf函数实现
func NewBPFPacketSender(device string, mtu int) (*BPFPacketSender, error) {
	return nil, fmt.Errorf("BPF not supported on Linux, please use PCAP sender")
}

// Send 发送数据包
func (s *BPFPacketSender) Send(data []byte) error {
	return fmt.Errorf("BPF not supported on Linux systems")
}

// Close 关闭发送器
func (s *BPFPacketSender) Close() error {
	return fmt.Errorf("BPF not supported on Linux systems")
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

// Send 发送数据包（参考 tcpreplay 的 sendpacket() 函数，带重试机制）
func (s *PF_PACKETPacketSender) Send(data []byte) error {
	const maxRetries = 10
	var retries int

	for retries = 0; retries < maxRetries; retries++ {
		// 使用 send() 系统调用发送数据（参考 tcpreplay 第 330 行）
		err := syscall.Sendto(s.fd, data, 0, nil)
		if err == nil {
			// 发送成功，更新统计
			s.stats.BytesSent += uint64(len(data))
			s.stats.PacketsSent++
			return nil
		}

		// 检查错误类型，决定是否重试（参考 tcpreplay 第 336-352 行）
		if errno, ok := err.(syscall.Errno); ok {
			switch errno {
			case syscall.EAGAIN:
				// 达到最大 PHY 速度，重试
				s.stats.RetryEAGAIN++
				continue
			case syscall.ENOBUFS:
				// 内核缓冲区满，重试
				s.stats.RetryENOBUFS++
				continue
			default:
				// 其他错误，直接失败
				s.stats.PacketsFailed++
				return err
			}
		}

		// 非 syscall.Errno 类型的错误
		s.stats.PacketsFailed++
		return err
	}

	// 达到最大重试次数
	s.stats.PacketsFailed++
	return fmt.Errorf("packet send failed after %d retries", maxRetries)
}

// Close 关闭发送器
func (s *PF_PACKETPacketSender) Close() error {
	fmt.Printf("关闭 PF_PACKET 设备: %s\n", s.device)
	if s.fd > 0 {
		return syscall.Close(s.fd)
	}
	return nil
}

// GetStats 获取发送统计信息
func (s *PF_PACKETPacketSender) GetStats() *SendStats {
	return &s.stats
}

// NewPF_PACKETPacketSender 创建PF_PACKET数据包发送器（Linux专用）
func NewPF_PACKETPacketSender(device string, mtu int) (*PF_PACKETPacketSender, error) {
	// 创建PF_PACKET socket
	fd, err := syscall.Socket(syscall.AF_PACKET, syscall.SOCK_RAW, syscall.ETH_P_ALL)
	if err != nil {
		return nil, fmt.Errorf("failed to create PF_PACKET socket: %v", err)
	}

	// 获取接口索引
	iface, err := net.InterfaceByName(device)
	if err != nil {
		syscall.Close(fd)
		return nil, fmt.Errorf("failed to get interface: %v", err)
	}

	// 绑定到指定接口
	sa := &syscall.SockaddrLinklayer{
		Ifindex:  iface.Index,
		Protocol: syscall.ETH_P_ALL,
	}
	if err := syscall.Bind(fd, sa); err != nil {
		syscall.Close(fd)
		return nil, fmt.Errorf("failed to bind to interface: %v", err)
	}

	// 检查socket错误
	errno, err := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_ERROR)
	if err != nil {
		syscall.Close(fd)
		return nil, fmt.Errorf("failed to get socket error: %v", err)
	}
	if errno != 0 {
		syscall.Close(fd)
		return nil, fmt.Errorf("socket error: %v", syscall.Errno(errno))
	}

	fmt.Printf("打开 PF_PACKET 设备: %s\n", device)
	return &PF_PACKETPacketSender{fd: fd, device: device}, nil
}
