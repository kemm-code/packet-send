#!/bin/bash

# packet-replay-cli vs tcpreplay 性能对比脚本
# 使用方法: ./benchmark.sh [选项] <pcap文件>

# 默认参数
INTERFACE="lo0"
LOOP_COUNT=1
STATS_INTERVAL=0  # 默认不打印统计信息
TEST_MODE="all"  # all, multiplier, pps, mbps, topspeed
INTERRUPTED=0
DURATION=0  # 默认不设置持续时间（工具级别持续时间限制）
LIMIT=0  # 默认不限制数据包数量
SENDER_TYPE=""  # 默认不指定发送器类型（使用平台默认值）

# 测试参数定义
SPEED_MULTIPLIERS=(0.1 0.5 1 2 10 20)  # 倍速模式测试参数
PPS_RATES=(1000 5000 10000 50000 100000)  # PPS模式测试参数
MBPS_RATES=(0.1 0.5 1 10 50 100 150 500 1000)  # Mbps模式测试参数

# 结果存储文件
RESULTS_FILE="/tmp/packet-replay-benchmark-$$"
RESULTS_TMP="${RESULTS_FILE}.tmp"

# 显示帮助信息
show_help() {
    echo "packet-replay-cli vs tcpreplay 性能对比脚本"
    echo ""
    echo "用法: $0 [选项] <pcap文件>"
    echo ""
    echo "选项:"
    echo "  -i, --interface <设备名>   指定网络接口 (默认: lo0)"
    echo "  -l, --loop <次数>          指定循环次数 (默认: 1)"
    echo "  -s, --stats <秒>           统计信息打印间隔 (默认: 0=不打印)"
    echo "  -m, --mode <模式>          测试模式:"
    echo "                               all        - 所有模式"
    echo "                               multiplier - 倍速模式 (x1, x2, x10)"
    echo "                               pps        - PPS模式 (1000, 5000, 10000)"
    echo "                               mbps       - Mbps模式 (1, 10, 100)"
    echo "                               topspeed   - 最高速度模式"
    echo "  -D, --duration <秒>        限制发送持续时间 (默认: 0=不限制)"
    echo "  -L, --limit <数量>         限制发送数据包数量 (默认: 0=不限制)"
    echo "  --sender-type <类型>       发送器类型 (tx-ring, pf-packet, bpf, pcap)"
    echo "  -h, --help                 显示此帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 test/imap6.pcap"
    echo "  $0 -i en0 -l 3 -m pps test/imap6.pcap"
    echo "  $0 --interface lo0 --mode all capture.pcap"
    echo "  $0 -m mbps -D 60 test/imap6.pcap  # Mbps模式，发送60秒后停止"
    echo "  $0 -m topspeed -L 10000 test/imap6.pcap  # 最高速度模式，发送10000个包后停止"
}

# 信号处理函数
handle_signal() {
    echo ""
    echo "收到中断信号，正在停止..."
    INTERRUPTED=1
    # 杀死当前运行的工具进程
    if [[ -n "$TOOL_PID" ]]; then
        kill "$TOOL_PID" 2>/dev/null
        wait "$TOOL_PID" 2>/dev/null
    fi
    # 杀死所有子进程
    jobs -p | xargs -r kill 2>/dev/null
    rm -f "${RESULTS_FILE}"* 2>/dev/null
    exit 0
}

trap handle_signal SIGINT SIGTERM

# 清理函数（退出时调用）
cleanup() {
    rm -f "${RESULTS_FILE}"* 2>/dev/null
}
trap cleanup EXIT

# 解析命令行参数
while [[ $# -gt 0 ]]; do
    case "$1" in
        -i|--interface)
            INTERFACE="$2"
            shift 2
            ;;
        -l|--loop)
            LOOP_COUNT="$2"
            shift 2
            ;;
        -s|--stats)
            STATS_INTERVAL="$2"
            shift 2
            ;;
        -m|--mode)
            TEST_MODE="$2"
            shift 2
            ;;
        -D|--duration)
            DURATION="$2"
            shift 2
            ;;
        -L|--limit)
            LIMIT="$2"
            shift 2
            ;;
        --sender-type)
            SENDER_TYPE="$2"
            shift 2
            ;;
        -h|--help)
            show_help
            exit 0
            ;;
        *)
            PCAP_FILE="$1"
            shift
            ;;
    esac
done

