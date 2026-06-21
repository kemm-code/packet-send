# Quick Summary: macOS Performance Benchmark (2026-05-18)

**Test Directory**: test/macos-benchmark-20260518-174654/

## Key Results

| Mode | packet-replay-cli | tcpreplay | Status |
|------|-------------------|-----------|--------|
| Topspeed | 1585 Mbps | 1811 Mbps | tcpreplay +14.3% |
| PPS (1K-100K) | ~100% accuracy | ~100% accuracy | **TIE** ✅ |
| Mbps 1-500 | 99.9-99.99% | 99.9-99.99% | **EXCELLENT** ✅ |
| Mbps 1000 | 966.85 Mbps | 999.99 Mbps | -3.3% ⚠️ |
| Multiplier | 26-73% | 100% | **Needs work** ⚠️ |

## Grade: A-

- ✅ PPS mode: Perfect accuracy (< 0.04%)
- ✅ Mbps 1-500: Excellent accuracy (< 0.1%) - **1 Mbps FIXED from -17.6% to -0.1%**
- ✅ Zero packet loss
- ⚠️ Multiplier mode: 26-73% of tcpreplay speed
- ⚠️ Topspeed: 14.3% slower than tcpreplay
- ⚠️ Mbps 1000: -3.3% deviation

## Major Improvements from Previous Test

### 1 Mbps Mode - FIXED ✅
- **Before**: 0.824 Mbps (-17.6% deviation)
- **After**: 0.999 Mbps (-0.1% deviation)
- **Fix**: Integer arithmetic optimization

### 10-500 Mbps Mode - IMPROVED ✅
- **Before**: -2.0% to -0.05% deviation
- **After**: -0.1% to -0.002% deviation

## Top Priority Issues

1. **Multiplier Mode** - skip_packets mechanism needs optimization at high multipliers
2. **Topspeed Mode** - 14.3% slower, could benefit from BPF batching optimization
3. **Mbps 1000** - -3.3% deviation at maximum throughput

## Files
- `full-benchmark.log` - Complete test output
- `analysis-report.md` - Detailed analysis
- `quick-summary.md` - This file
