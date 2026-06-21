//go:build linux

package config

// getDefaultSenderType 根据不同的操作系统返回默认的发送器类型
func getDefaultSenderType() string {
	// Linux 优先为 tx-ring（零拷贝），再是 pf-packet
	return "tx-ring"
}
