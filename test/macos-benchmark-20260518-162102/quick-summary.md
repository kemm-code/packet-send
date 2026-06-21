# Quick Summary: macOS Performance Benchmark

**Date**: 2026-05-18  
**Directory**: test/macos-benchmark-20260518-162102/

## Key Results

| Mode | packet-replay-cli | tcpreplay | Status |
|------|-------------------|-----------|--------|
| Topspeed | 1739 Mbps | 1975 Mbps | tcpreplay +13.6% |
| PPS (1K-100K) | ~100% accuracy | ~100% accuracy | **TIE** ✅ |
| Mbps ≥100 | 99.77-999.64% | 99.99% | **OK** ✅ |
| Mbps 1-10 | 82.4-98.0% | 99.9-99.9% | **Needs work** ⚠️ |
| Multiplier | 25-59% of tc | 100% | **Needs work** ⚠️ |

## Grade: B+

- ✅ PPS mode: Perfect accuracy
- ✅ High-rate Mbps: Excellent accuracy
- ⚠️ Low-rate Mbps: 1 Mbps off by 17.6%
- ⚠️ Multiplier mode: Performance degrades severely at high multipliers
- ⚠️ Topspeed: 13.6% slower than tcpreplay

## Top Priority Issues

1. **Multiplier Mode** - skip_packets mechanism broken at high multipliers
2. **1 Mbps Precision** - BPF overhead dominates at low rates

## Files
- `full-benchmark.log` - Complete test output
- `topspeed-benchmark.log` - Topspeed mode results
- `analysis-report.md` - Detailed analysis
- `quick-summary.md` - This file
