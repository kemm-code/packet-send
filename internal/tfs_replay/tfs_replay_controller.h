#ifndef _TFS_REPLAY_CONTROLLER_H
#define _TFS_REPLAY_CONTROLLER_H

#define TIMESPEC_TO_MILLISEC(x)	(((x)->tv_sec * 1000) + ((x)->tv_nsec / 1000000))
#define TIMESPEC_TO_MICROSEC(x)	(((x)->tv_sec * 1000000) + (x)->tv_nsec / 1000)
#define TIMESPEC_TO_NANOSEC(x)	((u_int64_t)((x)->tv_sec * 1000000000) + ((u_int64_t)(x)->tv_nsec))
#define TIMEVAL_TO_NANOSEC(x)	((u_int64_t)((x)->tv_sec * 1000000000) + ((u_int64_t)(x)->tv_usec * 1000))

#define TIMESPEC_SET(a, b)																							   \
	do {																											   \
		(a)->tv_sec = (b)->tv_sec;																					   \
		(a)->tv_nsec = (b)->tv_nsec;																				   \
	} while (0)

#define NANOSEC_TO_TIMEVAL(x, tv)																					   \
	do {																											   \
		(tv)->tv_sec = (x) / 1000000000;																			   \
		(tv)->tv_usec = ((x) % 1000000000) / 1000;																	   \
	} while (0)

#define NANOSEC_TO_TIMESPEC(x, ts)																					   \
	do {																											   \
		(ts)->tv_sec = (x) / 1000000000;																			   \
		(ts)->tv_nsec = (x) % 1000000000;																			   \
	} while (0)

#ifndef timessub
#define timessub(tsp, usp, vsp)									\
	do {														\
		(vsp)->tv_sec = (tsp)->tv_sec - (usp)->tv_sec;			\
		(vsp)->tv_nsec = (tsp)->tv_nsec - (usp)->tv_nsec;		\
		if ((vsp)->tv_nsec < 0) {								\
			(vsp)->tv_sec--;									\
			(vsp)->tv_nsec += 1000000000;						\
		}														\
	} while (0)
#endif

/* is timespec non-zero? */
#ifndef timesisset
#define timesisset(tvs) ((tvs)->tv_sec || (tvs)->tv_nsec)
#endif

#ifndef timescmp
#define timescmp(tsp, usp, cmp)																					\
	(((tsp)->tv_sec == (usp)->tv_sec) ? ((tsp)->tv_nsec cmp(usp)->tv_nsec) : ((tsp)->tv_sec cmp(usp)->tv_sec))
#endif

/* add tvp and uvp and store in vvp */
#ifndef timeradd_timespec
#define timeradd_timespec(tvp, uvp, vvp)						\
	do {														\
		(vvp)->tv_sec = (tvp)->tv_sec + (uvp)->tv_sec;			\
		(vvp)->tv_nsec = (tvp)->tv_nsec + (uvp)->tv_nsec;		\
		if ((vvp)->tv_nsec >= 1000000000) {						\
			(vvp)->tv_sec++;									\
			(vvp)->tv_nsec -= 1000000000;						\
		}														\
	} while (0)
#endif

/* zero out a timer */
#ifndef timerclear
#define timerclear(tvp) (tvp)->tv_sec = (tvp)->tv_usec = 0
#endif

	/* zero out a timespec */
#ifndef timesclear
#define timesclear(tvs) (tvs)->tv_sec = (tvs)->tv_nsec = 0
#endif

	/* is timer non-zero? */
#ifndef timerisset
#define timerisset(tvp) ((tvp)->tv_sec || (tvp)->tv_usec)
#endif

/* speed mode selector */
typedef enum {
	speed_topspeed = 0,
	speed_multiplier = 1,
	speed_mbpsrate,
	speed_packetrate
} tcpreplay_speed_mode;

/* speed mode configuration */
typedef struct {
	tcpreplay_speed_mode mode;
	unsigned long long speed;
	float multiplier;
	int pps_multi;
} tcpreplay_speed_t;

/* accurate mode selector */
typedef enum {
	accurate_gtod,
	accurate_select,
	accurate_nanosleep,
} tcpreplay_accurate;

#define COUNTER					unsigned long long
#define COUNTER_SPEC			"%llu"
#define COUNTER_OVERFLOW_RISK	(((u_int64_t)~0) >> 23)
#define TIMESPEC_FORMAT			"%lu.%09lu"

typedef struct {
	COUNTER		bytes_sent;
	COUNTER		pkts_sent;

	struct timespec start_time;
	struct timespec end_time;
	struct timespec time_delta;
	struct timespec pkt_ts_delta;
	struct timespec last_print;
} tcpreplay_stats_t;

typedef struct tcpreplay_s {
	tcpreplay_speed_t speed;

	/* sleep helpers */
	struct timespec nap;
	COUNTER skip_length;
	uint32_t skip_packets;
	bool first_time;
	bool abort;
	int print_stats_interval;

	struct timespec last_pkt_ts;
	struct timespec print_delta;
	struct timespec now;

	/* accurate mode to use */
	tcpreplay_accurate accurate;

	/* counter stats */
	tcpreplay_stats_t stats;
} tcpreplay_t;

typedef void (*tcpreplay_send_packets_callback)(void *param, void *pcap_h, const u_char *bytes);

extern void* tcpreplay_pcap_open(const char *path, char *ebuf);
extern void tcpreplay_send_packets(void *pcap_fd, tcpreplay_t *ctx, void *param, tcpreplay_send_packets_callback callback);
extern void tcpreplay_show_stats(const tcpreplay_t *ctx, bool is_print);
extern tcpreplay_t * tcpreplay_init();
extern void tcpreplay_reset(tcpreplay_t *ctx);
extern void tcpreplay_close(tcpreplay_t *ctx);
extern void tcpreplay_set_accurate(tcpreplay_t *ctx, tcpreplay_accurate accurate);

extern void calc_sleep_time(tcpreplay_t *ctx,
	struct timespec *pkt_ts_delta,
	struct timespec *time_delta,
	COUNTER len,
	struct timespec *sent_timestamp,
	COUNTER start_ns,
	COUNTER *skip_length,
	struct timespec *callback_overhead);
extern void tcpr_sleep(tcpreplay_t *ctx, struct timespec *nap_this_time, struct timespec *now);

#endif /* _TFS_REPLAY_CONTROLLER_H */

