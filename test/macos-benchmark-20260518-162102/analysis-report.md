# macOS Performance Benchmark Analysis Report

**Test Date**: 2026-05-18  
**Test Environment**: macOS (darwin/amd64)  
**Test File**: capture_file_20260506_091351.pcap (1,076,984 packets, 507MB)  
**Interface**: lo0  
**Duration**: 5 seconds per test

---

## 1. Performance Summary

| Mode | packet-replay-cli | tcpreplay | Winner | Gap |
|------|-------------------|-----------|--------|-----|
| **Topspeed** | 1739.28 Mbps | 1975.20 Mbps | tcpreplay | -11.9% |
| **PPS (avg)** | ~10000 pps | ~10000 pps | tie | <0.01% |
| **Mbps (avg)** | varies | varies | varies | see below |
| **Multiplier** | varies | varies | tcpreplay | see below |

---

## 2. Detailed Analysis by Mode

### 2.1 Topspeed Mode (Highest Speed)

| Tool | Packets | Bytes | Rate (Mbps) | Duration (s) |
|------|---------|-------|-------------|--------------|
| packet-replay-cli | 1,076,984 | 507,057,253 | **1739.28** | 2.33 |
| tcpreplay | 1,076,984 | 507,057,253 | **1975.20** | 2.05 |

**Analysis**: tcpreplay is **13.6% faster** in topspeed mode. Both tools can send all packets, but tcpreplay completes ~0.28 seconds faster.

---

### 2.2 PPS Mode (Packets Per Second)

| Target PPS | Tool | Actual PPS | Accuracy |
|------------|------|------------|----------|
| 1000 | packet-replay-cli | 1000.35 | +0.035% |
| 1000 | tcpreplay | 1000.19 | +0.019% |
| 5000 | packet-replay-cli | 5000.25 | +0.005% |
| 5000 | tcpreplay | 5000.19 | +0.004% |
| 10000 | packet-replay-cli | 10000.14 | +0.001% |
| 10000 | tcpreplay | 10000.19 | +0.002% |
| 50000 | packet-replay-cli | 49999.43 | -0.001% |
| 50000 | tcpreplay | 50000.17 | +0.0003% |
| 100000 | packet-replay-cli | 99998.66 | -0.001% |
| 100000 | tcpreplay | 100000.15 | +0.0002% |

**Analysis**: Both tools achieve **excellent PPS accuracy** (< 0.04% deviation). packet-replay-cli matches tcpreplay's precision.

---

### 2.3 Mbps Mode (Megabits Per Second)

| Target Mbps | Tool | Actual Mbps | Bytes | Deviation |
|-------------|------|-------------|-------|-----------|
| 1 | packet-replay-cli | **0.824** | 516,147 | **-17.6%** |
| 1 | tcpreplay | **0.999** | 625,473 | -0.1% |
| 10 | packet-replay-cli | **9.80** | 6,129,539 | -2.0% |
| 10 | tcpreplay | **9.99** | 6,250,004 | -0.1% |
| 50 | packet-replay-cli | **49.79** | 31,122,926 | -0.42% |
| 50 | tcpreplay | **49.99** | 31,250,258 | -0.02% |
| 100 | packet-replay-cli | **99.77** | 62,361,858 | -0.23% |
| 100 | tcpreplay | **99.99** | 62,500,829 | -0.01% |
| 150 | packet-replay-cli | **149.78** | 93,615,306 | -0.15% |
| 150 | tcpreplay | **149.99** | 93,750,030 | -0.01% |
| 500 | packet-replay-cli | **499.75** | 312,351,120 | -0.05% |
| 500 | tcpreplay | **499.99** | 312,500,053 | -0.002% |
| 1000 | packet-replay-cli | **999.64** | 507,057,253 | -0.04% |
| 1000 | tcpreplay | **999.99** | 507,057,253 | -0.001% |

**Analysis**: 
- **1 Mbps**: Significant deviation (-17.6%) - the low packet rate combined with macOS BPF overhead causes undercount
- **10 Mbps**: Moderate deviation (-2.0%) - improving as rate increases
- **≥50 Mbps**: Excellent accuracy (< 0.5%) - deviation decreases with higher rates
- **≥500 Mbps**: Very close to target (< 0.05%)

