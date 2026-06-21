#include <stdio.h>
#include <sys/prctl.h>
#include <sys/time.h>
#include <sys/resource.h>
#include <pcap/pcap.h>

#include "flow_common.h"

#include "linux/skbuff.h"
#include "linux/netdevice.h"

#include "dp_tfs_config.h"
#include "tfs_links.h"
#include "tfs_log.h"
#include "decode/app_filetype.h"
#include "fullpacket.h"
#include "tfs_packet_deduplicate.h"
#include "tfs_replay_controller.h"
#include "tts_public.h"

#include "wireshark_proto_ident.h"

#define LINK_REPLAY_FILES_LIST "/mnt/link_replay_files"

FLOW_SHARED uint32_t g_replay_usleep_loop;
FLOW_SHARED pthread_t tfs_replay_thread[TFS_LINK_NUM_MAX];
FLOW_SHARED int pcap_pkt_count[TFS_LINK_NUM_MAX] = {0};
FLOW_SHARED int pcap_drop_pkt_count[TFS_LINK_NUM_MAX] = {0};
FLOW_SHARED pcap_t *handle[TFS_LINK_NUM_MAX] = {NULL};//会话句柄
FLOW_SHARED uint64_t tfs_replay_pkt_time[TFS_LINK_NUM_MAX] = {0};   //当前回放报文的时间戳，精确到秒，按照链路存储
extern FLOW_SHARED void *g_pkt_store_handler;
extern FLOW_SHARED struct pcap_replay_record g_pcap_replay_record;
extern FLOW_FAST skbuff_t *tfs_listen_packet(struct sk_buff *skb);
extern FLOW_FAST int eth_type_trans(struct sk_buff *skb);
extern void skb_local_init(void);
extern int app_engine_local_fini();
extern void tfs_sum_log_create(unsigned short link_id, unsigned short vlink_id,
							   u_int64_t log_start_mseconds, u_int64_t log_end_mseconds);
extern int packet_store_uninit_link(void *in_handler, uint16_t link_id);
extern int packet_store_init_link(void *in_handler, uint16_t link_id);
extern FLOW_LOCAL int core_id;

struct st_replay_info {
	FILE *fp;
	uint32_t total_pcap_num;
	int link_id;
};

FLOW_SHARED uint32_t replay_usleep_time = 0;

void tfs_replay_pcap_process(void *param, void *pcap_h, const u_char *bytes)
{
	struct sk_buff *skb;
	struct pcap_pkthdr *h = (struct pcap_pkthdr *)pcap_h;
	struct net_device *dev = (struct net_device *)param;

	for (int sleep_loop = g_replay_usleep_loop; sleep_loop >= 0; sleep_loop--)
		asm volatile("" ::: "memory");

	skb = __alloc_skb_len(h->len, 0);
	if (unlikely(!skb)) {
		pcap_drop_pkt_count[dev->vrfid]++;
		return;
	}

	skb->core_id = core_id;
	skb->work = NULL;
	skb->original_len = h->len;
	skb->len = h->len;
	/* 防止ip重组的时候，skb->head指向的是同一位置 */
	memcpy(skb->data, bytes, skb->len);
	skb->proc_func = NULL;

	skb->tail = skb->end = skb->data + skb->len;
	skb->mem_type = 0;
	skb->lcore_id = 0;

	//理论上回放的skb长度可以不受限，但不确定是否有某处缓存大小不够
	if (unlikely(h->len > 65535)) {
		tfs_config_debug_detail("packet is too long ,len is %d\n", skb->len);
		kfree_skb(skb);
		pcap_drop_pkt_count[dev->vrfid]++;
		return;
	}

	skb->i_dev = dev;

	PHYDEV_ADD_RXPKTS(skb->i_dev, 1);
	PHYDEV_ADD_RXOCTS(skb->i_dev, skb->len);

	LDEV_ADD_RXPKTS(skb->i_dev, 1);
	LDEV_ADD_RXOCTS(skb->i_dev, skb->len);

	skb_reset_mac_header(skb);
	skb->i_dev = dev;
	if (unlikely(!skb->i_dev)) {
		tfs_config_debug_detail("packet dropped as no interface, len %d\n", skb->len);
		kfree_skb(skb);
		pcap_drop_pkt_count[dev->vrfid]++;
		return;
	}

	/*如果是本地服务器回放，那么需要用实时时间*/
	if (LINKID_IS_USE_FILETIME(dev->vrfid)) {
		skb->timestamp.tv_sec = h->ts.tv_sec;
		skb->timestamp.tv_nsec = h->ts.tv_usec;
		if ((uint64_t)h->ts.tv_sec < (8 * 3600))
			printf_console("warning:packet timestamp is less than 1970-01-01 08:00:00.000\n");

		tfs_replay_pkt_time[dev->vrfid] = (uint64_t)h->ts.tv_sec;
	} else
		clock_gettime(CLOCK_REALTIME, &skb->timestamp);
	pcap_pkt_count[dev->vrfid]++;

	if ((pcap_pkt_count[dev->vrfid] & 0x7F) == 0)
		rcu_quiescent_state();

	packet_decode_data2skb(skb);
	tfs_listen_packet(skb);
	return;
}

