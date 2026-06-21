//go:build linux && cgo

package common

/*
#include <linux/if_packet.h>
#include <sys/mman.h>
#include <sys/socket.h>
#include <string.h>
#include <errno.h>
#include <unistd.h>
#include <stdint.h>
#include <pthread.h>

// TX_RING 配置结构
typedef struct {
    int fd;
    unsigned int mtu;
    unsigned int block_size;
    unsigned int block_nr;
    unsigned int frame_size;
    unsigned int frame_nr;
    void *tx_head;
    unsigned int tx_index;
    unsigned int tx_size;
} txring_config_t;

// 初始化 TX_RING
static int txring_init_config(txring_config_t *cfg) {
    struct tpacket_req req;
    int mode_loss = 0;
    unsigned int pg, bs, s, mult;

    pg = getpagesize();
    s = cfg->mtu + TPACKET_HDRLEN;

    memset(&req, 0, sizeof(req));

    // 计算合适的块大小和帧大小
    // 如果帧大小小于等于页大小，使用单页多帧模式
    // 否则使用多页单帧模式
    if (s <= pg) {
        // 单页多帧模式：一个页可以容纳多个帧
        mult = pg / s;
        if (mult == 0) mult = 1;
        req.tp_block_size = pg;
        req.tp_frame_size = pg / mult;
    } else {
        // 多页单帧模式：一个帧需要多个页
        mult = 1;
        bs = pg;
        while (bs < s) {
            bs += pg;
            mult++;
        }
        req.tp_block_size = bs;
        req.tp_frame_size = bs / mult;
    }

    req.tp_block_nr = 1000;
    req.tp_frame_nr = mult * req.tp_block_nr;

    // 设置 PACKET_LOSS
    if (setsockopt(cfg->fd, SOL_PACKET, PACKET_LOSS, &mode_loss, sizeof(mode_loss)) < 0) {
        return -1;
    }

    // 启用 TX_RING
    if (setsockopt(cfg->fd, SOL_PACKET, PACKET_TX_RING, &req, sizeof(req)) < 0) {
        return -2;
    }

    // 内存映射
    cfg->tx_size = req.tp_block_size * req.tp_block_nr;
    cfg->tx_head = mmap(0, cfg->tx_size, PROT_READ | PROT_WRITE, MAP_SHARED, cfg->fd, 0);
    if (cfg->tx_head == MAP_FAILED) {
        return -3;
    }

    cfg->block_size = req.tp_block_size;
    cfg->block_nr = req.tp_block_nr;
    cfg->frame_size = req.tp_frame_size;
    cfg->frame_nr = req.tp_frame_nr;
    cfg->tx_index = 0;

    return 0;
}

// 发送数据包到 TX_RING
static int txring_send_packet(txring_config_t *cfg, const void *data, unsigned int len) {
    struct tpacket_hdr *hdr;
    char *to_data;
    unsigned int start_index = cfg->tx_index;
    int first_loop = 1;
    int tdata_offset = TPACKET_HDRLEN - sizeof(struct sockaddr_ll);

    while (1) {
        hdr = (struct tpacket_hdr *)((char *)cfg->tx_head + (cfg->frame_size * cfg->tx_index));
        to_data = (char *)hdr + tdata_offset;

        volatile uint32_t status = (uint32_t)hdr->tp_status;

        if (status == TP_STATUS_AVAILABLE) {
            if (len > cfg->frame_size) {
                len = cfg->frame_size;
            }
            memcpy(to_data, data, len);
            hdr->tp_len = len;
            hdr->tp_status = TP_STATUS_SEND_REQUEST;

            int sent_len = hdr->tp_len;

            cfg->tx_index++;
            if (cfg->tx_index >= cfg->frame_nr) {
                cfg->tx_index = 0;
                first_loop = 0;
            }

            return sent_len;
        } else if (status == TP_STATUS_WRONG_FORMAT) {
            cfg->tx_index++;
            if (cfg->tx_index >= cfg->frame_nr) {
                cfg->tx_index = 0;
                first_loop = 0;
            }
            continue;
        }

        // 缓冲区满，检查是否遍历完所有帧
        cfg->tx_index++;
        if (cfg->tx_index >= cfg->frame_nr) {
            cfg->tx_index = 0;
            first_loop = 0;
        }

        if (cfg->tx_index == start_index && !first_loop) {
            errno = ENOBUFS;
            return -1;
        }

        // 短暂等待
        usleep(0);
    }
}

// 触发发送
static int txring_flush(int fd) {
    return sendto(fd, NULL, 0, MSG_DONTWAIT, NULL, 0);
}

// 清理 TX_RING
static void txring_cleanup(txring_config_t *cfg) {
    if (cfg->tx_head && cfg->tx_head != MAP_FAILED) {
        munmap(cfg->tx_head, cfg->tx_size);
        cfg->tx_head = NULL;
    }
}

// 后台刷新线程（模仿 tcpreplay 的 txring_send 线程）
// 持续检测并发送所有标记为 TP_STATUS_SEND_REQUEST 的帧
static volatile int txring_shutdown_flag = 0;

void txring_set_shutdown(int val) {
    txring_shutdown_flag = val;
}

int txring_get_shutdown(void) {
    return txring_shutdown_flag;
}

void* txring_flush_thread(void *arg) {
    int fd = (int)(uintptr_t)arg;  // 直接转换，不读取 Go 指针
    int ec_send;

    while (!txring_shutdown_flag) {
        // 发送所有缓冲区中标记为 TP_STATUS_SEND_REQUEST 的帧
        ec_send = sendto(fd, NULL, 0, MSG_DONTWAIT, NULL, 0);

        if (ec_send < 0) {
            // 没有待发送的包，短暂休眠避免 CPU 空转
            usleep(100); // 100 微秒
        }
    }

    return NULL;
}

// 获取 errno
static int get_last_errno(void) {
    return errno;
}
*/
import "C"
import (
	"fmt"
	"net"
	"syscall"
	"unsafe"
)

