//go:build darwin

package config

// getDefaultSenderType 根据不同的操作系统返回默认的发送器类型
func getDefaultSenderType() string {
	// macOS 优先为 bpf，再是 pcap
	return "bpf"
}
