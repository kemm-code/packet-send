package common

import "errors"

// 定义错误
var (
	// ErrAlreadyRunning 表示应用程序已经在运行中
	ErrAlreadyRunning = errors.New("应用程序已经在运行中，只能打开一个实例")
)
