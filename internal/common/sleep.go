//go:build !darwin && !linux
// +build !darwin,!linux

package common

import (
	"runtime"
	"time"
	_ "unsafe" // for go:linkname
)

//go:linkname nanotime runtime.nanotime
func nanotime() int64

// GetMonotonicTime 获取单调时钟时间（纳秒）
// Windows平台：使用 runtime.nanotime()
// macOS平台：见 sleep_darwin.go 中的 CGO 实现
// Linux平台：见 sleep_linux.go 中的 CGO 实现
//
// 优势：
//   - 无需 CGO，跨平台兼容
//   - 性能优于 time.Now()（避免 g0 栈切换）
//   - 与 Go 运行时单调时钟一致
//
// 返回：
//   - 单调时钟纳秒时间戳（相对于程序启动时间）
func GetMonotonicTime() int64 {
	return nanotime()
}

// SmartSleep 智能睡眠（Windows平台纯Go实现）
// macOS和Linux平台使用各自的高精度CGO实现（见 sleep_darwin.go 和 sleep_linux.go）
// 参考 tcpreplay 的精确模式选择逻辑
//
// 策略：
//   - < 10 μs: 忙等待 + Gosched，避免系统调用开销
//   - 10 μs ~ 1 ms: time.Sleep(90%) + 忙等待补偿(10%)
//   - > 1 ms: 直接使用 time.Sleep（精度已经足够）
//
// 参数：
//   - duration: 睡眠时长
//
// 返回：
//   - nowNs: 睡眠结束后的当前时间（单调时钟纳秒时间戳）
//   - success: 是否成功
func SmartSleep(duration time.Duration) (nowNs int64, success bool) {
	if duration <= 0 {
		return GetMonotonicTime(), true
	}

	// 纯 Go 版本的智能睡眠（不依赖 CGO）
	return smartSleepGo(duration)
}

// smartSleepGo 纯 Go 版本的智能睡眠实现
// 适用于所有平台，不依赖 CGO
//
// 策略：
//   - < 10 μs: 忙等待 + Gosched，避免系统调用开销
//   - 10 μs ~ 1 ms: time.Sleep(90%) + 忙等待补偿(10%)
//   - > 1 ms: 直接使用 time.Sleep（精度已经足够）
//
// 参数：
//   - duration: 睡眠时长
//
// 返回：
//   - nowNs: 睡眠结束后的当前时间（单调时钟纳秒时间戳）
//   - success: 是否成功
func smartSleepGo(duration time.Duration) (nowNs int64, success bool) {
	if duration <= 0 {
		return GetMonotonicTime(), true
	}

	// 自动选择模式
	if duration < 10*time.Microsecond {
		// 极短时间：忙等待，避免系统调用开销
		// time.Sleep 在 Windows 上精度约 1ms，Linux/macOS 约 1-10μs
		startNs := GetMonotonicTime()
		endNs := startNs + int64(duration)
		for {
			now := GetMonotonicTime()
			if now >= endNs {
				return now, true
			}
			// 让出 CPU 时间片，避免 100% CPU 占用
			runtime.Gosched()
		}
	} else if duration < time.Millisecond {
		// 中等时间：time.Sleep + 忙等待补偿
		// 先睡眠大部分时间，最后用忙等待精确补偿
		startNs := GetMonotonicTime()
		endNs := startNs + int64(duration)

		// 先睡眠 80% 的时间
		sleepTime := time.Duration(int64(duration) * 8 / 10)
		time.Sleep(sleepTime)

		// 剩余时间用忙等待精确补偿
		for {
			now := GetMonotonicTime()
			if now >= endNs {
				return now, true
			}
			// 关键修复：忙等待时也要让出CPU，避免调度延迟
			runtime.Gosched()
		}
	} else {
		// 长时间：直接使用 time.Sleep（精度已经足够）
		time.Sleep(duration)
		return GetMonotonicTime(), true
	}
}
