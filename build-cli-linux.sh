#!/bin/bash
# packet-replay 多平台构建脚本
# 用法: ./build-cli.sh [平台] [架构]

set -e # 遇到错误立即退出

# 定义颜色代码用于输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # 无颜色

# 定义支持的平台和架构
# 格式: "平台:架构1,架构2,..."
SUPPORTED_PLATFORM_ARCHS=("linux:amd64,arm64")

# 定义输出目录
OUTPUT_DIR="bin"

# 输出信息函数
info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
    exit 1
}

# 解析命令行参数
TARGETS=()

# 记录构建结果
BUILD_RESULTS=()

# 构建模式，可选值：debug, release
BUILD_MODE="release"

# 解析命令行参数
while [[ $# -gt 0 ]]; do
    case $1 in
        --mode)
            BUILD_MODE="$2"
            shift 2
            ;;
        *)
            break
            ;;
    esac
done

if [ $# -gt 0 ]; then
    # 有位置参数，解析平台和架构
    if [ $# -eq 2 ]; then
        # 格式: ./build-cli.sh [--mode <mode>] <platform> <arch>
        PLATFORM=$1
        ARCH=$2
        TARGETS=("$PLATFORM:$ARCH")
    else
        echo "Usage: $0 [--mode <mode>] [platform arch]"
        echo "Example: $0 linux amd64"
        echo "Example: $0 --mode release linux amd64"
        echo "If no arguments provided, builds for all supported platforms and architectures."
        exit 1
    fi
else
    # 无位置参数，编译所有支持的平台和架构
    for PLATFORM_ARCH in "${SUPPORTED_PLATFORM_ARCHS[@]}"; do
        # 分离平台和架构列表
        PLATFORM=$(echo "$PLATFORM_ARCH" | cut -d: -f1)
        ARCHS=$(echo "$PLATFORM_ARCH" | cut -d: -f2)
        
        # 分割架构列表
        IFS="," read -ra ARCH_LIST <<< "$ARCHS"
        
        # 为每个架构添加目标
        for ARCH in "${ARCH_LIST[@]}"; do
            TARGETS+=("$PLATFORM:$ARCH")
        done
    done
fi

# 校验目标平台和架构
validate_target() {
    local target=$1
    local valid=false
    for supported in "${SUPPORTED_PLATFORM_ARCHS[@]}"; do
        if [[ "$target" == "$supported" ]]; then
            valid=true
            break
        fi
        # 检查是否是支持的平台下的有效架构
        local plat=$(echo "$supported" | cut -d: -f1)
        local archs=$(echo "$supported" | cut -d: -f2)
        if [[ "$(echo "$target" | cut -d: -f1)" == "$plat" ]]; then
            local arch=$(echo "$target" | cut -d: -f2)
            if [[ "$archs" == *"$arch"* ]]; then
                valid=true
                break
            fi
        fi
    done
    return $([ "$valid" == true ] && echo 0 || echo 1)
}

# 检查必要的工具是否安装
check_dependencies() {
    info "检查构建依赖..."
    
    if ! command -v go &> /dev/null; then
        error "Go 编译器未安装，请先安装 Go"
    fi

    info "Go 版本: $(go version)"
}

# 确保输出目录存在
create_dirs() {
    info "创建输出目录..."
    for TARGET in "${TARGETS[@]}"; do
        # 分离平台和架构
        PLATFORM=$(echo "$TARGET" | cut -d: -f1)
        ARCH=$(echo "$TARGET" | cut -d: -f2)
        
        # 创建平台和架构特定的输出目录
        PLATFORM_ARCH_DIR="$OUTPUT_DIR/$PLATFORM/$ARCH"
        mkdir -p "$PLATFORM_ARCH_DIR"
    done
}

# 执行编译
build_targets() {
    info "开始编译..."
    total=${#TARGETS[@]}
    count=0

    # 关键：禁用VCS stamping
    # 设置编译标志
    local BUILD_FLAGS="-buildvcs=false"
    if [ "$BUILD_MODE" = "release" ]; then
        BUILD_FLAGS="$BUILD_FLAGS -ldflags=-s -ldflags=-w -trimpath"
    fi
    
    for TARGET in "${TARGETS[@]}"; do
        count=$((count + 1))
        
        # 校验目标
        if ! validate_target "$TARGET"; then
            error "Invalid target $TARGET. Supported targets are: ${SUPPORTED_PLATFORM_ARCHS[*]}"
        fi
        
        # 分离平台和架构
        PLATFORM=$(echo "$TARGET" | cut -d: -f1)
        ARCH=$(echo "$TARGET" | cut -d: -f2)
        
        info "[$count/$total] 编译 $PLATFORM/$ARCH ..."
        
        # 创建平台和架构特定的输出目录
        PLATFORM_ARCH_DIR="$OUTPUT_DIR/$PLATFORM/$ARCH"
        
        # 设置编译环境变量
        case "$PLATFORM" in
            "windows")
                GOOS="windows"
                EXTENSION=".exe"
                ;;
            "linux")
                GOOS="linux"
                EXTENSION=""
                ;;
            "darwin")
                GOOS="darwin"
                EXTENSION=""
                ;;
            *)
                error "Unknown platform: $PLATFORM"
                ;;
        esac
        
        # 编译命令
        OUTPUT_NAME="packet-replay-cli"
        output_file="$PLATFORM_ARCH_DIR/${OUTPUT_NAME}${EXTENSION}"
        
        # 检查是否是当前平台和架构
        CURRENT_PLATFORM=$(uname -s | tr '[:upper:]' '[:lower:]')
        CURRENT_ARCH=$(uname -m)
        
        # 转换架构名称
        if [ "$CURRENT_ARCH" = "x86_64" ]; then
            CURRENT_ARCH="amd64"
        elif [ "$CURRENT_ARCH" = "arm64" ] || [ "$CURRENT_ARCH" = "aarch64" ]; then
            CURRENT_ARCH="arm64"
        fi
        
        # 必须启用 CGO 以支持 pcap
        export CGO_ENABLED=1
        export GOOS="$GOOS"
        export GOARCH="$ARCH"
        
        # 设置交叉编译器（根据架构调整）
        case ${GOARCH} in
            amd64)
                # 不需要特殊处理
                ;;
            arm64)
                # 尝试加载交叉编译工具链
                if [ -f "/opt/toolchains/env64.sh-gcc-5.3" ]; then
                    info "加载 arm64 交叉编译工具链..."
                    source /opt/toolchains/env64.sh-gcc-5.3
                    export CGO_CFLAGS=$CFLAGS
                    export CGO_LDFLAGS=$LDFLAGS
                else
                    warn "未找到 arm64 交叉编译工具链，可能会失败"
                fi
                ;;
            *)
                error "不支持的架构: ${GOARCH}"
                ;;
        esac
        
        # 执行编译
        if go build ${BUILD_FLAGS} -o "$output_file" ./cmd/cli; then
            info "  ✓ 编译成功: $output_file"
            
            # 显示文件大小
            if command -v du &> /dev/null; then
                size=$(du -h "$output_file" | cut -f1)
                info "  文件大小: $size"
            fi
            
            # 记录构建结果
            BUILD_RESULTS+=($PLATFORM:$ARCH:cli:成功:$output_file)
        else
            error "  ✗ 编译失败: $PLATFORM/$ARCH"
        fi
    done
}

