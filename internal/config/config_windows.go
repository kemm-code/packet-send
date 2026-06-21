//go:build windows

package config

// getDefaultSenderType 根据不同的操作系统返回默认的发送器类型
func getDefaultSenderType() string {
	// Windows 默认为 pcap
	return "pcap"
}
