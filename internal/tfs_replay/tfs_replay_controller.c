#include <stdio.h>
#include <sys/prctl.h>
#include <sys/time.h>
#include <sys/resource.h>
#include <pcap/pcap.h>
#include <math.h>

#include "flow_common.h"

#include "linux/skbuff.h"
#include "linux/netdevice.h"

#include "dp_tfs_config.h"
#include "tfs_links.h"
#include "tts_public.h"

#define HAVE_PCAP_OPEN_OFFLINE_WITH_TSTAMP_PRECISION

#ifdef HAVE_PCAP_OPEN_OFFLINE_WITH_TSTAMP_PRECISION
#define PCAP_TSTAMP_US_TO_NS_MULTIPLIER	(1)
#define PCAP_TSTAMP_US_TO_US_DIVISOR	(1000)
#else
#define PCAP_TSTAMP_US_TO_NS_MULTIPLIER	(1000)
#define PCAP_TSTAMP_US_TO_US_DIVISOR	(1)
#endif

#define PCAP_TIMEVAL_TO_TIMESPEC_SET(a, b)								\
	do {																\
		(b)->tv_sec = (a)->tv_sec;										\
		(b)->tv_nsec = (a)->tv_usec * PCAP_TSTAMP_US_TO_NS_MULTIPLIER;	\
	} while(0)

#define PCAP_TIMEVAL_TO_TIMEVAL_SET(a, b)								\
	do {																\
		(b)->tv_sec = (a)->tv_sec;										\
		(b)->tv_usec = (a)->tv_usec / PCAP_TSTAMP_US_TO_US_DIVISOR;		\
	} while(0)

#define MILLISEC_TO_TIMEVAL(x, tv)																					   \
	do {																											   \
		(tv)->tv_sec = (x) / 1000;																					   \
		(tv)->tv_usec = (x * 1000) - ((tv)->tv_sec * 1000000);														   \
	} while (0)

#define MICROSEC_TO_TIMEVAL(x, tv)																					   \
	do {																											   \
		(tv)->tv_sec = (x) / 1000000;																				   \
		(tv)->tv_usec = (x) - ((tv)->tv_sec * 1000000);																   \
	} while (0)

#define TIMEVAL_SET(a, b)																							   \
	do {																											   \
		(a)->tv_sec = (b)->tv_sec;																					   \
		(a)->tv_usec = (b)->tv_usec;																				   \
	} while (0)

#ifndef TIMEVAL_TO_TIMESPEC
#define TIMEVAL_TO_TIMESPEC(tv, ts)                                                                                    \
	{																												   \
		(ts)->tv_sec = (tv)->tv_sec;																				   \
		(ts)->tv_nsec = (tv)->tv_usec * 1000;																		   \
	}
#endif

#ifndef TIMESPEC_TO_TIMEVAL
#define TIMESPEC_TO_TIMEVAL(tv, ts)                                                                                    \
	{																												   \
		(tv)->tv_sec = (ts)->tv_sec;																				   \
		(tv)->tv_usec = (ts)->tv_nsec / 1000;																		   \
	}
#endif

static void
timesdiv_float(struct timespec *tvs, float div)
{
	double interval;

	// 根据需求选择合适的误差范围
#define EPSILON 1e-6f  // 对于 float 类型
#define EPSILON_D 1e-9  // 对于 double 类型

	// 使用绝对误差比较
	if (div == 0.0 || div == 1.0) {
		// 处理 div ≈ 0 或 div ≈ 1 的情况
		return;
	}

	interval = ((double)tvs->tv_sec * 1000000000.0 + (double)tvs->tv_nsec) / (double)div;
	tvs->tv_sec = (time_t)interval / (time_t)1000000000;
	tvs->tv_nsec = (time_t)interval - (tvs->tv_sec * 1000000000);
}

#define dbgx(x, ...) do {																						\
		sapl_log(SAPL_LOG_LEVEL_DEBUG1 + x - 1, __FILE__, __FUNCTION__, __LINE__, MOD_TTS_PCAPREPLAY, __VA_ARGS__);	\
	} while(0)

