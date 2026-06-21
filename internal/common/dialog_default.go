//go:build !windows && !darwin

package common

import (
	"log"
)

// ShowErrorDialog 在其他平台上显示错误对话框
func ShowErrorDialog(title, message string) {
	// 在其他平台上，我们只是记录错误信息
	log.Printf("%s: %s", title, message)
}
