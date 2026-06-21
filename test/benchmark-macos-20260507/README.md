# macOS 基准测试 - 2026-05-07

## 📋 测试概述

本目录包含 macOS 环境下 packet-replay-cli 与 tcpreplay 的性能对比测试数据。

**测试日期**: 2026-05-08  
**测试环境**: macOS 15.7.5  
**网络接口**: lo0 (回环接口)  
**测试文件**: capture_file_20260506_091351.pcap (507 MB, 1,076,984 包)

---

## 📁 文件说明

### 测试日志

| 文件 | 大小 | 说明 |
|------|------|------|
| [bpf-test.log](file:///Users/kemm/Documents/packet-send/test/benchmark-macos-20260507/bpf-test.log) | 59 KB | BPF 发送器完整测试日志 |
| [pcap-test.log](file:///Users/kemm/Documents/packet-send/test/benchmark-macos-20260507/pcap-test.log) | 59 KB | PCAP 发送器完整测试日志 |

### 分析报告

| 文件 | 大小 | 说明 |
|------|------|------|
| [analysis-report.md](file:///Users/kemm/Documents/packet-send/test/benchmark-macos-20260507/analysis-report.md) | 10 KB | 详细分析报告（含所有测试数据、偏差分析） |
| [quick-summary.md](file:///Users/kemm/Documents/packet-send/test/benchmark-macos-20260507/quick-summary.md) | 3.5 KB | 快速参考（核心指标对比、使用建议） |

---

## 🎯 核心发现

### topspeed 模式性能

| 发送器 | 速率 (Mbps) | vs tcpreplay |
|--------|------------|--------------|
| tcpreplay | **1909.20** | 基准 ✅ |
| packet-replay-cli (PCAP) | **918.62** | -51.9% |
| packet-replay-cli (BPF) | **904.27** | -52.6% |

### PPS 模式精度（优秀）

- ✅ 10K PPS: 100% 精度
- ✅ 50K PPS: 99.998% 精度
- ✅ 100K PPS: 99.997% 精度

### Mbps 模式精度

- ✅ 1-500 Mbps: 99.99-100.1% 精度
- ❌ 1000 Mbps: 72.95-78.14% 精度（macOS lo0 接口限制）

---

## 🧪 测试命令

### BPF 发送器测试

```bash
bash benchmark.sh -i lo0 -s 1 -D 5 --sender-type bpf capture_file_20260506_091351.pcap
```

### PCAP 发送器测试

```bash
bash benchmark.sh -i lo0 -s 1 -D 5 --sender-type pcap capture_file_20260506_091351.pcap
```

---

## 📊 测试覆盖

### 测试模式

- ✅ 倍速模式: x0.1, x0.5, x1, x2, x10, x20
- ✅ PPS 模式: 1K, 5K, 10K, 50K, 100K
- ✅ Mbps 模式: 1, 10, 50, 100, 150, 500, 1000
- ✅ topspeed 模式

### 对比工具

- packet-replay-cli (BPF 发送器)
- packet-replay-cli (PCAP 发送器)
- tcpreplay (基准)

---

## 💡 主要结论

### 优势

1. ✅ **PPS 模式精度极高**（99.997-100%）
2. ✅ **低速率 Mbps 模式精确**（99.99-100.1%）
3. ✅ **零丢包**（所有测试 Failed packets = 0）
4. ✅ **PCAP 略优于 BPF**（+1.6%）

### 劣势

1. ❌ **topspeed 性能只有 tcpreplay 的 47-48%**
2. ❌ **高倍速模式包数偏差大**（x1-x20）
3. ❌ **1000 Mbps 模式达不到目标**（macOS lo0 限制）

---

## 📖 阅读建议

1. **快速了解结果** → 阅读 [quick-summary.md](file:///Users/kemm/Documents/packet-send/test/benchmark-macos-20260507/quick-summary.md)
2. **详细数据分析** → 阅读 [analysis-report.md](file:///Users/kemm/Documents/packet-send/test/benchmark-macos-20260507/analysis-report.md)
3. **查看原始数据** → 查看 [bpf-test.log](file:///Users/kemm/Documents/packet-send/test/benchmark-macos-20260507/bpf-test.log) 和 [pcap-test.log](file:///Users/kemm/Documents/packet-send/test/benchmark-macos-20260507/pcap-test.log)

---

**生成时间**: 2026-05-08 09:59:00