#define warnx(...) do {											\
		SAPL_LOG_WARNING_MID(MOD_TTS_PCAPREPLAY, -1, __VA_ARGS__);	\
	} while(0)

#define errx(err_code, ...) do {									\
		SAPL_LOG_ERROR_MID(MOD_TTS_PCAPREPLAY, err_code, __VA_ARGS__);	\
	} while(0)


static inline void
nanosleep_sleep(tcpreplay_t *ctx, const struct timespec *nap, struct timespec *now)
{
	nanosleep(nap, NULL);
	*now = dp_get_timestamp_ns();
}

/*
 * sleep for some time using the select() call timeout method.	 This is
 * highly portable for sub-second sleeping, but only for about 1msec
 * resolution which is pretty much useless for our needs.  Keeping it here
 * for future reference
 */
static inline void
select_sleep(tcpreplay_t *ctx, struct timespec *nap, struct timespec *now_ns)
{
	struct timeval timeout;
	timeout.tv_sec = 0;
	timeout.tv_usec = 0;

	TIMESPEC_TO_TIMEVAL(&timeout, nap);

	if (select(0, NULL, NULL, NULL, &timeout) < 0)
		warnx("select_sleep() returned early due to error: %s", strerror(errno));

	*now_ns = dp_get_timestamp_ns();
}

/*
 * Straight forward... keep calling gettimeofday() until the appropriate amount
 * of time has passed.  Pretty damn accurate.
 *
 * Note: make sure "now" has recently been updated.
 */
static inline void
gettimeofday_sleep(tcpreplay_t *ctx, struct timespec *nap, struct timespec *now)
{
	struct timespec sleep_until;
	timeradd_timespec(now, nap, &sleep_until);
	while (!ctx->abort) {
		if (timescmp(now, &sleep_until, >=))
			break;
		*now = dp_get_timestamp_ns();
	}
}

void *
tcpreplay_pcap_open(const char *path, char *ebuf)
{
#ifdef HAVE_PCAP_OPEN_OFFLINE_WITH_TSTAMP_PRECISION
	return pcap_open_offline_with_tstamp_precision(path, PCAP_TSTAMP_PRECISION_NANO, ebuf);
#else
	return pcap_open_offline(path, ebuf);
#endif
}

/**
 * Given the timestamp on the current packet and the last packet sent,
 * calculate the appropriate amount of time to sleep. Sleep time
 * will be in ctx->nap.
 */
void
calc_sleep_time(tcpreplay_t *ctx,
				struct timespec *pkt_ts_delta,
				struct timespec *time_delta,
				COUNTER len,
				struct timespec *sent_timestamp,
				COUNTER start_ns,
				COUNTER *skip_length,
				struct timespec *callback_overhead)
{
	struct timespec nap_for;
	COUNTER now_ns;
	COUNTER next_tx_ns;
	COUNTER tx_ns;

	timesclear(&ctx->nap);

	/*
	 * pps_multi accelerator.	 This uses the existing send accelerator
	 * and hence requires the funky math to get the expected timings.
	 */
	if (ctx->speed.mode == speed_packetrate && ctx->speed.pps_multi)
		ctx->skip_packets = ctx->speed.pps_multi - 1;

	/* no last packet sent, just leave */
	if (ctx->first_time) {
		ctx->first_time = false;
		return;
	}

