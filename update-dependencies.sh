#!/bin/bash
# 更新依赖脚本
# 用于检查并更新项目依赖，确保依赖的安全性

set -e

# 定义颜色代码用于输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # 无颜色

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

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    error "Go 未安装，请先安装 Go"
fi

info "开始更新依赖..."

# 检查可更新的依赖
info "检查可更新的依赖..."
go list -m -u all > dependencies.txt
info "依赖检查完成，结果已保存到 dependencies.txt"

# 更新依赖
info "更新依赖..."
go get -u all
info "依赖更新完成"

# 检查依赖安全性
info "检查依赖安全性..."

# 检查 gosec 是否安装
if command -v gosec &> /dev/null; then
    info "使用 gosec 检查代码安全性..."
    gosec ./...
else
    warn "gosec 未安装，跳过代码安全性检查"
    warn "建议安装 gosec: go install github.com/securego/gosec/v2/cmd/gosec@latest"
fi

# 检查 nancy 是否安装
if command -v nancy &> /dev/null; then
    info "使用 nancy 检查依赖漏洞..."
    go list -m all | nancy sleuth
else
    warn "nancy 未安装，跳过依赖漏洞检查"
    warn "建议安装 nancy: go install github.com/sonatype-nexus-community/nancy@latest"
fi

# 清理依赖
info "清理依赖..."
go mod tidy
info "依赖清理完成"

# 验证构建
info "验证构建..."
go build -o /dev/null .
info "构建验证成功"

info "依赖更新和安全检查完成！"
info "请查看 dependencies.txt 文件了解依赖更新情况"