# 检查pcap文件是否存在
if [[ -z "$PCAP_FILE" || ! -f "$PCAP_FILE" ]]; then
    echo "错误: 请指定有效的pcap文件"
    show_help
    exit 1
fi

# 检查工具是否存在
# 根据当前操作系统和架构自动选择正确的二进制文件路径
OS_NAME=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH_NAME=$(uname -m)

# 转换架构名称
if [[ "$ARCH_NAME" == "x86_64" ]]; then
    ARCH_NAME="amd64"
elif [[ "$ARCH_NAME" == "aarch64" ]] || [[ "$ARCH_NAME" == "arm64" ]]; then
    ARCH_NAME="arm64"
fi

# 构建二进制文件路径
BIN_DIR="./bin/${OS_NAME}/${ARCH_NAME}"
BIN_NAME="packet-replay-cli"

# Windows 需要添加 .exe 后缀
if [[ "$OS_NAME" == "windows" ]] || [[ "$OS_NAME" == "mingw64" ]] || [[ "$OS_NAME" == "msys" ]]; then
    BIN_NAME="packet-replay-cli.exe"
    OS_NAME="windows"
fi

# 按优先级查找：编译目录 > 当前目录 > PATH
if [[ -x "${BIN_DIR}/${BIN_NAME}" ]]; then
    PACKET_REPLAY_CLI="${BIN_DIR}/${BIN_NAME}"
else
    echo "错误: ${BIN_NAME} 不存在，请先构建"
    echo "  期望路径: ${BIN_DIR}/${BIN_NAME}"
    exit 1
fi

echo "使用 packet-replay-cli: ${PACKET_REPLAY_CLI}"

if ! command -v tcpreplay &> /dev/null; then
    echo "错误: tcpreplay 未安装"
    exit 1
fi

# 测试文件信息
echo "========================================"
echo "          测试配置信息"
echo "========================================"
echo "接口:         $INTERFACE"
echo "测试文件:     $PCAP_FILE"
echo "文件大小:     $(ls -lh "$PCAP_FILE" | awk '{print $5}')"
echo "循环次数:     $LOOP_COUNT"
echo "统计间隔:     $STATS_INTERVAL 秒"
echo "测试模式:     $TEST_MODE"
if [[ "$DURATION" -gt 0 ]]; then
    echo "持续时间:     $DURATION 秒"
fi
if [[ "$LIMIT" -gt 0 ]]; then
    echo "包数量限制:   $LIMIT 个"
fi
if [[ -n "$SENDER_TYPE" ]]; then
    echo "发送器类型:   $SENDER_TYPE"
else
    echo "发送器类型:   自动 (平台默认)"
fi
echo "========================================"
echo ""

