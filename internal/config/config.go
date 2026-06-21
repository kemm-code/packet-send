package config

import (
	"encoding/json"
	"os"
)

// 构建类型常量
const (
	BuildTypeServer  = "server"
	BuildTypeDesktop = "desktop"
)

// Config 应用配置结构
type Config struct {
	// 网络配置
	Network struct {
		MTU        int    `json:"mtu"`         // 最大传输单元
		SenderType string `json:"sender_type"` // 发送器类型，可选值: tx-ring, bpf, pcap, pf-packet
	} `json:"network"`

	// 应用配置
	App struct {
		Title    map[string]string `json:"title"`     // 应用标题，支持多语言
		Width    int               `json:"width"`     // 窗口宽度
		Height   int               `json:"height"`    // 窗口高度
		LogLevel string            `json:"log_level"` // 日志级别
		Language string            `json:"language"`  // 语言设置
	} `json:"app"`

	// HTTP 服务配置
	HTTP struct {
		IP   string `json:"ip"`   // 服务器监听 IP 地址
		Port int    `json:"port"` // 服务器监听端口
		// 文件系统配置
		FileSystem struct {
			RootDirectory string `json:"root_directory"` // 服务器文件系统根目录
		} `json:"file_system"`
	} `json:"http"`
}

// Default 返回默认配置
func Default() *Config {
	return &Config{
		Network: struct {
			MTU        int    `json:"mtu"` // 最大传输单元
			SenderType string `json:"sender_type"`
		}{
			MTU:        1600,
			SenderType: getDefaultSenderType(),
		},
		App: struct {
			Title    map[string]string `json:"title"`
			Width    int               `json:"width"`
			Height   int               `json:"height"`
			LogLevel string            `json:"log_level"`
			Language string            `json:"language"`
		}{
			Title: map[string]string{
				"zh": "网络数据包播放器",
				"en": "Network Packet Player",
			},
			Width:    1000,
			Height:   800,
			LogLevel: "info",
			Language: "zh", // 默认中文
		},
		HTTP: struct {
			IP         string `json:"ip"`
			Port       int    `json:"port"`
			FileSystem struct {
				RootDirectory string `json:"root_directory"`
			} `json:"file_system"`
		}{
			IP:   "localhost",
			Port: 8080,
			FileSystem: struct {
				RootDirectory string `json:"root_directory"`
			}{
				RootDirectory: ".", // 默认使用当前目录作为根目录
			},
		},
	}
}

// Load 从文件加载配置
func Load(path string) (*Config, error) {
	// 检查文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return Default(), nil
	}

	// 读取文件内容
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// 解析JSON
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		// 如果解析失败，尝试解析到临时结构（处理旧格式的配置文件）
		type TempConfig struct {
			Network struct {
				MTU        int    `json:"mtu"`
				SenderType string `json:"sender_type"`
			} `json:"network"`
			App struct {
				Title    string `json:"title"`
				Width    int    `json:"width"`
				Height   int    `json:"height"`
				LogLevel string `json:"log_level"`
				Language string `json:"language"`
			} `json:"app"`
			HTTP struct {
				IP         string `json:"ip"`
				Port       int    `json:"port"`
				FileSystem struct {
					RootDirectory string `json:"root_directory"`
				} `json:"file_system"`
			} `json:"http"`
		}

		var tempCfg TempConfig
		if err := json.Unmarshal(data, &tempCfg); err != nil {
			// 如果临时结构也解析失败，返回默认配置
			return Default(), nil
		}

		// 将临时结构转换为新结构
		cfg.Network = tempCfg.Network
		cfg.App.Width = tempCfg.App.Width
		cfg.App.Height = tempCfg.App.Height
		cfg.App.LogLevel = tempCfg.App.LogLevel
		cfg.App.Language = tempCfg.App.Language
		cfg.HTTP = tempCfg.HTTP

		// 将字符串类型的title转换为map[string]string类型
		cfg.App.Title = map[string]string{
			"zh": tempCfg.App.Title,
			"en": tempCfg.App.Title,
		}
	}

	return &cfg, nil
}

// Save 保存配置到文件
func (c *Config) Save(path string) error {
	// 序列化JSON
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	// 写入文件
	return os.WriteFile(path, data, 0644)
}