extern int ips_suricata_local_fini();
extern int tts_engine_local_init(void);


//@todo:（暂时）用于回放功能屏蔽magic文件类似识别，排查内存问题
FLOW_LOCAL int replay_pcap_thread_flag = 0;

static int replay_remote_update_file(struct tfs_link *link, struct net_device *dev)
{
	int i;
	uint32_t replay_file_num = 0;
	uint32_t replay_percent = 0;
	char file_path[512] = {0};
	char err_buf[128] = {0};

	for (i = 0; i < link->elements.count && i < MAX_LINK_FILES_NODE; i++) {
		replay_file_num++;
		if (!tfs_replay_thread[link->id] || !link->elements.files[i])
			break;

		snprintf_safe(file_path, 511, "%s%s", TFS_REPLAY_FILE_DIR, link->elements.files[i]->name);
		if (access(file_path, F_OK)) {
			tfs_config_debug_detail("%s does not exist\n", file_path);
			continue;
		}
		if ((handle[link->id] = tcpreplay_pcap_open(file_path, err_buf)) == NULL) {
			tfs_config_debug_detail("failed to open %s err : %s\n", file_path, err_buf);
			return -1;
		}

		tcpreplay_send_packets(handle[link->id], link->replay_ctx, dev, tfs_replay_pcap_process);

		pcap_close(handle[link->id]);
		u_int64_t latest_log_time = atomic64_read(&g_pcap_replay_record.latest_log_time[link->id]);
		tfs_sum_log_create(link->id, 0, latest_log_time, latest_log_time + 1 * 1000);
		replay_percent = replay_file_num * 100 / link->elements.count;
		if (link->replay_percent != replay_percent) {
			link->replay_percent = replay_percent;
			link_conf_set_replay_percent(link);
		}
	}
	return 0;
}

static void _save_dir_pcap_filename(char *dir_name, struct st_replay_info *replay_info)
{
	char full_path[512];
	DIR *dir;
	struct stat statbuf;
	struct dirent *entry;

	if (lstat(dir_name, &statbuf) == -1) {
		printf_console("stat file or dir %s error:%s\n", dir_name, strerror(errno));
		return;
	}

	/* 针对普通文件处理 */
	if (S_ISREG(statbuf.st_mode)) {
		char *suffix = strrchr(dir_name, '.');
		if (suffix && strcmp(suffix, ".pcap") == 0) {
			fprintf(replay_info->fp, "%s\n", dir_name);
			replay_info->total_pcap_num++;
		}
		return;
	}

	/* 非文件夹不处理 */
	if (S_ISDIR(statbuf.st_mode) == 0) {
		return;
	}

	if ((dir = opendir(dir_name)) == NULL) {
		printf_console("error to open dir %s error:%s\n", dir_name, strerror(errno));
		return;
	}

	while ((entry = readdir(dir)) != NULL) {
		if (!tfs_replay_thread[replay_info->link_id]) {
			closedir(dir);
			printf_console("link id %d tfs_replay_thread is zero, so exit\n", replay_info->link_id);
			return;
		}

		if (strcmp(entry->d_name, ".") == 0 || strcmp(entry->d_name, "..") == 0)
			continue;

		snprintf(full_path, sizeof(full_path), "%s/%s", dir_name, entry->d_name);
		if (lstat(full_path, &statbuf) == -1) {
			printf_console("stat file or dir %s error:%s\n", dir_name, strerror(errno));
			continue;
		}

		if (S_ISDIR(statbuf.st_mode)) {
			_save_dir_pcap_filename(full_path, replay_info); // 递归处理子目录
			continue;
		}

		if (S_ISREG(statbuf.st_mode)) {
			char *suffix = strrchr(entry->d_name, '.');
			if (suffix && strcmp(suffix, ".pcap") == 0) {
				fprintf(replay_info->fp, "%s/%s\n", dir_name, entry->d_name);
				replay_info->total_pcap_num++;
			}
		}
	}
	closedir(dir);
}