	switch (ctx->speed.mode) {
	case speed_multiplier:
		/*
		 * Replay packets a factor of the time they were originally sent.
		 * Make sure the packet is not late.
		 */
		dbgx(1, "[MULTIPLIER] calc_sleep: pkt_ts_delta=%lu.%09lu, time_delta=%lu.%09lu",
			 pkt_ts_delta->tv_sec, pkt_ts_delta->tv_nsec,
			 time_delta->tv_sec, time_delta->tv_nsec);
		if (timescmp(pkt_ts_delta, time_delta, >)) {
			/* pkt_time_delta has increased, so handle normally */
			timessub(pkt_ts_delta, time_delta, &nap_for);
			TIMESPEC_SET(&ctx->nap, &nap_for);
			dbgx(3, "original packet delta time: " TIMESPEC_FORMAT, ctx->nap.tv_sec, ctx->nap.tv_nsec);
			
			dbgx(1, "[MULTIPLIER] Before div: nap=%lu.%09lu, multiplier=%.3f",
				 ctx->nap.tv_sec, ctx->nap.tv_nsec, ctx->speed.multiplier);
			timesdiv_float(&ctx->nap, ctx->speed.multiplier);
			dbgx(3, "original packet delta/div: " TIMESPEC_FORMAT, ctx->nap.tv_sec, ctx->nap.tv_nsec);
			
			/* Subtract accumulated callback overhead AFTER multiplier division */
			if (timesisset(callback_overhead)) {
				if (timescmp(&ctx->nap, callback_overhead, >)) {
					timessub(&ctx->nap, callback_overhead, &ctx->nap);
					dbgx(1, "[MULTIPLIER] Subtract callback overhead: %lu.%09lu",
						 callback_overhead->tv_sec, callback_overhead->tv_nsec);
					/* Clear overhead after full compensation */
					timesclear(callback_overhead);
				} else {
					/* Callback overhead exceeds nap time, skip sleep */
					/* Keep the uncompensated overhead for next packet */
					struct timespec remaining;
					timessub(callback_overhead, &ctx->nap, &remaining);
					TIMESPEC_SET(callback_overhead, &remaining);
					timesclear(&ctx->nap);
					dbgx(1, "[MULTIPLIER] Callback overhead exceeds nap, no sleep, remaining: %lu.%09lu",
						 callback_overhead->tv_sec, callback_overhead->tv_nsec);
				}
			}
			
			dbgx(1, "[MULTIPLIER] After compensation: nap=%lu.%09lu", ctx->nap.tv_sec, ctx->nap.tv_nsec);
		} else {
			dbgx(1, "[MULTIPLIER] Condition not met, no sleep calculated");
		}
		break;

	case speed_mbpsrate:
		/*
		 * Ignore the time supplied by the capture file and send data at
		 * a constant 'rate' (bytes per second).
		 */
		now_ns = TIMESPEC_TO_NANOSEC(sent_timestamp);
		if (now_ns) {
			COUNTER bps = ctx->speed.speed;
			COUNTER bits_sent = ((ctx->stats.bytes_sent + len) * 8);
			tx_ns = now_ns - start_ns;

			/*
			 * bits * 1000000000 divided by bps = nanosecond
			 *
			 * ensure there is no overflow in cases where bits_sent is very high
			 * Check if bits_sent * 1000000000 would overflow (max u64 / 10^9 ≈ 1.84×10^10)
			 */
			if (bits_sent > (COUNTER)((u_int64_t)~0 / 1000000000ULL))
				next_tx_ns = (bits_sent / bps) * 1000000000 + ((bits_sent % bps) * 1000000000) / bps;
			else
				next_tx_ns = (bits_sent * 1000000000) / bps;

			dbgx(3, "bits_sent=" COUNTER_SPEC ", tx_ns=" COUNTER_SPEC ", next_tx_ns=" COUNTER_SPEC,
				bits_sent, tx_ns, next_tx_ns);
			if (next_tx_ns > tx_ns)
				NANOSEC_TO_TIMESPEC(next_tx_ns - tx_ns, &ctx->nap);
			else if (tx_ns > next_tx_ns) {
				tx_ns = now_ns - start_ns;
				*skip_length = ((tx_ns - next_tx_ns) * bps) / 8000000000;
			}
		}

		dbgx(3, "packet size=" COUNTER_SPEC "\t\tnap=" TIMESPEC_FORMAT, len, ctx->nap.tv_sec, ctx->nap.tv_nsec);
		break;

	case speed_packetrate:
		/*
		 * Ignore the time supplied by the capture file and send data at
		 * a constant rate (packets per second).
		 */
		now_ns = TIMESPEC_TO_NANOSEC(sent_timestamp);
		if (now_ns) {
			COUNTER pph = ctx->speed.speed;
			COUNTER pkts_sent = ctx->stats.pkts_sent;
			tx_ns = now_ns - start_ns;

			/*
			 * packets * 1000000 divided by pps = microseconds
			 * packets per sec (pps) = packets per hour / (60 * 60)
			 *
			 * Adjust for long running tests with high PPS to prevent overflow.
			 * When active, adjusted calculation may add a bit of jitter.
			 */
			if ((pkts_sent < COUNTER_OVERFLOW_RISK))
				next_tx_ns = (pkts_sent * 1000000000) * (60.0 * 60.0) / pph;
			else
				next_tx_ns = ((pkts_sent * 1000000) / pph * 1000) * (60.0 * 60.0);

			if (next_tx_ns > tx_ns)
				NANOSEC_TO_TIMESPEC(next_tx_ns - tx_ns, &ctx->nap);
		}

		dbgx(3,
			 "packet count=" COUNTER_SPEC " nap=" TIMESPEC_FORMAT,
			 ctx->stats.pkts_sent,
			 ctx->nap.tv_sec,
			 ctx->nap.tv_nsec);
		break;

	case speed_topspeed:
		break;

	default:
		errx(-1, "Unknown/supported speed mode: %d", ctx->speed.mode);
	}
}

