//go:build darwin || freebsd || openbsd

package common

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// macOS BPF ioctl 命令常量
const (
	BIOCSETIF      = 0x8020426c
	BIOCPROMISC    = 0x20004269
	BIOCGBLEN      = 0x40044266
	BIOCSBLEN      = 0xc0044266
	BIOCSHDRCMPLT  = 0x80044270
	SIOCGIFADDR    = 0xc0206921
	SIOCGIFNETMASK = 0xc0206925
	SIOCGIFHWADDR  = 0xc0206927
	SIOCGIFFLAGS   = 0xc0206911
)

// 手动实现 ifreq 结构体（macOS 版本）
type ifreq struct {
	Name  [syscall.IFNAMSIZ]byte
	Flags uint16
	Pad   [24]byte
}

type ifreqIndex struct {
	Name  [syscall.IFNAMSIZ]byte
	Index int32
	Pad   [20]byte
}

type ifreqMac struct {
	Name [syscall.IFNAMSIZ]byte
	Addr [6]byte
	Pad  [18]byte
}

type ifreqAddr struct {
	Name [syscall.IFNAMSIZ]byte
	Addr syscall.RawSockaddrInet4
	Pad  [8]byte
}

func openBpfDevice() (int, error) {
	for i := 0; i < 10; i++ {
		device := fmt.Sprintf("/dev/bpf%d", i)
		fd, err := syscall.Open(device, syscall.O_RDWR, 0)
		if err == nil {
			return fd, nil
		}
		if os.IsNotExist(err) && i < 9 {
			continue
		}
	}
	return -1, fmt.Errorf("没有可用的 BPF 设备")
}

func bpfBindInterface(fd int, ifName string) error {
	// 创建 ifreq 结构
	var ifr ifreq
	copy(ifr.Name[:], ifName)

	// 调用 ioctl
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(BIOCSETIF),
		uintptr(unsafe.Pointer(&ifr)),
	)

	if errno != 0 {
		return fmt.Errorf("ioctl BIOCSETIF 失败: %v", errno)
	}
	return nil
}

func bpfPromiscuous(fd int, enable int) error {
	var value uint32
	if enable != 0 {
		value = 1
	}

	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(BIOCPROMISC),
		uintptr(unsafe.Pointer(&value)),
	)

	if errno != 0 {
		return fmt.Errorf("ioctl BIOCPROMISC 失败: %v", errno)
	}
	return nil
}

// NewBPFPacketSender 创建BPF数据包发送器（Unix版本）
func NewBPFPacketSender(device string, mtu int) (*BPFPacketSender, error) {
	// 1. 打开BPF设备
	bpfFd, err := openBpfDevice()
	if err != nil {
		return nil, err
	}

	// 2. 设置缓冲区大小
	bufLen := uint32(4096)
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(bpfFd),
		uintptr(BIOCSBLEN),
		uintptr(unsafe.Pointer(&bufLen)),
	)
	if errno != 0 {
		return nil, fmt.Errorf("设置缓冲区大小失败: %v", errno)
	}

	// 3. 绑定到网络接口（如en0）
	if err := bpfBindInterface(bpfFd, device); err != nil {
		return nil, fmt.Errorf("绑定接口失败: %w", err)
	}

	// 4. 启用混杂模式
	if err := bpfPromiscuous(bpfFd, 1); err != nil {
		fmt.Printf("警告: 无法启用混杂模式: %v\n", err)
	}

	// 5. 启用源 MAC 地址伪造（参考 tcpreplay 第 1230-1235 行）
	_, _, errno = syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(bpfFd),
		uintptr(BIOCSHDRCMPLT),
		uintptr(unsafe.Pointer(&([]uint32{1}[0]))),
	)
	if errno != 0 {
		fmt.Printf("警告: 无法启用源 MAC 地址伪造 (BIOCSHDRCMPLT): %v\n", errno)
	}

	fmt.Printf("打开 BPF 设备: %s\n", device)
	return &BPFPacketSender{fd: bpfFd, device: device}, nil
}

// Send 发送数据包（参考 tcpreplay 的 sendpacket() 函数，带重试机制）
func (s *BPFPacketSender) Send(data []byte) error {
	const maxRetries = 10
	var retries int

	for retries = 0; retries < maxRetries; retries++ {
		// 使用 write() 系统调用发送数据（参考 tcpreplay 第 362 行）
		n, err := syscall.Write(s.fd, data)
		if err == nil {
			// 发送成功，更新统计
			if n == len(data) {
				s.stats.BytesSent += uint64(n)
				s.stats.PacketsSent++
				return nil
			}
			// 部分发送（截断）
			s.stats.TruncPackets++
			return fmt.Errorf("only sent %d bytes out of %d", n, len(data))
		}

		// 检查错误类型，决定是否重试（参考 tcpreplay 第 365-385 行）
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
func (s *BPFPacketSender) Close() error {
	fmt.Printf("关闭 BPF 设备: %s\n", s.device)
	if s.fd > 0 {
		return syscall.Close(s.fd)
	}
	return nil
}

// GetStats 获取发送统计信息
func (s *BPFPacketSender) GetStats() *SendStats {
	return &s.stats
}

// PF_PACKETPacketSender PF_PACKET实现的数据包发送器
type PF_PACKETPacketSender struct {
	fd     int
	device string
	stats  SendStats // 发送统计信息
}

// Send 发送数据包
func (s *PF_PACKETPacketSender) Send(data []byte) error {
	return fmt.Errorf("PF_PACKET not supported on Unix systems")
}

// Close 关闭发送器
func (s *PF_PACKETPacketSender) Close() error {
	return nil
}

// GetStats 获取发送统计信息
func (s *PF_PACKETPacketSender) GetStats() *SendStats {
	return &s.stats
}

// NewPF_PACKETPacketSender 创建PF_PACKET数据包发送器（Unix版本）
func NewPF_PACKETPacketSender(device string, mtu int) (*PF_PACKETPacketSender, error) {
	return nil, fmt.Errorf("PF_PACKET not supported on Unix systems, please use BPF sender")
}

// TXRingPacketSender TX_RING 零拷贝数据包发送器（Unix/macOS 存根）
type TXRingPacketSender struct {
	fd     int
	device string
	stats  SendStats
}

// Send 发送数据包
func (s *TXRingPacketSender) Send(data []byte) error {
	return fmt.Errorf("TX_RING not supported on Unix/macOS systems")
}

// Close 关闭发送器
func (s *TXRingPacketSender) Close() error {
	return fmt.Errorf("TX_RING not supported on Unix/macOS systems")
}

// GetStats 获取发送统计信息
func (s *TXRingPacketSender) GetStats() *SendStats {
	return &s.stats
}

// NewTXRingPacketSender 创建 TX_RING 零拷贝数据包发送器（Unix/macOS 存根）
func NewTXRingPacketSender(device string, mtu int) (*TXRingPacketSender, error) {
	return nil, fmt.Errorf("TX_RING not supported on Unix/macOS systems, please use BPF sender")
}
