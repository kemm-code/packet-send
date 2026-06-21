//go:build unix && !linux

package netio

import (
	"fmt"
	"net"
)

// GetPcapDeviceName 根据接口名称获取PCAP设备名（Unix版本，包括macOS）
func GetPcapDeviceName(ifName string) (string, error) {
	iface, err := net.InterfaceByName(ifName)
	if err != nil {
		return "", fmt.Errorf("未找到接口: %s %v", ifName, err)
	}
	return iface.Name, nil
}