void
tcpr_sleep(tcpreplay_t *ctx, struct timespec *nap_this_time, struct timespec *now)
{
	/* don't sleep if nap = {0, 0} */
	if (!timesisset(nap_this_time))
		return;

	dbgx(2, "Sleeping: " TIMESPEC_FORMAT, nap_this_time->tv_sec, nap_this_time->tv_nsec);

	/*
	 * Depending on the accurate method & packet rate computation method
	 * We have multiple methods of sleeping, pick the right one...
	 */
	switch (ctx->accurate) {
	case accurate_select:
		select_sleep(ctx, nap_this_time, now);
		break;

	case accurate_gtod:
		gettimeofday_sleep(ctx, nap_this_time, now);
		break;

	case accurate_nanosleep:
		nanosleep_sleep(ctx, nap_this_time, now);
		break;

	default:
		errx(-1, "Unknown timer mode %d", ctx->accurate);
	}
}

void tcpreplay_send_packets(void *pcap_fd, tcpreplay_t *ctx, void *param, tcpreplay_send_packets_callback callback)
{
	u_char *pktdata = NULL;
	struct pcap_pkthdr pkthdr;
	COUNTER pktlen;
	tcpreplay_stats_t *stats = &ctx->stats;
	bool top_speed = (ctx->speed.mode == speed_topspeed ||
	(ctx->speed.mode == speed_mbpsrate && ctx->speed.speed == 0));
	bool use_pkthdr_len = false;
	COUNTER skip_length = 0;
	bool now_is_now = false;  // Track if 'now' has been updated in this iteration
	struct timespec last_pkt_ts;  // Local variable to match tcpreplay
	struct timespec callback_start_ts = {0, 0};  // Track callback execution time for multiplier mode
	struct timespec callback_overhead = {0, 0};  // Accumulated callback overhead

	ctx->now = dp_get_timestamp_ns();
	if (!timesisset(&stats->start_time))
		TIMESPEC_SET(&stats->start_time, &ctx->now);
	dbgx(4, "This end time: " TIMESPEC_FORMAT, stats->end_time.tv_sec, stats->end_time.tv_nsec);

	ctx->skip_packets = 0;
	timesclear(&last_pkt_ts);  // Initialize local variable

	while (!ctx->abort) {
		struct timespec pkthdr_ts;
		struct pcap_pkthdr *pkthdr_ptr;
		const u_char *pktdata_ptr;
		int ret;
		
		/* Use pcap_next_ex for better performance (avoids internal buffer copy) */
		ret = pcap_next_ex((pcap_t *)pcap_fd, &pkthdr_ptr, &pktdata_ptr);
		if (ret != 1) {
			/* ret = 0: timeout, ret = -1: error, ret = -2: no more packets */
			break;
		}
		
		/* Copy header to local structure */
		memcpy(&pkthdr, pkthdr_ptr, sizeof(struct pcap_pkthdr));
		pktdata = (u_char *)pktdata_ptr;
		PCAP_TIMEVAL_TO_TIMESPEC_SET(&pkthdr.ts, &pkthdr_ts);
		pktlen = use_pkthdr_len ? (COUNTER)pkthdr.len : (COUNTER)pkthdr.caplen;
		now_is_now = false;

		/*
		 * this accelerator improves performance by avoiding expensive
		 * time stamps during periods where we have fallen behind in our
		 * sending
		 */
		dbgx(3, "packetSize: " COUNTER_SPEC ", skip_length: " COUNTER_SPEC ", skip_packets: %d", 
			pktlen, skip_length, ctx->skip_packets);
		if (skip_length && pktlen < skip_length) {
			skip_length -= pktlen;
		} else if (ctx->skip_packets) {
			--ctx->skip_packets;
		} else {
			/*
			 * time stamping is expensive, but now is the
			 * time to do it.
			 */
			dbgx(4, "This packet time: " TIMESPEC_FORMAT, pkthdr_ts.tv_sec, pkthdr_ts.tv_nsec);
			skip_length = 0;
			ctx->skip_packets = 0;

			if (ctx->speed.mode == speed_multiplier) {
				if (!timesisset(&last_pkt_ts))
					TIMESPEC_SET(&last_pkt_ts, &pkthdr_ts);
				else if (timescmp(&pkthdr_ts, &last_pkt_ts, >)) {
					struct timespec delta;

					timessub(&pkthdr_ts, &last_pkt_ts, &delta);
					timeradd_timespec(&stats->pkt_ts_delta, &delta, &stats->pkt_ts_delta);
					TIMESPEC_SET(&last_pkt_ts, &pkthdr_ts);
					
					dbgx(1, "[MULTIPLIER] pkt_ts_delta=%lu.%09lu, last_pkt_ts=%lu.%09lu, delta=%lu.%09lu",
						 stats->pkt_ts_delta.tv_sec, stats->pkt_ts_delta.tv_nsec,
						 last_pkt_ts.tv_sec, last_pkt_ts.tv_nsec,
						 delta.tv_sec, delta.tv_nsec);
				}

				/* Initialize time_delta if not set (critical for multiplier mode) */
				if (!timesisset(&stats->time_delta)) {
					TIMESPEC_SET(&stats->time_delta, &stats->pkt_ts_delta);
					dbgx(1, "[MULTIPLIER] Initialized time_delta=%lu.%09lu",
						 stats->time_delta.tv_sec, stats->time_delta.tv_nsec);
				}
			}

			if (!top_speed) {
				now_is_now = true;
				ctx->now = dp_get_timestamp_ns();
			}

			/*
			 * Only if the current packet is not late.
			 *
			 * This also sets skip_length and skip_packets which will avoid
			 * timestamping for a given number of packets.
			 */
			dbgx(3, "end_time: %llu start_time: %llu",
				(unsigned long long)TIMESPEC_TO_NANOSEC(&stats->end_time),
				(unsigned long long)TIMESPEC_TO_NANOSEC(&stats->start_time));
			calc_sleep_time(ctx,
							&stats->pkt_ts_delta,
							&stats->time_delta,
							pktlen,
							&stats->end_time,
							TIMESPEC_TO_NANOSEC(&stats->start_time),
							&skip_length,
							&callback_overhead);

			/*
			 * Track the time of the "last packet sent".
			 *
			 * A number of 3rd party tools generate bad timestamps which go backwards
			 * in time.	 Hence, don't update the "last" unless pkthdr.ts > last
			 */
			if (timescmp(&stats->time_delta, &stats->pkt_ts_delta, <))
				TIMESPEC_SET(&stats->time_delta, &stats->pkt_ts_delta);

			/*
			 * we know how long to sleep between sends, now do it.
			 */
			if (!top_speed)
				tcpr_sleep(ctx, &ctx->nap, &ctx->now);
		}
		
		/* Update timestamp for top_speed mode or skip branches */
		if (top_speed || skip_length || ctx->skip_packets) {
			ctx->now = dp_get_timestamp_ns();
		}
		
		/* Track callback execution time for multiplier mode compensation */
		/* Record time AFTER sleep, right before callback execution */
		if (ctx->speed.mode == speed_multiplier && callback) {
			callback_start_ts = dp_get_timestamp_ns();
		}
		
		// 调用回调接口 - tcpreplay在sleep后发送包
		if (callback)
			callback(param, (void *)&pkthdr, pktdata);
		
		/* Calculate and accumulate callback overhead for multiplier mode */
		if (ctx->speed.mode == speed_multiplier && callback) {
			struct timespec callback_end_ts = dp_get_timestamp_ns();
			struct timespec callback_time;
			timessub(&callback_end_ts, &callback_start_ts, &callback_time);
			timeradd_timespec(&callback_overhead, &callback_time, &callback_overhead);
			
			unsigned long long overhead_ns = TIMESPEC_TO_NANOSEC(&callback_time);
			unsigned long long accumulated_ns = TIMESPEC_TO_NANOSEC(&callback_overhead);
			unsigned long long nap_ns = TIMESPEC_TO_NANOSEC(&ctx->nap);
			dbgx(1, "[MULTIPLIER] callback overhead: %llu ns, accumulated: %llu ns, current nap: %llu ns",
				 overhead_ns, accumulated_ns, nap_ns);
		}
		
		/*
		 * Mark the time when we sent the last packet
		 * tcpreplay uses 'now' which is the time before sleep
		 */
		stats->pkts_sent++;
		stats->bytes_sent += pktlen;
		TIMESPEC_SET(&stats->end_time, &ctx->now);
		dbgx(3, "end_time: %llu seconds", 
			(unsigned long long)TIMESPEC_TO_NANOSEC(&stats->end_time));

		/* print stats during the run? */
		if (ctx->print_stats_interval > 0) {
			if (!timesisset(&stats->last_print))
				TIMESPEC_SET(&stats->last_print, &ctx->now);
			else {
				timessub(&ctx->now, &stats->last_print, &ctx->print_delta);
				if (ctx->print_delta.tv_sec >= ctx->print_stats_interval) {
					tcpreplay_show_stats(ctx, true);
					TIMESPEC_SET(&stats->last_print, &ctx->now);
				}
			}
		}
	} /* while */

	/* tcpreplay: Update 'now' if it wasn't updated in the last iteration */
	if (!now_is_now)
		ctx->now = dp_get_timestamp_ns();
	TIMESPEC_SET(&stats->end_time, &ctx->now);
}