static int replay_local_dir_file(struct tfs_link *link, struct net_device *dev)
{
	int i;
	uint32_t replay_percent;
	uint32_t replay_file_num;
	struct st_replay_info replay_info = {};
	char pcap_file[512] = {0};
	char list_file_name[512] = {0};
	char err_buf[128] = {0};

	snprintf_safe(list_file_name, sizeof(list_file_name), "%s%d", LINK_REPLAY_FILES_LIST, link->id);
	replay_info.fp = fopen(list_file_name, "w+");
	if (!replay_info.fp) {
		printf("can not open %s so exit\n", list_file_name);
		return -1;
	}
	replay_info.link_id = link->id;

	//将文件夹里面的pcap文件包存到 replay_info->fp 中
	for (i = 0; i < link->elements.count; i++) {
		if (!link->elements.files[i])
			continue;
		_save_dir_pcap_filename(link->elements.files[i]->name, &replay_info);
	}

	if (replay_info.total_pcap_num == 0) {
		printf_console("total find %u files, so exit \n", replay_info.total_pcap_num);
		goto finish;
	}

	printf_console("total find %u files, begin to process\n", replay_info.total_pcap_num);

	rewind(replay_info.fp);
	replay_file_num = 0;

	while (!feof(replay_info.fp)) {
		if (!tfs_replay_thread[link->id])
			break;

		if (fgets(pcap_file, sizeof(pcap_file), replay_info.fp) == NULL)
			continue;

		replay_file_num++;
		pcap_file[strcspn(pcap_file, "\n")] = '\0';

		if (access(pcap_file, F_OK)) {
			printf_console("%s does not exist now ,maybe delete\n", pcap_file);
			continue;
		}
		if ((handle[link->id] = tcpreplay_pcap_open(pcap_file, err_buf)) == NULL) {
			printf_console("failed to open %s err : %s\n", pcap_file, err_buf);
			continue;
		}

		tcpreplay_send_packets(handle[link->id], link->replay_ctx, dev, tfs_replay_pcap_process);

		pcap_close(handle[link->id]);

		replay_percent = replay_file_num * 100 / replay_info.total_pcap_num;
		if (link->replay_percent != replay_percent) {
			link->replay_percent = replay_percent;
			link_conf_set_replay_percent(link);
		}
	}
	printf_console("process finish, total process %u files\n", replay_file_num);

finish:
	fclose(replay_info.fp);

	return 0;
}

extern struct thread_proto_ctx	*wireshark_proto_ident_ctx[128];
extern struct thread_proto_ctx *create_thread_context(int core_id);

void *tfs_replay_pcap_thread(void *arg)
{
	struct tfs_link *link = arg;
	struct net_device *dev;
	char devname[32] = {0};
	char thread_name[32] = {0};
	int ret = -1;
	struct thread_proto_ctx	*ctx = NULL;

	snprintf_safe(thread_name, sizeof(thread_name), "dp_replay%d", link->id);
	prctl(PR_SET_NAME, (unsigned long)thread_name);
	pthread_detach(pthread_self());
	setpriority(PRIO_PROCESS, getpid(), 5);

	if (handle[link->id]) {
		printf_console_silent("replay not end yet of link%u\n", link->id);
		return NULL;
	}

	rcu_register_thread();

	if (alloc_hs_searcher_id()) {
		//assert(0);
	}
	replay_pcap_thread_flag = 1;
	core_id = 0;
	pcap_pkt_count[link->id] = 0;
	pcap_drop_pkt_count[link->id] = 0;
	if (dp_local_init() < 0)
		goto end;
	(void)tts_engine_local_init();

	skb_local_init();

	snprintf(devname, 31, "pcap%d", link->id);
	dev = dev_lookup_by_name(devname);
	if (!dev)
		dev = dev_create_eth(devname);
	if (!dev) {
		printf_console("failed to create pcap replay device\n");
		goto end;
	}
	link->replay_percent = 0;
	link_conf_set_replay_percent(link);
	dev->vrfid = link->id;
	dev->iftype = DEV_TYPE_REPLAY;
	if (LINK_IS_USE_FILETIME(link))
		ret = packet_store_init_link(g_pkt_store_handler, link->id);

	ret = tfs_replay_dedeup_init();
	if (ret)
		goto end;

	if (link->protocol_ident)
		ctx = create_thread_context(core_id);
	wireshark_proto_ident_ctx[core_id] = ctx;

	printf_console("Replay pcapfile start, link_name %s mode %d args %llu / %.3f / %d.\n",
				   link->name, link->replay_ctx->speed.mode, link->replay_ctx->speed.speed,
				   link->replay_ctx->speed.multiplier, link->replay_ctx->speed.pps_multi);
	if (link->source == TFS_LOCAL_UPDATE_REPLAY)
		replay_remote_update_file(link, dev);
	else
		replay_local_dir_file(link, dev);

end:
	if (LINK_IS_USE_FILETIME(link))
		packet_store_uninit_link(g_pkt_store_handler, link->id);

	if (!ret)
		tfs_replay_dedeup_free();
	ips_suricata_local_fini();
	app_engine_local_fini();
	tts_ddos_clear_hash_by_link(link->id);
	handle[link->id] = NULL;
	tfs_replay_thread[link->id] = 0;
	printf_console("Replay pcapfile end, link_name %s replayed %d packets droped %d packets on %s.\n",
				   link->name, pcap_pkt_count[link->id], pcap_drop_pkt_count[link->id], devname);
	tcpreplay_show_stats(link->replay_ctx, true);
	link->replay_status = REPLAY_FINISHED;
	link_conf_set_replay_status(link);
	link->replay_percent = 0;
	link_conf_set_replay_percent(link);
	replay_pcap_thread_flag = 0;
	rcu_unregister_thread();
	free_hs_searcher_id();

	destroy_thread_context(ctx);
	wireshark_proto_ident_ctx[core_id] = NULL;
	return NULL;
}

