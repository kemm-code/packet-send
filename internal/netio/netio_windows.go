//go:build windows

package netio

import (
	"fmt"

	"github.com/StackExchange/wmi"
)

// Win32_NetworkAdapter WMI结构体定义
type Win32_NetworkAdapter struct {
	Name            string
	NetConnectionID string
	GUID            string
}

// GetPcapDeviceName 根据接口名称获取PCAP设备名
func GetPcapDeviceName(ifName string) (string, error) {
	var results []Win32_NetworkAdapter
	query := fmt.Sprintf("SELECT * FROM Win32_NetworkAdapter WHERE NetConnectionID='%s'", ifName)
	err := wmi.Query(query, &results)
	if err != nil {
		return "", fmt.Errorf("WMI查询失败: %v", err)
	}
	if len(results) == 0 {
		return "", fmt.Errorf("未找到接口: %s", ifName)
	}
	return fmt.Sprintf(`\Device\NPF_%s`, results[0].GUID), nil
}
