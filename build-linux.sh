#!/bin/bash
# 网络数据包播放器多平台构建脚本
# 用法: ./build.sh [--os <平台>] [--arch <架构>] [--type <类型>] [--clean]

set -e # 遇到错误立即退出

# 定义颜色代码用于输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # 无颜色

# 定义支持的平台和架构
# 格式: "平台:架构1,架构2,..."
SUPPORTED_PLATFORM_ARCHS=("linux:amd64,arm64")

# 默认构建当前平台，可以通过参数指定目标平台
TARGET_OS=""
TARGET_ARCH=""
BUILD_TYPE="http"  # 默认构建 HTTP 服务版本
CLEAN_BUILD=false
BUILD_MODE="release"  # 构建模式，可选值：debug, release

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
while [[ $# -gt 0 ]]; do
    case $1 in
        --os)
            TARGET_OS="$2"
            shift 2
            ;;
        --arch)
            TARGET_ARCH="$2"
            shift 2
            ;;
        --clean)
            CLEAN_BUILD=true
            shift
            ;;
        --mode)
            BUILD_MODE="$2"
            shift 2
            ;;
        -h|--help)
            echo "用法：$0 [选项]"
            echo ""
            echo "选项:"
            echo "  --os <系统>     目标操作系统 (linux)"
            echo "  --arch <架构>   目标架构 (amd64, arm64)"
            echo "  --mode <模式>   构建模式 (debug, release)"
            echo "  --clean         清理构建中间目录"
            echo "  -h, --help      显示帮助信息"
            echo ""
            echo "示例:"
            echo "  $0 --os linux --arch amd64                  # 构建 Linux amd64 服务版本"
            echo "  $0 --mode release                          # 构建 release 版本"
            echo "  $0 --clean                                  # 清理构建中间目录"
            exit 0
            ;;
        *)
            echo "未知选项：$1"
            echo "使用 -h 或 --help 查看帮助"
            exit 1
            ;;
    esac
done

# 清理构建中间目录
if [ "$CLEAN_BUILD" = true ]; then
    info "=== 清理构建中间目录 ==="
    rm -rf build/bin build/linux
    rm -rf frontend/dist
    rm -rf bin/*
    info "已清理：build/, frontend/dist/, bin/"
    exit 0
fi

# 定义目标列表
TARGETS=()

# 记录构建结果
BUILD_RESULTS=()

# 检查是否指定了平台和架构
if [ -n "$TARGET_OS" ] && [ -n "$TARGET_ARCH" ]; then
    # 检查平台和架构是否支持
    valid=false
    for supported in "${SUPPORTED_PLATFORM_ARCHS[@]}"; do
        plat=$(echo "$supported" | cut -d: -f1)
        archs=$(echo "$supported" | cut -d: -f2)
        if [ "$plat" = "$TARGET_OS" ] && [[ "$archs" == *"$TARGET_ARCH"* ]]; then
            valid=true
            break
        fi
    done
    if [ "$valid" = false ]; then
        error "不支持的平台和架构组合：$TARGET_OS/$TARGET_ARCH"
    fi
    TARGETS+=("$TARGET_OS:$TARGET_ARCH")
else
    # 未指定平台和架构，构建所有支持的平台和架构
    for PLATFORM_ARCH in "${SUPPORTED_PLATFORM_ARCHS[@]}"; do
        # 分离平台和架构列表
        PLATFORM=$(echo "$PLATFORM_ARCH" | cut -d: -f1)
        ARCHS=$(echo "$PLATFORM_ARCH" | cut -d: -f2)
        
        # 分割架构列表
        IFS="," read -ra ARCH_LIST <<< "$ARCHS"
        
        # 为每个架构添加目标
        for ARCH in "${ARCH_LIST[@]}"; do
            TARGETS+=($PLATFORM:$ARCH)
        done
    done
fi

# 检查必要的工具是否安装
check_dependencies() {
    info "检查构建依赖..."
    
    if ! command -v go &> /dev/null; then
        error "Go 编译器未安装，请先安装 Go"
    fi

    info "Go 版本: $(go version)"

    if ! command -v npm &> /dev/null; then
        error "npm 未安装，请先安装 npm"
    fi
}

# 构建前端
build_frontend() {
    info "=== 构建前端 ==="
    cd frontend
    npm install
    # 传递构建类型给前端构建过程
    export VITE_BUILD_TYPE="$BUILD_TYPE"
    npm run build
    cd ..
}

# 构建应用
build_app() {
    local platform=$1
    local arch=$2
    
    info "构建 $platform/$arch HTTP 服务版本..."
    
    # 构建目录
    mkdir -p build/bin
    
    # 构建服务版本
    output_name="packet-replay-http"
    
    # 设置编译环境变量
    export GOOS="$platform"
    export GOARCH="$arch"
    export CGO_ENABLED=1
    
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
    
    # 设置编译标志
    local BUILD_FLAGS="-buildvcs=false"
    if [ "$BUILD_MODE" = "release" ]; then
        BUILD_FLAGS="$BUILD_FLAGS -ldflags=-s -ldflags=-w -trimpath"
    fi
    
    # 执行编译
    go build $BUILD_FLAGS -o build/bin/$output_name -tags=http .
    
    # 复制构建结果
    output_dir="bin/$platform/$arch"
    mkdir -p "$output_dir"
    if [ -f "build/bin/$output_name" ]; then
        rm -rf "$output_dir/$output_name"
        cp build/bin/$output_name "$output_dir/"
        # 压缩并复制前端代码到输出目录
        if [ -d "frontend/dist" ]; then
            info "压缩前端代码..."
            rm -f "$output_dir/dist.zip"
            cd frontend && zip -r "../$output_dir/dist.zip" dist && cd ..
            rm -rf "$output_dir/dist"
            info "前端代码已压缩到：$output_dir/dist.zip"
        fi
        info "网络数据包播放服务（$platform/$arch）已构建到：$output_dir/$output_name"
        # 记录构建结果
        BUILD_RESULTS+=($platform:$arch:http:成功:$output_dir/$output_name)
    else
        error "网络数据包播放服务（$platform/$arch）构建失败"
    fi
}

# 显示构建摘要
show_summary() {
    info "构建完成！"
    # info "输出目录结构:"
    # tree "bin" 2>/dev/null || find "bin" | sed -e "s/[^-][^\/]*\// |/g" -e "s/|\([^ ]\)/|-\1/"
    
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
            http) build_type="服务版" ;;
        esac
        
        printf "%-10s %-8s %-10s %-8s %-50s\n" "$platform" "$arch" "$build_type" "$status" "$path"
    done
    
    echo ""
    info "可用二进制文件:"
    find "bin" -type f -name "packet-replay-*" | while read file; do
        size=$(du -h "$file" 2>/dev/null | cut -f1 || echo "未知")
        echo "  - $file ($size)"
    done
}

# 主函数
main() {
    info "网络数据包播放器多平台构建脚本启动"
    
    check_dependencies
    build_frontend
    
    # 构建所有目标
    for target in "${TARGETS[@]}"; do
        platform=$(echo "$target" | cut -d: -f1)
        arch=$(echo "$target" | cut -d: -f2)
        build_app "$platform" "$arch"
    done
    
    show_summary
    
    info "所有任务已完成！"
}

# 运行主函数
main "$@"
