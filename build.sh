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
# 格式: "平台:架构:构建类型1,构建类型2,..."
SUPPORTED_PLATFORM_ARCHS=("windows:amd64:desktop,http" "darwin:amd64:desktop,http")

# 默认构建当前平台，可以通过参数指定目标平台
TARGET_OS=""
TARGET_ARCH=""
BUILD_TYPE=""  # 默认为空，表示构建所有支持的类型，可选值：desktop, http, 空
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
        --type)
            BUILD_TYPE="$2"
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
            echo "  --os <系统>     目标操作系统 (linux, windows, darwin)"
            echo "  --arch <架构>   目标架构 (amd64, arm64)"
            echo "  --type <类型>   构建类型 (desktop, http)"
            echo "  --mode <模式>   构建模式 (debug, release)"
            echo "  --clean         清理构建中间目录"
            echo "  -h, --help      显示帮助信息"
            echo ""
            echo "示例:"
            echo "  $0 --os linux --arch amd64                  # 构建 Linux amd64 服务版本"
            echo "  $0 --os windows --arch amd64 --type desktop # 构建 Windows amd64 桌面版本"
            echo "  $0 --os darwin --arch arm64 --type http     # 构建 macOS arm64 服务版本"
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
    rm -rf build/bin build/darwin build/windows build/linux
    rm -rf frontend/dist
    rm -rf bin/*
    info "已清理：build/, frontend/dist/, bin/"
    exit 0
fi

# 定义目标列表（格式：平台:架构:构建类型）
TARGETS=()

# 记录构建结果
BUILD_RESULTS=()

# 检查是否指定了平台
if [ -n "$TARGET_OS" ]; then
    # 只构建指定操作系统的版本
    valid=false
    for supported in "${SUPPORTED_PLATFORM_ARCHS[@]}"; do
        plat=$(echo "$supported" | cut -d: -f1)
        if [ "$plat" = "$TARGET_OS" ]; then
            valid=true
            arch=$(echo "$supported" | cut -d: -f2)
            # 如果指定了架构，则只构建指定架构的版本
            if [ -n "$TARGET_ARCH" ] && [ "$arch" != "$TARGET_ARCH" ]; then
                continue
            fi
            # 获取支持的构建类型
            types=$(echo "$supported" | cut -d: -f3)
            # 解析构建类型
            IFS="," read -ra build_types <<< "$types"
            for type in "${build_types[@]}"; do
                # 如果指定了构建类型，则只添加指定的类型
                if [ -z "$BUILD_TYPE" ] || [ "$BUILD_TYPE" = "$type" ]; then
                    TARGETS+=("$TARGET_OS:$arch:$type")
                fi
            done
        fi
    done
    if [ "$valid" = false ]; then
        error "不支持的操作系统：$TARGET_OS"
    fi
else
    # 未指定平台，构建所有支持的平台和架构
    for supported in "${SUPPORTED_PLATFORM_ARCHS[@]}"; do
        plat=$(echo "$supported" | cut -d: -f1)
        arch=$(echo "$supported" | cut -d: -f2)
        # 获取支持的构建类型
        types=$(echo "$supported" | cut -d: -f3)
        # 解析构建类型
        IFS="," read -ra build_types <<< "$types"
        for type in "${build_types[@]}"; do
            # 如果指定了构建类型，则只添加指定的类型
            if [ -z "$BUILD_TYPE" ] || [ "$BUILD_TYPE" = "$type" ]; then
                TARGETS+=("$plat:$arch:$type")
            fi
        done
    done
fi

# 检查构建类型是否合法
if [ -n "$BUILD_TYPE" ] && [ "$BUILD_TYPE" != "desktop" ] && [ "$BUILD_TYPE" != "http" ]; then
    error "不支持的构建类型：$BUILD_TYPE\n - 合法的构建类型：desktop, http"
fi

# 检查必要的工具是否安装
check_dependencies() {
    info "检查构建依赖..."
    
    if ! command -v go &> /dev/null; then
        error "Go 编译器未安装，请先安装 Go"
    fi

    info "Go 版本: $(go version)"

    if [ "$VITE_BUILD_TYPE" = "desktop" ]; then
        if ! command -v wails &> /dev/null; then
            error "Wails 未安装，请运行: go install github.com/wailsapp/wails/v2/cmd/wails@latest"
        fi
    fi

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
    npm run build
    cd ..
}

# 构建应用
build_app() {
    local platform=$1
    local arch=$2
    local build_type=$3
    
    info "构建 $platform/$arch $build_type 版本..."
    
    # 构建目录
    mkdir -p build/bin
    
    if [ "$build_type" = "http" ]; then
        # 构建服务版本
        output_name="packet-replay-http"
        if [ "$platform" = "windows" ]; then
            output_name="packet-replay-http.exe"
        fi
        
        # 设置编译环境变量
        export GOOS="$platform"
        export GOARCH="$arch"
        export CGO_ENABLED=1
        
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
            info "网络数据包播放服务($platform/$arch)已构建到：$output_dir/$output_name"
            # 记录构建结果
            BUILD_RESULTS+=($platform:$arch:$build_type:成功:$output_dir/$output_name)
        else
            error "网络数据包播放服务($platform/$arch)构建失败"
        fi
    elif [ "$build_type" = "desktop" ]; then
        # 构建桌面版本
        local WAILS_FLAGS=""
        if [ "$BUILD_MODE" = "debug" ]; then
            WAILS_FLAGS="--debug"
        fi

        if [ "$platform" = "windows" ]; then
            wails build $WAILS_FLAGS -platform windows/$arch
        elif [ "$platform" = "darwin" ]; then
            wails build $WAILS_FLAGS -platform darwin/$arch
        else
            error "桌面版本不支持 $platform 平台"
        fi
        
        # 复制构建结果
        output_dir="bin/$platform/$arch"
        mkdir -p "$output_dir"
        
        if [ "$platform" = "darwin" ]; then
            if [ -d "build/bin/packet-replay.app" ]; then
                rm -rf "$output_dir/packet-replay.app"
                cp -r build/bin/packet-replay.app "$output_dir/"
                info "网络数据包播放器($platform/$arch)已构建到：$output_dir/packet-replay.app"
                # 记录构建结果
                BUILD_RESULTS+=($platform:$arch:$build_type:成功:$output_dir/packet-replay.app)
            else
                error "网络数据包播放器($platform/$arch)构建失败"
            fi
        elif [ "$platform" = "windows" ]; then
            if [ -f "build/bin/packet-replay.exe" ]; then
                rm -rf "$output_dir/packet-replay.exe"
                cp build/bin/packet-replay.exe "$output_dir/"
                info "网络数据包播放器($platform/$arch)已构建到：$output_dir/packet-replay.exe"
                # 记录构建结果
                BUILD_RESULTS+=($platform:$arch:$build_type:成功:$output_dir/packet-replay.exe)
            else
                error "网络数据包播放器($platform/$arch)构建失败"
            fi
        fi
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
            desktop) build_type="桌面版" ;;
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
    
    # 构建所有目标
    for target in "${TARGETS[@]}"; do
        platform=$(echo "$target" | cut -d: -f1)
        arch=$(echo "$target" | cut -d: -f2)
        build_type=$(echo "$target" | cut -d: -f3)
        
        # 检查依赖
        check_dependencies
        
        # 构建前端
        export VITE_BUILD_TYPE="$build_type"
        build_frontend
        
        # 构建应用
        build_app "$platform" "$arch" "$build_type"
    done
    
    show_summary
    
    info "所有任务已完成！"
}

# 运行主函数
main "$@"