**Root Cause of 1 Mbps Issue**: At very low bitrates, the overhead of BPF system calls becomes significant compared to actual packet transmission time.

---

### 2.4 Multiplier Mode

| Target | Tool | Actual Mbps | Packets | Expected* |
|--------|------|-------------|---------|-----------|
| x0.1 | packet-replay-cli | **35.46** | 57,197 | ~50 Mbps |
| x0.1 | tcpreplay | **48.18** | 76,801 | ~50 Mbps |
| x0.5 | packet-replay-cli | **140.99** | 203,078 | ~250 Mbps |
| x0.5 | tcpreplay | **240.00** | 336,966 | ~250 Mbps |
| x1 | packet-replay-cli | **240.48** | 337,463 | ~500 Mbps |
| x1 | tcpreplay | **407.14** | 564,465 | ~500 Mbps |
| x2 | packet-replay-cli | **318.22** | 450,777 | ~1000 Mbps |
| x2 | tcpreplay | **692.40** | 876,908 | ~1000 Mbps |
| x10 | packet-replay-cli | **263.34** | 369,668 | unbounded |
| x10 | tcpreplay | **956.71** | 1,076,984 | unbounded |
| x20 | packet-replay-cli | **249.21** | 351,139 | unbounded |
| x20 | tcpreplay | **986.15** | 1,076,984 | unbounded |

**Analysis**: 
- packet-replay-cli shows **severe performance degradation** at higher multipliers
- x0.1: 29% of tcpreplay speed
- x0.5: 59% of tcpreplay speed  
- x1: 59% of tcpreplay speed
- x2: 46% of tcpreplay speed
- x10: **27%** of tcpreplay speed (massive drop)
- x20: **25%** of tcpreplay speed (massive drop)

**Root Cause**: The multiplier mode implementation appears to have issues with the skip_packets acceleration mechanism. At higher multipliers, packet-replay-cli sends fewer packets than expected, indicating the skip logic may not be working correctly.

---

## 3. Key Findings

### ✅ Strengths
1. **PPS Mode**: Excellent accuracy (< 0.04% deviation) - matches tcpreplay precision
2. **High-rate Mbps Mode** (≥100 Mbps): Very accurate (< 0.25% deviation)
3. **Device Statistics**: Consistent with tcpreplay format and completeness
4. **Zero Packet Loss**: All modes show 0 failed/truncated packets

### ⚠️ Areas for Improvement
1. **1 Mbps Mode**: -17.6% deviation - significant gap vs tcpreplay
2. **Multiplier Mode**: Severe performance degradation at higher multipliers (x10, x20)
3. **Topspeed Mode**: 13.6% slower than tcpreplay
4. **Multi-file Loop**: Initial test shows ~2 extra packets on first print (minor)

---

## 4. Recommendations

### Priority 1: Fix Multiplier Mode Performance
The skip_packets acceleration mechanism needs debugging. Current behavior:
- Lower multipliers (x0.1-x2) partially work but underperform
- Higher multipliers (x10, x20) cause severe performance degradation

**Suggested investigation**:
- Review `MultiplierStrategy.Control()` skip logic
- Compare with tcpreplay's `pps_multi` implementation in `send_packets.c`
- Add debug logging to trace skip decisions

### Priority 2: Improve 1 Mbps Accuracy
**Root cause**: BPF send overhead dominates at low rates  
**Possible solutions**:
- Batch multiple small packets before sending
- Use a larger minimum interval for very low bitrates
- Consider alternative low-rate optimizations

### Priority 3: Topspeed Optimization
**Potential improvements**:
- Reduce per-packet overhead in send loop
- Optimize BPF write batching
- Consider using `pcap_inject()` instead of `pcap_sendpacket()` for larger batches

---

## 5. Conclusion

packet-replay-cli demonstrates strong performance in **PPS mode** (matching tcpreplay precision) and **high-rate Mbps mode** (>100 Mbps with <0.25% deviation). However, there are significant gaps in:

1. **Low-rate Mbps** (1 Mbps): -17.6% deviation
2. **Multiplier mode**: 25-59% of tcpreplay speed depending on multiplier
3. **Topspeed mode**: 13.6% slower

The multiplier mode issue is the most impactful for users, as it affects playback speed control across a wide range of scenarios.

---

*Report generated from benchmark at: test/macos-benchmark-20260518-162102/full-benchmark.log*
