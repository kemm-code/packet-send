//go:build windows
// +build windows

package common

import (
	"golang.org/x/sys/windows"
)

// 全局变量，用于保持 Windows 系统互斥体的状态
var (
	mutex windows.Handle
)

// checkSingleInstance 检查 Windows 系统上是否已经有实例在运行
func checkSingleInstance() error {
	// Windows 系统使用命名互斥体
	mutexName, err := windows.UTF16PtrFromString("packet-replay-mutex")
	if err != nil {
		return err
	}
	var createMutexErr error
	mutex, createMutexErr = windows.CreateMutex(nil, false, mutexName)
	if createMutexErr != nil {
		return ErrAlreadyRunning
	}

	// 检查互斥体是否已经存在
	if windows.GetLastError() == windows.ERROR_ALREADY_EXISTS {
		windows.CloseHandle(mutex)
		mutex = 0
		return ErrAlreadyRunning
	}
	return nil
}

// releaseSingleInstance 释放单实例锁
func releaseSingleInstance() {
	if mutex != 0 {
		windows.CloseHandle(mutex)
		mutex = 0
	}
}
