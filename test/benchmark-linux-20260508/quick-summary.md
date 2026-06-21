# Linux 性能对比快速参考

**测试日期**: 2026-05-08  
**测试环境**: Linux 10.222.1.16, lo 回环接口  
**测试文件**: capture_file_20260506_091351.pcap (1,076,984 包, 507 MB)

---

## 🎯 核心指标对比

### 最高速度模式 (topspeed)

| 发送器 | 速率 (Mbps) | PPS | 耗时 (秒) | vs tcpreplay |
|--------|------------|-----|----------|--------------|
| **tcpreplay** | **1304.76** | 346,413 | 3.10 | 基准 ✅ |
| packet-replay-cli (PF_PACKET) | **1152.38** | 305,956 | 3.52 | **-11.7%** |
| packet-replay-cli (TX_RING) | **1137.25** | 301,940 | 3.56 | **-12.8%** |
| packet-replay-cli (PCAP) | **1098.02** | 291,523 | 3.69 | **-15.8%** |

### PPS 模式精度

| 目标 PPS | packet-replay-cli | tcpreplay | 偏差 |
|----------|------------------|-----------|------|
| 10,000 | 9,992 | 10,000 | **-0.08%** ✅ |
| 50,000 | 49,941 | 50,000 | **-0.12%** ✅ |
| 100,000 | 99,914 | 100,000 | **-0.09%** ✅ |

### Mbps 模式精度

| 目标 Mbps | packet-replay-cli | tcpreplay | 偏差 |
|-----------|------------------|-----------|------|
| 100 | 99.99 | 99.99 | **-0.01%** ✅ |
| 500 | 499.77 | 499.99 | **-0.05%** ✅ |
| 1000 | 969.59 | 999.03 | **-3.0%** ✅ |

### 倍速模式 (x1)

| 工具 | 发送包数 | 速率 (Mbps) | vs tcpreplay |
|------|---------|------------|--------------|
| tcpreplay | 557,097 | 400.55 | 基准 ✅ |
| packet-replay-cli (TX_RING) | 92,422 | 56.74 | **-83.4%** ❌ |
| packet-replay-cli (PF_PACKET) | 89,275 | 55.23 | **-83.9%** ❌ |
| packet-replay-cli (PCAP) | 88,837 | 55.01 | **-84.0%** ❌ |

---

## 📊 发送成功包数统计

### 完整发送的模式

| 模式 | packet-replay-cli | tcpreplay | 状态 |
|------|------------------|-----------|------|
| topspeed | 1,076,984 | 1,076,984 | ✅ 完整 |
| 1000 Mbps | 1,076,984 | 1,076,984 | ✅ 完整 |

### 未完成发送的模式

| 模式 | packet-replay-cli | tcpreplay | 完成率 |
|------|------------------|-----------|--------|
| x1 倍速 | 92,422 (TX_RING) | 557,097 | **16.6%** ❌ |
| x10 倍速 | 91,885 (TX_RING) | 1,076,984 | **8.5%** ❌ |

---

## 🆚 Linux vs macOS 对比

### topspeed 模式

| 环境 | 发送器 | 速率 (Mbps) | vs tcpreplay |
|------|--------|------------|--------------|
| **Linux** | TX_RING | 1137.25 | **-12.8%** ✅ |
| **macOS** | BPF | 904.27 | **-52.6%** ❌ |
| **Linux** | PF_PACKET | 1152.38 | **-11.7%** ✅ |
| **macOS** | PCAP | 918.62 | **-51.9%** ❌ |

**结论**: Linux 性能远超 macOS（**+22-25%**）

### 1000 Mbps 模式精度

| 环境 | 实际 Mbps | 偏差 |
|------|----------|------|
| **Linux** | 969.59 | **-3.0%** ✅ |
| **macOS** | 729.53 | **-27.0%** ❌ |

**结论**: Linux 精度远超 macOS（**+24%**）

---

## 🏆 综合评分

| 维度 | TX_RING | PF_PACKET | PCAP | tcpreplay |
|------|---------|-----------|------|-----------|
| **topspeed 性能** | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| **PPS 精度** | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| **Mbps 精度** | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| **倍速性能** | ⭐ | ⭐ | ⭐ | ⭐⭐⭐⭐⭐ |
| **零丢包** | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |

---

## 💡 使用建议

### ✅ 推荐使用场景

1. **topspeed 模式**
   - Linux TX_RING/PF_PACKET 性能优秀（1100+ Mbps）
   - 达到 tcpreplay 的 84-88%
   - 远超 macOS 的 47-48%

2. **PPS 模式**（1K-100K PPS）
   - 精度极高（99.88-100%）
   - 与 tcpreplay 基本一致
   - 适合精确控制包速率

3. **Mbps 模式**（1-1000 Mbps）
   - 精度高（96.6-100.1%）
   - 1000 Mbps 也能达到 97%
   - 远超 macOS 的 73%

4. **功能测试和调试**
   - 零丢包
   - 详细的统计信息
   - 支持多种发送器类型

### ❌ 不推荐场景

1. **倍速模式**（x0.1-x20）
   - x1 倍速：只有 tcpreplay 的 16%
   - x10 倍速：只能发 9% 的包
   - **时间控制逻辑需要修复**

---

## 📝 推荐发送器

### Linux 环境

1. **首选: PF_PACKET** ⭐⭐⭐⭐⭐
   - topspeed 性能最佳（1152 Mbps）
   - PPS/Mbps 精度极高
   - 代码简洁

2. **次选: TX_RING** ⭐⭐⭐⭐
   - topspeed 性能略低于 PF_PACKET（-1.3%）
   - 零拷贝机制（理论上应该更快）
   - 需要优化 flush 机制

3. **备选: PCAP** ⭐⭐⭐
   - topspeed 性能较低（1098 Mbps）
   - 兼容性好
   - 适合快速测试

---

## 📖 详细报告

完整分析报告：[analysis-report.md](file:///Users/kemm/Documents/packet-send/test/benchmark-linux-20260508/analysis-report.md)

测试日志：
- TX_RING: [txring-test.log](file:///Users/kemm/Documents/packet-send/test/benchmark-linux-20260508/txring-test.log)
- PF_PACKET: [pfpacket-test.log](file:///Users/kemm/Documents/packet-send/test/benchmark-linux-20260508/pfpacket-test.log)
- PCAP: [pcap-test.log](file:///Users/kemm/Documents/packet-send/test/benchmark-linux-20260508/pcap-test.log)
