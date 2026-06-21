package main

import (
	"fmt"

	"packet-replay/internal/cli"
	"packet-replay/internal/config"
)

func main() {
	// 加载配置
	cfg, err := config.Load("config.json")
	if err != nil {
		fmt.Printf("警告: %v, 使用默认配置\n", err)
		cfg = config.Default()
	}

	// 创建命令行接口
	cliApp := cli.NewCLI(cfg)

	// 运行命令行接口
	if err := cliApp.Run(); err != nil {
		fmt.Printf("错误: %v\n", err)
	}
}