/**
 * Print various packet statistics
 */
void
tcpreplay_show_stats(const tcpreplay_t *ctx, bool is_print)
{
	const tcpreplay_stats_t *stats = &ctx->stats;
	struct timespec diff;
	COUNTER diff_us;
	COUNTER bytes_sec = 0;
	u_int32_t bytes_sec_10ths = 0;
	COUNTER mb_sec = 0;
	u_int32_t mb_sec_100ths = 0;
	u_int32_t mb_sec_1000ths = 0;
	COUNTER pkts_sec = 0;
	u_int32_t pkts_sec_100ths = 0;

	timessub(&stats->end_time, &stats->start_time, &diff);
	diff_us = TIMESPEC_TO_MICROSEC(&diff);

	if (diff_us && stats->pkts_sent && stats->bytes_sent) {
		COUNTER bytes_sec_X10;
		COUNTER pkts_sec_X100;
		COUNTER mb_sec_X1000;
		COUNTER mb_sec_X100;

		if (stats->bytes_sent > 1000 * 1000 * 1000 && diff_us > 1000 * 1000) {
			bytes_sec_X10 = (stats->bytes_sent * 10 * 1000) / (diff_us / 1000);
			pkts_sec_X100 = (stats->pkts_sent * 100 * 1000) / (diff_us / 1000);
		} else {
			bytes_sec_X10 = (stats->bytes_sent * 10 * 1000 * 1000) / diff_us;
			pkts_sec_X100 = (stats->pkts_sent * 100 * 1000 * 1000) / diff_us;
		}

		bytes_sec = bytes_sec_X10 / 10;
		bytes_sec_10ths = bytes_sec_X10 % 10;

		mb_sec_X1000 = (bytes_sec * 8) / 1000;
		mb_sec_X100 = mb_sec_X1000 / 10;
		mb_sec = mb_sec_X1000 / 1000;
		mb_sec_100ths = mb_sec_X100 % 100;
		mb_sec_1000ths = mb_sec_X1000 % 1000;

		pkts_sec = pkts_sec_X100 / 100;
		pkts_sec_100ths = pkts_sec_X100 % 100;
	}

	if (!is_print)
		return;

	if (diff_us >= 1000 * 1000) {
		printf_console("Actual: " COUNTER_SPEC " packets (" COUNTER_SPEC " bytes) sent in %zd.%02zd seconds\n",
					   stats->pkts_sent,
					   stats->bytes_sent,
					   (ssize_t)diff.tv_sec,
					   (ssize_t)(diff.tv_nsec / (10 * 1000000)));
	} else {
		printf_console("Actual: " COUNTER_SPEC " packets (" COUNTER_SPEC " bytes) sent in %zd.%06zd seconds\n",
					   stats->pkts_sent,
					   stats->bytes_sent,
					   (ssize_t)diff.tv_sec,
					   (ssize_t)diff.tv_nsec / 1000);
	}

	if (mb_sec >= 1)
		printf_console("Rated: %llu.%1u Bps, %llu.%02u Mbps, %llu.%02u pps\n",
					   bytes_sec,
					   bytes_sec_10ths,
					   mb_sec,
					   mb_sec_100ths,
					   pkts_sec,
					   pkts_sec_100ths);
	else
		printf_console("Rated: %llu.%1u Bps, %llu.%03u Mbps, %llu.%02u pps\n",
					   bytes_sec,
					   bytes_sec_10ths,
					   mb_sec,
					   mb_sec_1000ths,
					   pkts_sec,
					   pkts_sec_100ths);
}

