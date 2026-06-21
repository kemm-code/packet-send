package common

// CheckSingleInstance 检查是否已经有实例在运行
func CheckSingleInstance() error {
	// 这里会根据构建标签自动调用不同的实现
	// Windows 系统会调用 checkSingleInstanceWindows
	// Unix/Linux/macOS 系统会调用 checkSingleInstanceUnix
	return checkSingleInstance()
}

// ReleaseSingleInstance 释放单实例锁
func ReleaseSingleInstance() {
	releaseSingleInstance()
}