# 显示构建摘要
show_summary() {
    info "构建完成！"
    # info "输出目录结构:"
    # tree "$OUTPUT_DIR" 2>/dev/null || find "$OUTPUT_DIR" | sed -e "s/[^-][^\/]*\// |/g" -e "s/|\([^ ]\)/|-\1/"
    
    echo ""
    info "构建结果汇总:"
    
    # 打印表头
    printf "%-10s %-8s %-10s %-8s %-50s\n" "操作系统" "架构" "版本类型" "状态" "输出路径"
    printf "%-10s %-8s %-10s %-8s %-50s\n" "----------" "--------" "----------" "--------" "--------------------------------------------------"
    
    # 打印构建结果
    for result in "${BUILD_RESULTS[@]}"; do
        IFS=":" read -ra parts <<< "$result"
        platform=${parts[0]}
        arch=${parts[1]}
        build_type=${parts[2]}
        status=${parts[3]}
        path=${parts[4]}
        
        # 转换平台名称为中文
        case $platform in
            windows) platform="Windows" ;;
            darwin) platform="macOS" ;;
            linux) platform="Linux" ;;
        esac
        
        # 转换版本类型为中文
        case $build_type in
            cli) build_type="命令行版" ;;
        esac
        
        printf "%-10s %-8s %-10s %-8s %-50s\n" "$platform" "$arch" "$build_type" "$status" "$path"
    done
    
    echo ""
    info "可用二进制文件:"
    find "$OUTPUT_DIR" -type f -name "packet-replay-cli*" | while read file; do
        size=$(du -h "$file" 2>/dev/null | cut -f1 || echo "未知")
        echo "  - $file ($size)"
    done
}

# 主函数
main() {
    info "packet-replay 跨平台构建脚本启动"
    
    check_dependencies
    create_dirs
    build_targets
    show_summary
    
    info "所有任务已完成！"
}

# 运行主函数
main "$@"