// TXRingPacketSender TX_RING 零拷贝数据包发送器
type TXRingPacketSender struct {
	fd        int
	device    string
	config    C.txring_config_t
	stats     SendStats
	flushDone chan struct{} // 用于通知后台线程退出
}

// Send 发送数据包（零拷贝）
func (s *TXRingPacketSender) Send(data []byte) error {
	// 安全检查：确保 TX_RING 已初始化
	if s.config.tx_head == nil {
		return fmt.Errorf("TX_RING not initialized or mmap failed")
	}

	const maxRetries = 10
	var retries int

	for retries = 0; retries < maxRetries; retries++ {
		// 使用 CGO 调用 TX_RING 发送
		// 注意：虽然 Go 1.21+ 对 CGO 指针有严格检查，但这里 data 是切片数据
		// C 代码会立即 memcpy 复制数据，不会保存指针，因此是安全的
		dataPtr := unsafe.Pointer(&data[0])
		sentLen := C.txring_send_packet(&s.config, dataPtr, C.uint(len(data)))

		if sentLen > 0 {
			// 发送成功，更新统计
			s.stats.BytesSent += uint64(sentLen)
			s.stats.PacketsSent++
			return nil
		}

		// 发送失败，检查错误类型
		if sentLen == -1 {
			errno := syscall.Errno(C.get_last_errno())
			switch errno {
			case syscall.ENOBUFS:
				s.stats.RetryENOBUFS++
				continue
			case syscall.EAGAIN:
				s.stats.RetryEAGAIN++
				continue
			default:
				s.stats.PacketsFailed++
				return fmt.Errorf("txring send error: %v", errno)
			}
		}
	}

	s.stats.PacketsFailed++
	return fmt.Errorf("txring send failed after %d retries", maxRetries)
}

// Close 关闭发送器
func (s *TXRingPacketSender) Close() error {
	fmt.Printf("关闭 TX_RING 设备: %s\n", s.device)

	// 通知后台线程退出
	C.txring_set_shutdown(1)
	<-s.flushDone // 等待后台线程退出

	// 触发最后一次发送
	C.txring_flush(C.int(s.fd))

	// 清理内存映射
	C.txring_cleanup(&s.config)

	// 关闭 socket
	if s.fd > 0 {
		return syscall.Close(s.fd)
	}
	return nil
}

// GetStats 获取发送统计信息
func (s *TXRingPacketSender) GetStats() *SendStats {
	return &s.stats
}

// NewTXRingPacketSender 创建 TX_RING 零拷贝数据包发送器
func NewTXRingPacketSender(device string, mtu int) (*TXRingPacketSender, error) {
	// 创建 PF_PACKET socket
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

	// 初始化 TX_RING 配置
	sender := &TXRingPacketSender{
		fd:        fd,
		device:    device,
		flushDone: make(chan struct{}),
	}
	sender.config.fd = C.int(fd)
	sender.config.mtu = C.uint(mtu)

	// 调用 C 函数初始化 TX_RING
	result := C.txring_init_config(&sender.config)
	if result < 0 {
		syscall.Close(fd)
		switch result {
		case -1:
			return nil, fmt.Errorf("failed to set PACKET_LOSS option")
		case -2:
			return nil, fmt.Errorf("failed to enable TX_RING (kernel may not support it)")
		case -3:
			return nil, fmt.Errorf("failed to mmap TX_RING buffer")
		default:
			return nil, fmt.Errorf("TX_RING initialization failed (code: %d)", result)
		}
	}

	// 启动后台刷新线程（模仿 tcpreplay）
	C.txring_set_shutdown(0) // 重置关闭标志
	// 直接传递 fd 值，而不是指针（避免 CGO Go pointer 检查）
	go func(fd int) {
		C.txring_flush_thread(unsafe.Pointer(uintptr(fd)))
		close(sender.flushDone)
	}(sender.fd)

	fmt.Printf("打开 TX_RING 设备: %s (blocks: %d, frames: %d, frame_size: %d)\n",
		device,
		sender.config.block_nr,
		sender.config.frame_nr,
		sender.config.frame_size)

	return sender, nil
}
