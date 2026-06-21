#!/bin/bash
# C 语言嵌入式回放控制器测试脚本
# 用法：./test-c-controller.sh

set -e

HOST="192.168.223.11"
PASSWORD="sapling"
REMOTE_DIR="/root/packet-send"
PCAP_FILE="capture_file_20260506_091351.pcap"

echo "========================================="
echo "C 语言嵌入式回放控制器测试"
echo "========================================="
echo ""

# Step 1: 编译 C 版本
echo "📦 Step 1: 编译 C 语言版本..."
sshpass -p "$PASSWORD" ssh -o StrictHostKeyChecking=no root@$HOST "cd $REMOTE_DIR && CGO_ENABLED=1 /usr/local/go/bin/go build -buildvcs=false -o packet-replay-cli-c ./cmd/cli/main.go && echo '✅ C 版本编译成功'"

echo ""

# Step 2: PPS 100K 测试（3次）
echo "🧪 Step 2: PPS 100K 测试（3次）..."
echo ""

for i in 1 2 3; do
  echo "=== C 版本 Test $i ==="
  sshpass -p "$PASSWORD" ssh -o StrictHostKeyChecking=no root@$HOST "cd $REMOTE_DIR && timeout 10 ./packet-replay-cli-c -i lo -p 100000 --duration 5 --sender-type tx-ring $PCAP_FILE 2>&1 | grep -E 'Actual|Rated|Successful'"
  echo ""
done

echo ""

# Step 3: Go 版本对比（3次）
echo "🔍 Step 3: Go 版本对比（3次）..."
echo ""

for i in 1 2 3; do
  echo "=== Go 版本 Test $i ==="
  sshpass -p "$PASSWORD" ssh -o StrictHostKeyChecking=no root@$HOST "cd $REMOTE_DIR && timeout 10 ./packet-replay-cli -i lo -p 100000 --duration 5 --sender-type tx-ring $PCAP_FILE 2>&1 | grep -E 'Actual|Rated|Successful'"
  echo ""
done

echo ""

# Step 4: tcpreplay 基准
echo "📊 Step 4: tcpreplay 基准..."
sshpass -p "$PASSWORD" ssh -o StrictHostKeyChecking=no root@$HOST "cd $REMOTE_DIR && timeout 10 /root/tcpreplay-4.5.2/src/tcpreplay -i lo -p 100000 --duration 5 $PCAP_FILE 2>&1 | tail -5"

echo ""
echo "========================================="
echo "测试完成！"
echo "========================================="
echo ""
echo "📝 对比总结："
echo "  - C 版本（packet-replay-cli-c）"
echo "  - Go 版本（packet-replay-cli）"
echo "  - tcpreplay 基准"
echo ""
echo "请查看上面的输出，对比三个版本的精度差异。"
