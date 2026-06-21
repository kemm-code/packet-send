//go:build darwin

package common

import (
	"os/exec"
)

// ShowErrorDialog 在 MacOS 平台上显示错误对话框
func ShowErrorDialog(title, message string) {
	// 使用 osascript 命令显示系统对话框
	cmd := exec.Command("osascript", "-e",
		`display dialog "`+message+`" with title "`+title+`" with icon information buttons {"确定"} default button "确定"`)
	cmd.Run()
}