# 定义测试函数
run_test() {
    local tool=$1
    local mode=$2
    local param=$3
    local label=$4
    
    echo "[$(date '+%H:%M:%S')] 正在测试: $tool $mode $param"
    
    # 构建限制参数
    local limit_params=""
    if [[ "$DURATION" -gt 0 ]]; then
        limit_params="$limit_params --duration $DURATION"
    fi
    if [[ "$LIMIT" -gt 0 ]]; then
        limit_params="$limit_params --limit $LIMIT"
    fi
    
    # 构建统计参数（仅在 STATS_INTERVAL > 0 时添加）
    local stats_params=""
    if [[ "$STATS_INTERVAL" -gt 0 ]]; then
        stats_params="--stats $STATS_INTERVAL"
    fi
    
    # 捕获输出并保存到临时文件
    local output_file="${RESULTS_TMP}-${tool}-${mode}-${label// /_}"
    
    # 构建发送器类型参数（仅对 packet-replay-cli 有效）
    local sender_type_params=""
    if [[ -n "$SENDER_TYPE" ]]; then
        sender_type_params="--sender-type $SENDER_TYPE"
    fi
    
    if [[ "$tool" == "packet-replay-cli" ]]; then
        case "$mode" in
            "multiplier")
                $PACKET_REPLAY_CLI -i "$INTERFACE" -x "$param" -l "$LOOP_COUNT" $stats_params $limit_params $sender_type_params "$PCAP_FILE" > "$output_file" 2>&1 &
                ;;
            "pps")
                $PACKET_REPLAY_CLI -i "$INTERFACE" -p "$param" -l "$LOOP_COUNT" $stats_params $limit_params $sender_type_params "$PCAP_FILE" > "$output_file" 2>&1 &
                ;;
            "mbps")
                $PACKET_REPLAY_CLI -i "$INTERFACE" -M "$param" -l "$LOOP_COUNT" $stats_params $limit_params $sender_type_params "$PCAP_FILE" > "$output_file" 2>&1 &
                ;;
            "topspeed")
                $PACKET_REPLAY_CLI -i "$INTERFACE" -t -l "$LOOP_COUNT" $stats_params $limit_params $sender_type_params "$PCAP_FILE" > "$output_file" 2>&1 &
                ;;
        esac
    elif [[ "$tool" == "tcpreplay" ]]; then
        case "$mode" in
            "multiplier")
                tcpreplay -i "$INTERFACE" -x "$param" -l "$LOOP_COUNT" $stats_params $limit_params "$PCAP_FILE" > "$output_file" 2>&1 &
                ;;
            "pps")
                tcpreplay -i "$INTERFACE" -p "$param" -l "$LOOP_COUNT" $stats_params $limit_params "$PCAP_FILE" > "$output_file" 2>&1 &
                ;;
            "mbps")
                tcpreplay -i "$INTERFACE" -M "$param" -l "$LOOP_COUNT" $stats_params $limit_params "$PCAP_FILE" > "$output_file" 2>&1 &
                ;;
            "topspeed")
                tcpreplay -i "$INTERFACE" -t -l "$LOOP_COUNT" $stats_params $limit_params "$PCAP_FILE" > "$output_file" 2>&1 &
                ;;
        esac
    fi
    
    # 记录进程ID
    TOOL_PID=$!
    
    # 等待进程完成
    wait "$TOOL_PID" 2>/dev/null
    TOOL_PID=""
    
    # 显示输出
    cat "$output_file"
    echo ""
}

# 运行测试
case "$TEST_MODE" in
    "multiplier")
        echo "============== 倍速模式测试 =============="
        for speed in "${SPEED_MULTIPLIERS[@]}"; do
            echo "-------- 倍速 x$speed --------"
            run_test "packet-replay-cli" "multiplier" "$speed" "x$speed"
            run_test "tcpreplay" "multiplier" "$speed" "x$speed"
        done
        ;;
    
    "pps")
        echo "============== PPS模式测试 =============="
        for pps in "${PPS_RATES[@]}"; do
            echo "-------- PPS $pps --------"
            run_test "packet-replay-cli" "pps" "$pps" "$pps pps"
            run_test "tcpreplay" "pps" "$pps" "$pps pps"
        done
        ;;
    
    "mbps")
        echo "============== Mbps模式测试 =============="
        for mbps in "${MBPS_RATES[@]}"; do
            echo "-------- Mbps $mbps --------"
            run_test "packet-replay-cli" "mbps" "$mbps" "$mbps Mbps"
            run_test "tcpreplay" "mbps" "$mbps" "$mbps Mbps"
        done
        ;;
    
    "topspeed")
        echo "============== 最高速度模式测试 =============="
        run_test "packet-replay-cli" "topspeed" "" "topspeed"
        run_test "tcpreplay" "topspeed" "" "topspeed"
        ;;
    
    "all")
        echo "============== 倍速模式测试 =============="
        for speed in "${SPEED_MULTIPLIERS[@]}"; do
            echo "-------- 倍速 x$speed --------"
            run_test "packet-replay-cli" "multiplier" "$speed" "x$speed"
            run_test "tcpreplay" "multiplier" "$speed" "x$speed"
        done
        
        echo "============== PPS模式测试 =============="
        for pps in "${PPS_RATES[@]}"; do
            echo "-------- PPS $pps --------"
            run_test "packet-replay-cli" "pps" "$pps" "$pps pps"
            run_test "tcpreplay" "pps" "$pps" "$pps pps"
        done
        
        echo "============== Mbps模式测试 =============="
        for mbps in "${MBPS_RATES[@]}"; do
            echo "-------- Mbps $mbps --------"
            run_test "packet-replay-cli" "mbps" "$mbps" "$mbps Mbps"
            run_test "tcpreplay" "mbps" "$mbps" "$mbps Mbps"
        done
        
        echo "============== 最高速度模式测试 =============="
        run_test "packet-replay-cli" "topspeed" "" "topspeed"
        run_test "tcpreplay" "topspeed" "" "topspeed"
        ;;
    
    *)
        echo "错误: 未知模式: $TEST_MODE"
        show_help
        exit 1
        ;;
