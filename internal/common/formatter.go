package common

import (
	"fmt"
	"time"
)

// Formatter 格式化接口
type Formatter interface {
	// FormatTime 格式化时间戳，返回纳秒精度的时间字符串
	FormatTime(t time.Time) string
	// FormatDuration 格式化持续时间，返回纳秒精度的持续时间字符串
	FormatDuration(d time.Duration) string
	// FormatPacketRate 格式化数据包速率，返回格式化的速率字符串
	FormatPacketRate(rate float64) string
	// FormatBandwidthRate 格式化带宽速率，返回格式化的速率字符串
	FormatBandwidthRate(rate float64) string
}

// DefaultFormatter 默认格式化实现
type DefaultFormatter struct{}

// FormatTime 格式化时间戳，返回纳秒精度的时间字符串
func (f *DefaultFormatter) FormatTime(t time.Time) string {
	return fmt.Sprintf("%s.%09d", t.Format("2006-01-02 15:04:05"), t.Nanosecond())
}

// FormatDuration 格式化持续时间，返回纳秒精度的持续时间字符串
func (f *DefaultFormatter) FormatDuration(d time.Duration) string {
	return fmt.Sprintf("%.9f seconds", d.Seconds())
}

// FormatPacketRate 格式化数据包速率，返回格式化的速率字符串
func (f *DefaultFormatter) FormatPacketRate(rate float64) string {
	return fmt.Sprintf("%.2f pps", rate)
}

// FormatBandwidthRate 格式化带宽速率，返回格式化的速率字符串
func (f *DefaultFormatter) FormatBandwidthRate(rate float64) string {
	return fmt.Sprintf("%.2f KB/s", rate)
}

var (
	// DefaultFormatterInstance 默认格式化器实例
	DefaultFormatterInstance = &DefaultFormatter{}
)
