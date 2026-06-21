//go:build windows

package common

import (
	"syscall"
	"unsafe"
)

var (
	user32      = syscall.NewLazyDLL("user32.dll")
	messageBoxW = user32.NewProc("MessageBoxW")
)

const (
	MB_OK              = 0x00000000
	MB_ICONINFORMATION = 0x00000040
	MB_SYSTEMMODAL     = 0x00001000
)

// ShowErrorDialog 在 Windows 平台上显示错误对话框
func ShowErrorDialog(title, message string) {
	titlePtr, _ := syscall.UTF16PtrFromString(title)
	messagePtr, _ := syscall.UTF16PtrFromString(message)

	messageBoxW.Call(
		0,                                   // hWnd
		uintptr(unsafe.Pointer(messagePtr)), // lpText
		uintptr(unsafe.Pointer(titlePtr)),   // lpCaption
		MB_OK|MB_ICONINFORMATION|MB_SYSTEMMODAL, // uType
	)
}
