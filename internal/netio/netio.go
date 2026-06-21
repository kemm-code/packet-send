package netio

import (
	"fmt"
	"net"
	"strings"
)

// NetworkInterface 网络接口信息
type NetworkInterface struct {
	Name        string   `json:"name"`        // 接口名称
	Description string   `json:"description"` // 接口描述
	PcapName	string
	Addresses   []string `json:"addresses"`   // IP地址列表
	IsLoopback  bool     `json:"isLoopback"`  // 是否为环回接口
	IsPhysical  bool     `json:"isPhysical"`  // 是否为物理接口
	IsUp        bool     `json:"isUp"`        // 接口是否启用
}

// List 返回所有可用的网络接口
func List() ([]NetworkInterface, error) {
	return getInterfaces()
}

// getInterfaces 返回所有可用的网络接口（内部实现）
func getInterfaces() ([]NetworkInterface, error) {
	devices, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("枚举网络设备失败: %w", err)
	}

	if len(devices) == 0 {
		return nil, fmt.Errorf("未找到任何网络设备")
	}

	interfaces := make([]NetworkInterface, 0, len(devices))
	for _, dev := range devices {
		// 获取接口的地址信息
		addrs, err := dev.Addrs()
		if err != nil {
			// 如果获取地址失败，继续处理下一个接口
			continue
		}

		addresses := make([]string, 0, len(addrs))
		for _, addr := range addrs {
			addresses = append(addresses, addr.String())
		}

		// 尝试获取PCAP设备名，如果失败则跳过
		pcapDeviceName, err := GetPcapDeviceName(dev.Name)
		if err != nil {
			// 打印错误但继续处理，确保即使PCAP设备名获取失败也能返回接口信息
			continue
		}

		iface := NetworkInterface{
			Name:        dev.Name,
			Description: dev.Name, // net.Interfaces() 不提供描述信息
			PcapName:    pcapDeviceName,
			Addresses:   addresses,
			IsLoopback:  dev.Flags&net.FlagLoopback != 0,
			IsPhysical:  isPhysical(dev.Name, dev.Name),
			IsUp:        dev.Flags&net.FlagUp != 0,
		}

		interfaces = append(interfaces, iface)
	}

	// 如果没有找到任何接口，返回错误
	if len(interfaces) == 0 {
		return nil, fmt.Errorf("未找到任何可用的网络设备")
	}

	return interfaces, nil
}

// isLoopback 检查接口是否为环回接口
func isLoopback(name string) bool {
	name = strings.ToLower(name)
	return strings.Contains(name, "loopback") ||
		strings.Contains(name, "lo0") ||
		name == "lo" ||
		strings.HasPrefix(name, "\\device\\npcap_loopback")
}

// isPhysical 检查接口是否为物理接口
func isPhysical(name, desc string) bool {
	name = strings.ToLower(name)
	desc = strings.ToLower(desc)

	// 虚拟接口标识
	virtualKeywords := []string{
		"virtual", "vmware", "vbox", "virtualbox", "hyper-v",
		"docker", "veth", "bridge", "tap", "tun", "loopback",
		"bluetooth", "vpn", "ppp",
	}

	for _, keyword := range virtualKeywords {
		if strings.Contains(name, keyword) || strings.Contains(desc, keyword) {
			return false
		}
	}

	return true
}
