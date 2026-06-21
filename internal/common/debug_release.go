//go:build release

package common

// DebugLevel 调试级别类型
type DebugLevel int

// 调试级别常量
const (
	DebugOff  DebugLevel = 0 // 关闭调试
	Debug1    DebugLevel = 1 // 调试级别1
	Debug2    DebugLevel = 2 // 调试级别2
	Debug3    DebugLevel = 3 // 调试级别3
	Debug4    DebugLevel = 4 // 调试级别4
	Debug5    DebugLevel = 5 // 调试级别5
)

// DebugLogger 调试日志记录器
type DebugLogger struct{}

// NewDebugLogger 创建新的调试日志记录器
func NewDebugLogger(level DebugLevel) *DebugLogger {
	return &DebugLogger{}
}

// Dbg 通用调试日志，根据级别输出
func (d *DebugLogger) Dbg(level DebugLevel, format string, v ...interface{}) {
	// Release 版本为空实现
}

// Dbg1 调试级别1
func (d *DebugLogger) Dbg1(format string, v ...interface{}) {
	// Release 版本为空实现
}

// Dbg2 调试级别2
func (d *DebugLogger) Dbg2(format string, v ...interface{}) {
	// Release 版本为空实现
}

// Dbg3 调试级别3
func (d *DebugLogger) Dbg3(format string, v ...interface{}) {
	// Release 版本为空实现
}

// Dbg4 调试级别4
func (d *DebugLogger) Dbg4(format string, v ...interface{}) {
	// Release 版本为空实现
}

// SetLevel 设置调试级别
func (d *DebugLogger) SetLevel(level DebugLevel) {
	// Release 版本为空实现
}

// GetLevel 获取当前调试级别
func (d *DebugLogger) GetLevel() DebugLevel {
	return DebugOff
}

// DefaultDebugLogger 默认调试日志记录器
var DefaultDebugLogger = NewDebugLogger(DebugOff)

// SetDefaultDebugLevel 设置默认调试级别
func SetDefaultDebugLevel(level DebugLevel) {
	// Release 版本为空实现
}

// Dbg 全局调试日志函数
func Dbg(level DebugLevel, format string, v ...interface{}) {
	// Release 版本为空实现
}

// Dbg1 全局调试级别1函数
func Dbg1(format string, v ...interface{}) {
	// Release 版本为空实现
}

// Dbg2 全局调试级别2函数
func Dbg2(format string, v ...interface{}) {
	// Release 版本为空实现
}

// Dbg3 全局调试级别3函数
func Dbg3(format string, v ...interface{}) {
	// Release 版本为空实现
}

// Dbg4 全局调试级别4函数
func Dbg4(format string, v ...interface{}) {
	// Release 版本为空实现
}

// Dbg5 调试级别5
func (d *DebugLogger) Dbg5(format string, v ...interface{}) {
	// Release 版本为空实现
}

// Dbg5 全局调试级别5函数
func Dbg5(format string, v ...interface{}) {
	// Release 版本为空实现
}
