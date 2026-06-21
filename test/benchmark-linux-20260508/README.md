# Linux 基准测试 - 2026-05-08

## 📋 测试概述

本目录包含 Linux 环境下 packet-replay-cli 与 tcpreplay 的性能对比测试数据。

**测试日期**: 2026-05-08  
**测试环境**: Linux 10.222.1.16  
**网络接口**: lo (回环接口)  
**测试文件**: capture_file_20260506_091351.pcap (507 MB, 1,076,984 包)

---

## 📁 文件说明

### 测试日志

| 文件 | 大小 | 说明 |
|------|------|------|
| [txring-test.log](file:///Users/kemm/Documents/packet-send/test/benchmark-linux-20260508/txring-test.log) | 48 KB | TX_RING 发送器完整测试日志 |
| [pfpacket-test.log](file:///Users/kemm/Documents/packet-send/test/benchmark-linux-20260508/pfpacket-test.log) | 48 KB | PF_PACKET 发送器完整测试日志 |
| [pcap-test.log](file:///Users/kemm/Documents/packet-send/test/benchmark-linux-20260508/pcap-test.log) | 47 KB | PCAP 发送器完整测试日志 |

### 分析报告

| 文件 | 大小 | 说明 |
|------|------|------|
| [analysis-report.md](file:///Users/kemm/Documents/packet-send/test/benchmark-linux-20260508/analysis-report.md) | 13 KB | 详细分析报告（含所有测试数据、偏差分析、Linux vs macOS 对比） |
| [quick-summary.md](file:///Users/kemm/Documents/packet-send/test/benchmark-linux-20260508/quick-summary.md) | 5 KB | 快速参考（核心指标对比、使用建议） |

---

## 🎯 核心发现

### topspeed 模式性能（优秀）

| 发送器 | 速率 (Mbps) | vs tcpreplay |
|--------|------------|--------------|
| tcpreplay | **1304.76** | 基准 ✅ |
| packet-replay-cli (PF_PACKET) | **1152.38** | **-11.7%** ✅ |
| packet-replay-cli (TX_RING) | **1137.25** | **-12.8%** ✅ |
| packet-replay-cli (PCAP) | **1098.02** | **-15.8%** ✅ |

**对比 macOS**: Linux 性能远超 macOS（**+22-25%**）

### PPS 模式精度（优秀）

- ✅ 10K PPS: 99.92% 精度
- ✅ 50K PPS: 99.88% 精度
- ✅ 100K PPS: 99.91% 精度
- 与 tcpreplay 基本一致

### Mbps 模式精度（优秀）

- ✅ 1-500 Mbps: 99.8-100.1% 精度
- ✅ 1000 Mbps: 96.6-97.5% 精度
- **远超 macOS 的 73%**

### 倍速模式（严重问题）❌

- ❌ x1 倍速：只有 tcpreplay 的 16%
- ❌ x10 倍速：只能发 9% 的包
- **时间控制逻辑需要修复**

---

## 🧪 测试命令

### TX_RING 发送器测试

```bash
sshpass -p 'sapling' ssh root@10.222.1.16 "cd /home/kemm && bash benchmark.sh -i lo -s 1 -D 5 --sender-type tx-ring capture_file_20260506_091351.pcap"
```

### PF_PACKET 发送器测试

```bash
sshpass -p 'sapling' ssh root@10.222.1.16 "cd /home/kemm && bash benchmark.sh -i lo -s 1 -D 5 --sender-type pf-packet capture_file_20260506_091351.pcap"
```

### PCAP 发送器测试

```bash
sshpass -p 'sapling' ssh root@10.222.1.16 "cd /home/kemm && bash benchmark.sh -i lo -s 1 -D 5 --sender-type pcap capture_file_20260506_091351.pcap"
```

---

## 📊 测试覆盖

### 测试模式

- ✅ 倍速模式: x0.1, x0.5, x1, x2, x10, x20
- ✅ PPS 模式: 1K, 5K, 10K, 50K, 100K
- ✅ Mbps 模式: 1, 10, 50, 100, 150, 500, 1000
- ✅ topspeed 模式

### 对比工具

- packet-replay-cli (TX_RING 发送器)
- packet-replay-cli (PF_PACKET 发送器)
- packet-replay-cli (PCAP 发送器)
- tcpreplay (基准)

---

## 💡 主要结论

### 优势

1. ✅ **topspeed 性能优秀**（达到 tcpreplay 的 84-88%）
2. ✅ **PPS 模式精度极高**（99.88-100%）
3. ✅ **Mbps 模式精度高**（96.6-100.1%）
4. ✅ **零丢包**（所有测试 Failed packets = 0）
5. ✅ **Linux 远超 macOS**（+22-25%）
6. ✅ **PF_PACKET 略优于 TX_RING**（+1.3%）

### 劣势

1. ❌ **倍速模式包数偏差巨大**（x0.1-x20，完成率仅 8-17%）
2. ⚠️ **与 tcpreplay 仍有 12-16% 差距**（topspeed 模式）
3. ⚠️ **TX_RING 未达预期性能**（略慢于 PF_PACKET）

---

## 📖 阅读建议

1. **快速了解结果** → 阅读 [quick-summary.md](file:///Users/kemm/Documents/packet-send/test/benchmark-linux-20260508/quick-summary.md)
2. **详细数据分析** → 阅读 [analysis-report.md](file:///Users/kemm/Documents/packet-send/test/benchmark-linux-20260508/analysis-report.md)
3. **查看原始数据** → 查看测试日志文件

---

## 🚀 下一步优化建议

1. **高优先级**: 修复倍速模式时间控制逻辑
   - 对比 tcpreplay 的时间同步机制
   - 检查 timeDelta 更新逻辑
   - 验证 sleep 精度

2. **中优先级**: 优化 TX_RING flush 机制
   - 减少后台线程 usleep 时间
   - 或改为每包立即 flush（topspeed 模式）

3. **低优先级**: 进一步优化 topspeed 性能
   - 减少 Go 运行时开销
   - 优化 gopacket 迭代器
   - 考虑 ZeroCopy 优化

---

**生成时间**: 2026-05-08 10:15:00