/**
 * \brief Initialize a new tcpreplay context
 *
 * Allocates memory and stuff like that.  Always returns a buffer or completely
 * fails by calling exit() on malloc failure.
 */
tcpreplay_t *
tcpreplay_init()
{
	tcpreplay_t *ctx;
	ctx = kzalloc(sizeof(tcpreplay_t), MOD_TTS_PCAPREPLAY);
	ctx->speed.mode = speed_topspeed;
	ctx->accurate = accurate_gtod;  // Match tcpreplay default for better precision
	ctx->abort = false;
	ctx->first_time = true;
	ctx->print_stats_interval = 2;	// 2秒更新一次
	return ctx;
}

/**
 * Reset related to a tcpreplay context
 */
void
tcpreplay_reset(tcpreplay_t *ctx)
{
	if (!ctx)
		return;
	ctx->abort = false;
	ctx->first_time = true;
	timesclear(&ctx->last_pkt_ts);
	timesclear(&ctx->print_delta);
	timesclear(&ctx->now);
	ctx->skip_length = 0;
	ctx->skip_packets = 0;
	memset(&ctx->stats, 0, sizeof(ctx->stats));
}

/**
 * Closes & free's all memory related to a tcpreplay context
 */
void
tcpreplay_close(tcpreplay_t *ctx)
{
	if (ctx)
		kfree(ctx);
}

/**
 * Set the accurate mode for sleep timing
 * @param ctx tcpreplay context
 * @param accurate accurate mode (accurate_gtod, accurate_select, accurate_nanosleep)
 */
void
tcpreplay_set_accurate(tcpreplay_t *ctx, tcpreplay_accurate accurate)
{
	if (!ctx)
		return;
	ctx->accurate = accurate;
}