esac

echo "========================================"
echo "              测试完成"
echo "========================================"
echo ""

# 解析结果并生成对比表格
parse_and_show_results() {
    echo ""
    echo "========================================================================================================"
    echo "                                    性能对比分析结果"
    echo "========================================================================================================"
    echo ""
    
    # 辅助函数：解析统计信息（兼容 packet-replay-cli 和 tcpreplay）
    parse_stats() {
        local output_file=$1
        local tool=$2
        
        if [[ "$tool" == "packet-replay-cli" ]]; then
            # packet-replay-cli 格式
            PACKETS=$(grep -oE '实际发送: [0-9]+' "$output_file" | tail -1 | grep -oE '[0-9]+')
            BYTES=$(grep -oE '\([0-9]+ 字节\)' "$output_file" | tail -1 | grep -oE '[0-9]+')
            DURATION=$(grep -oE '在 [0-9.]+ 秒内' "$output_file" | tail -1 | grep -oE '[0-9.]+')
            MBPS=$(grep -oE '[0-9.]+ Mbps' "$output_file" | tail -1 | awk '{print $1}')
        else
            # tcpreplay 格式
            PACKETS=$(grep -oE 'Actual: [0-9]+' "$output_file" | tail -1 | grep -oE '[0-9]+')
            BYTES=$(grep -oE '\([0-9]+ bytes\)' "$output_file" | tail -1 | grep -oE '[0-9]+')
            DURATION=$(grep -oE 'in [0-9.]+ seconds' "$output_file" | tail -1 | grep -oE '[0-9.]+')
            MBPS=$(grep -oE '[0-9.]+ Mbps' "$output_file" | tail -1 | awk '{print $1}')
        fi
        
        [[ -z "$PACKETS" ]] && PACKETS="N/A"
        [[ -z "$BYTES" ]] && BYTES="N/A"
        [[ -z "$MBPS" ]] && MBPS="N/A"
        [[ -z "$DURATION" ]] && DURATION="N/A"
    }
    
    # 根据不同的测试模式解析结果
    case "$TEST_MODE" in
        "multiplier")
            echo "倍速模式对比:"
            echo "--------------------------------------------------------------------------------------------------------------------"
            printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "倍速" "工具" "数据包数" "字节数" "速率(Mbps)" "耗时(秒)"
            echo "--------------------------------------------------------------------------------------------------------------------"
            
            for speed in "${SPEED_MULTIPLIERS[@]}"; do
                for tool in "packet-replay-cli" "tcpreplay"; do
                    local output_file="${RESULTS_TMP}-${tool}-multiplier-x${speed}"
                    if [[ -f "$output_file" ]]; then
                        parse_stats "$output_file" "$tool"
                        printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "x${speed}" "$tool" "$PACKETS" "$BYTES" "$MBPS" "$DURATION"
                    fi
                done
            done
            ;;
        
        "pps")
            echo "PPS模式对比:"
            echo "--------------------------------------------------------------------------------------------------------------------"
            printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "目标PPS" "工具" "实际发送" "字节数" "速率(Mbps)" "耗时(秒)"
            echo "--------------------------------------------------------------------------------------------------------------------"
            
            for pps in "${PPS_RATES[@]}"; do
                for tool in "packet-replay-cli" "tcpreplay"; do
                    local output_file="${RESULTS_TMP}-${tool}-pps-${pps}_pps"
                    if [[ -f "$output_file" ]]; then
                        parse_stats "$output_file" "$tool"
                        printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "$pps" "$tool" "$PACKETS" "$BYTES" "$MBPS" "$DURATION"
                    fi
                done
            done
            ;;
                
        "mbps")
            echo "Mbps模式对比:"
            echo "--------------------------------------------------------------------------------------------------------------------"
            printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "目标Mbps" "工具" "实际发送" "字节数" "实际Mbps" "耗旹(秒)"
            echo "--------------------------------------------------------------------------------------------------------------------"
                    
            for mbps in "${MBPS_RATES[@]}"; do
                for tool in "packet-replay-cli" "tcpreplay"; do
                    local output_file="${RESULTS_TMP}-${tool}-mbps-${mbps}_Mbps"
                    if [[ -f "$output_file" ]]; then
                        parse_stats "$output_file" "$tool"
                        printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "$mbps" "$tool" "$PACKETS" "$BYTES" "$MBPS" "$DURATION"
                    fi
                done
            done
            ;;
        
        "topspeed")
            echo "最高速度模式对比:"
            echo "--------------------------------------------------------------------------------------------------------------------"
            printf "%-20s | %-15s | %-15s | %-15s | %-10s\n" "工具" "数据包数" "字节数" "速率(Mbps)" "耗时(秒)"
            echo "--------------------------------------------------------------------------------------------------------------------"
            
            for tool in "packet-replay-cli" "tcpreplay"; do
                local output_file="${RESULTS_TMP}-${tool}-topspeed-topspeed"
                if [[ -f "$output_file" ]]; then
                    parse_stats "$output_file" "$tool"
                    printf "%-20s | %-15s | %-15s | %-15s | %-10s\n" "$tool" "$PACKETS" "$BYTES" "$MBPS" "$DURATION"
                fi
            done
            ;;
        
        "all")
            # 显示所有模式的摘要
            echo "所有测试模式摘要:"
            echo ""
            
            echo "【倍速模式】"
            echo "--------------------------------------------------------------------------------------------------------------------"
            printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "倍速" "工具" "数据包数" "字节数" "速率(Mbps)" "耗时(秒)"
            echo "--------------------------------------------------------------------------------------------------------------------"
            
            for speed in "${SPEED_MULTIPLIERS[@]}"; do
                for tool in "packet-replay-cli" "tcpreplay"; do
                    local output_file="${RESULTS_TMP}-${tool}-multiplier-x${speed}"
                    if [[ -f "$output_file" ]]; then
                        parse_stats "$output_file" "$tool"
                        printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "x${speed}" "$tool" "$PACKETS" "$BYTES" "$MBPS" "$DURATION"
                    fi
                done
            done
            echo ""
            
            echo "【PPS模式】"
            echo "--------------------------------------------------------------------------------------------------------------------"
            printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "目标PPS" "工具" "数据包数" "字节数" "速率(Mbps)" "耗时(秒)"
            echo "--------------------------------------------------------------------------------------------------------------------"
            
            for pps in "${PPS_RATES[@]}"; do
                for tool in "packet-replay-cli" "tcpreplay"; do
                    local output_file="${RESULTS_TMP}-${tool}-pps-${pps}_pps"
                    if [[ -f "$output_file" ]]; then
                        parse_stats "$output_file" "$tool"
                        printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "$pps" "$tool" "$PACKETS" "$BYTES" "$MBPS" "$DURATION"
                    fi
                done
            done
            echo ""
            
            echo "【Mbps模式】"
            echo "--------------------------------------------------------------------------------------------------------------------"
            printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "目标Mbps" "工具" "数据包数" "字节数" "速率(Mbps)" "耗时(秒)"
            echo "--------------------------------------------------------------------------------------------------------------------"
            
            for mbps in "${MBPS_RATES[@]}"; do
                for tool in "packet-replay-cli" "tcpreplay"; do
                    local output_file="${RESULTS_TMP}-${tool}-mbps-${mbps}_Mbps"
                    if [[ -f "$output_file" ]]; then
                        parse_stats "$output_file" "$tool"
                        printf "%-15s | %-15s | %-15s | %-15s | %-15s | %-10s\n" "$mbps" "$tool" "$PACKETS" "$BYTES" "$MBPS" "$DURATION"
                    fi
                done
            done
            echo ""
            
            echo "【最高速度模式】"
            echo "--------------------------------------------------------------------------------------------------------------------"
            printf "%-20s | %-15s | %-15s | %-15s | %-10s\n" "工具" "数据包数" "字节数" "速率(Mbps)" "耗时(秒)"
            echo "--------------------------------------------------------------------------------------------------------------------"
            
            for tool in "packet-replay-cli" "tcpreplay"; do
                local output_file="${RESULTS_TMP}-${tool}-topspeed-topspeed"
                if [[ -f "$output_file" ]]; then
                    parse_stats "$output_file" "$tool"
                    printf "%-20s | %-15s | %-15s | %-15s | %-10s\n" "$tool" "$PACKETS" "$BYTES" "$MBPS" "$DURATION"
                fi
            done
            ;;
    esac
    
    echo ""
    echo "========================================================================================================"
    echo ""
}

# 显示结果对比
parse_and_show_results

# 清理临时文件
rm -f "${RESULTS_FILE}"* 2>/dev/null
