//go:build linux
// +build linux

package common

/*
#include <time.h>
#include <stdint.h>
#include <errno.h>
#include <string.h>

// 获取单调时钟时间（纳秒）
static inline int64_t get_monotonic_ns() {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

// 模式 1: nanosleep 睡眠（相对时间，让出 CPU）
// 参考 tcpreplay: nanosleep_sleep (tfs_replay_controller.c:106-111)
static inline void nanosleep_sleep(const struct timespec *nap, int64_t *now_ns) {
    clock_nanosleep(CLOCK_MONOTONIC, 0, nap, NULL);
    *now_ns = get_monotonic_ns();
}

// 模式 2: 绝对时间 nanosleep（更高精度）
// 参考 tcpreplay: nanosleep_sleep with TIMER_ABSTIME
static inline void nanosleep_sleep_abs(const struct timespec *sleep_until, int64_t *now_ns) {
    clock_nanosleep(CLOCK_MONOTONIC, TIMER_ABSTIME, sleep_until, NULL);
    *now_ns = get_monotonic_ns();
}

// 模式 3: gettimeofday 忙等待睡眠（最高精度，占用 CPU）
// 参考 tcpreplay: gettimeofday_sleep (tfs_replay_controller.c:140-150)
static inline void gettimeofday_sleep(const struct timespec *nap, int64_t *now_ns) {
    int64_t now = get_monotonic_ns();
    int64_t sleep_until = now + (int64_t)nap->tv_sec * 1000000000LL + (int64_t)nap->tv_nsec;

    while (1) {
        now = get_monotonic_ns();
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
	// AccurateNanoSleep 使用 clock_nanosleep 相对时间睡眠（推荐，平衡精度和 CPU 使用）
	// 参考 tcpreplay: accurate_nanosleep
	AccurateNanoSleep AccurateMode = iota

	// AccurateSelect 使用 select 睡眠（精度 ~1ms，不推荐）
	// 参考 tcpreplay: accurate_select（仅用于兼容性，Linux 上等同于 nanosleep）
	AccurateSelect

	// AccurateGtod 使用忙等待轮询（最高精度，但占用 CPU，默认）
	// 参考 tcpreplay: accurate_gtod
	AccurateGtod
)

// DefaultSleepMode 默认睡眠模式
// Linux 使用 AccurateGtod（忙等待，最高精度）
var DefaultSleepMode = AccurateGtod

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
		return int64(C.get_monotonic_ns()), true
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
		// 模式 2: 忙等待轮询（最高精度）
		C.gettimeofday_sleep(&nap, &newNowNs)
		return int64(newNowNs), true

	case AccurateSelect:
		// 模式 3: select 睡眠（Linux 上等同于 nanosleep）
		C.nanosleep_sleep(&nap, &newNowNs)
		return int64(newNowNs), true

	default:
		// 默认使用忙等待模式
		C.gettimeofday_sleep(&nap, &newNowNs)
		return int64(newNowNs), true
	}
}

// SmartSleep Linux专用实现
// 使用 SleepWithMode 调用 clock_nanosleep，提供高精度
// 参考 tcpreplay accurate_nanosleep 模式
func SmartSleep(duration time.Duration) (nowNs int64, success bool) {
	if duration <= 0 {
		return int64(C.get_monotonic_ns()), true
	}

	// Linux 使用 clock_nanosleep 相对时间睡眠（平衡精度和CPU使用）
	return SleepWithMode(duration, AccurateGtod)
}

// GetMonotonicTime Linux专用实现
// 使用 clock_gettime(CLOCK_MONOTONIC) 提供高精度单调时钟
func GetMonotonicTime() int64 {
	return int64(C.get_monotonic_ns())
}
