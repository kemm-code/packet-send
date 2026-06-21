//go:build darwin
// +build darwin

package common

/*
#include <mach/mach_time.h>
#include <time.h>
#include <stdint.h>
#include <string.h>

// 全局变量存储时间基信息
static mach_timebase_info_data_t timebase_info;
static int timebase_initialized = 0;

// 初始化时间基信息
static void init_mach_timebase(void) {
    if (!timebase_initialized) {
        mach_timebase_info(&timebase_info);
        timebase_initialized = 1;
    }
}

// 获取 mach 绝对时间（纳秒）
static inline uint64_t get_mach_time_ns(void) {
    init_mach_timebase();
    uint64_t abstime = mach_absolute_time();
    // 转换为纳秒：(abstime * numer) / denom
    return (abstime * timebase_info.numer) / timebase_info.denom;
}

// 使用 mach_wait_until 实现高精度绝对时间睡眠
// target_time_ns: 目标时间（纳秒）
static inline void mach_wait_until_ns(uint64_t target_time_ns) {
    init_mach_timebase();
    // 将纳秒转换为 mach 绝对时间单位
    uint64_t target_abstime = (target_time_ns * timebase_info.denom) / timebase_info.numer;
    mach_wait_until(target_abstime);
}

// 模式 1: nanosleep 睡眠（相对时间，让出 CPU）
static inline void nanosleep_sleep(const struct timespec *nap, int64_t *now_ns) {
    nanosleep(nap, NULL);
    *now_ns = (int64_t)get_mach_time_ns();
}

// 模式 2: mach_wait_until 绝对时间睡眠（macOS 特有，最高精度）
static inline void mach_sleep_abs(uint64_t target_time_ns, int64_t *now_ns) {
    mach_wait_until_ns(target_time_ns);
    *now_ns = (int64_t)get_mach_time_ns();
}

// 模式 3: 忙等待轮询（最高精度，占用 CPU）
// 参考 tcpreplay: gettimeofday_sleep
static inline void busy_wait_sleep(const struct timespec *nap, int64_t *now_ns) {
    int64_t now = (int64_t)get_mach_time_ns();
    int64_t sleep_until = now + (int64_t)nap->tv_sec * 1000000000LL + (int64_t)nap->tv_nsec;

    while (1) {
        now = (int64_t)get_mach_time_ns();
        if (now >= sleep_until) {
            break;
        }
    }

    *now_ns = now;
}
*/
import "C"
import (
	"time"
)

// AccurateMode 睡眠模式枚举
// 参考 tcpreplay tcpreplay_accurate (tfs_replay_controller.h:93-98)
type AccurateMode int

const (
	// AccurateNanoSleep 使用 nanosleep 相对时间睡眠（推荐，平衡精度和 CPU 使用）
	// 参考 tcpreplay: accurate_nanosleep
	AccurateNanoSleep AccurateMode = iota

	// AccurateSelect 使用 select 睡眠（精度 ~1ms，不推荐）
	// 参考 tcpreplay: accurate_select（仅用于兼容性，macOS 上等同于 nanosleep）
	AccurateSelect

	// AccurateGtod 使用 mach_wait_until 绝对时间睡眠（macOS 特有，最高精度，默认）
	// 参考 tcpreplay: accurate_gtod
	AccurateGtod
)

// DefaultSleepMode 默认睡眠模式
// macOS 使用 AccurateGtod（mach_wait_until，最高精度）
var DefaultSleepMode = AccurateGtod

// GetMonotonicTime macOS专用实现
// 使用 mach_absolute_time() 提供高精度单调时钟
func GetMonotonicTime() int64 {
	return int64(C.get_mach_time_ns())
}

// SleepWithMode 使用指定模式睡眠
// 参考 tcpreplay tcpr_sleep (tfs_replay_controller.c:291-322)
//
// 参数：
//   - duration: 睡眠时长（相对时间）
//   - mode: 睡眠模式（AccurateNanoSleep, AccurateGtod, AccurateSelect）
//
// 返回：
//   - nowNs: 睡眠结束后的当前时间（单调时钟纳秒时间戳）
//   - success: 是否成功
func SleepWithMode(duration time.Duration, mode AccurateMode) (nowNs int64, success bool) {
	if duration <= 0 {
		return int64(C.get_mach_time_ns()), true
	}

	// 转换为 timespec
	secs := int64(duration / time.Second)
	nsecs := int64(duration % time.Second)

	nap := C.struct_timespec{
		tv_sec:  C.time_t(secs),
		tv_nsec: C.long(nsecs),
	}

	var newNowNs C.int64_t

	switch mode {
	case AccurateNanoSleep:
		// 模式 1: 相对时间 nanosleep（让出 CPU）
		C.nanosleep_sleep(&nap, &newNowNs)
		return int64(newNowNs), true

	case AccurateGtod:
		// 模式 2: mach_wait_until 绝对时间睡眠（macOS 特有，最高精度）
		nowNs = int64(C.get_mach_time_ns())
		targetNs := nowNs + int64(duration)
		C.mach_sleep_abs(C.uint64_t(targetNs), &newNowNs)
		return int64(newNowNs), true

	case AccurateSelect:
		// 模式 3: select 睡眠（macOS 上等同于 nanosleep）
		C.nanosleep_sleep(&nap, &newNowNs)
		return int64(newNowNs), true

	default:
		// 默认使用 mach_wait_until 模式
		nowNs = int64(C.get_mach_time_ns())
		targetNs := nowNs + int64(duration)
		C.mach_sleep_abs(C.uint64_t(targetNs), &newNowNs)
		return int64(newNowNs), true
	}
}

// SmartSleep macOS专用实现
// 使用 SleepWithMode 调用 mach_wait_until，提供最高精度
// 参考 tcpreplay accurate_gtod 模式
func SmartSleep(duration time.Duration) (nowNs int64, success bool) {
	if duration <= 0 {
		return GetMonotonicTime(), true
	}

	// macOS 使用 mach_wait_until 绝对时间睡眠（最高精度）
	return SleepWithMode(duration, AccurateGtod)
}
