//go:build !windows
// +build !windows

package common

import (
	"os"
	"path/filepath"
	"syscall"
)

// 全局变量，用于保持锁的状态
var (
	lockFile *os.File
)

// checkSingleInstance 检查 Unix/Linux/macOS 系统上是否已经有实例在运行
func checkSingleInstance() error {
	// Unix/Linux/macOS 系统使用文件锁
	// 使用系统临时目录存放锁文件，这样在进程退出时会自动清理
	lockFilePath := filepath.Join(os.TempDir(), ".packet-replay.lock")
	var err error
	lockFile, err = os.Create(lockFilePath)
	if err != nil {
		return err
	}

	// 尝试获取文件锁
	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lockFile.Close()
		lockFile = nil
		return ErrAlreadyRunning
	}
	return nil
}

// releaseSingleInstance 释放单实例锁
func releaseSingleInstance() {
	if lockFile != nil {
		lockFile.Close()
		lockFile = nil
	}
}
