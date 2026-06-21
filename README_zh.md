# 网络数据包播放器

一个用于回放网络数据包的工具，支持桌面版、服务器版和命令行版。

## 功能特性

- 支持回放 pcap、pcapng 和 cap 格式的数据包文件
- 支持多种回放模式：倍速、数据包/秒、带宽速率、最高速度
- 支持多网卡选择
- 支持文件和文件夹选择
- 支持命令行版本，可在终端直接运行
- 提供 Web 界面（服务器版）
- 跨平台支持（Windows、macOS、Linux）

## 系统要求

- Go 1.25.0 或更高版本
- Node.js 16.0 或更高版本（前端构建）
- Wails 2.11.0 或更高版本（桌面版构建）
- **Windows 系统**：需要安装 Npcap 1.84 或更高版本（测试版本：1.84，测试操作系统：Windows 11）
- **Linux 系统**：需要安装 libpcap 库
- **macOS 系统**：系统自带 libpcap 库

## 运行权限

由于工具需要绑定网卡并发送网络数据包，因此需要以管理员权限运行：

- **Windows 系统**：右键点击可执行文件，选择「以管理员身份运行」
- **Linux 系统**：使用 `sudo` 命令运行，如 `sudo ./packet-replay-cli`
- **macOS 系统**：使用 `sudo` 命令运行，如 `sudo ./packet-replay-cli` 或在桌面版中输入管理员密码

## 安装

### 克隆项目

```bash
git clone <项目地址>
cd packet-send
```

### 安装依赖

```bash
# 安装前端依赖
cd frontend
npm install
cd ..

# 安装 Go 依赖
go mod tidy
```

## 平台支持

- **Linux**：支持服务器版本和命令行版本
- **Windows**：支持桌面版本、服务器版本和命令行版本
- **macOS**：支持桌面版本、服务器版本和命令行版本

## 构建

### Windows 和 macOS 平台构建

在 macOS 上执行以下命令来构建 Windows 和 macOS 平台的可执行文件：

#### 构建桌面版

```bash
# 构建 Windows 桌面版
./build.sh --os windows --arch amd64 --type desktop

# 构建 macOS 桌面版
./build.sh --os darwin --arch amd64 --type desktop
```

#### 构建服务器版

```bash
# 构建 Windows 服务器版
./build.sh --os windows --arch amd64 --type http

# 构建 macOS 服务器版
./build.sh --os darwin --arch amd64 --type http
```

#### 构建命令行版

```bash
# 构建 Windows 命令行版
./build-cli.sh --os windows --arch amd64

# 构建 macOS 命令行版
./build-cli.sh --os darwin --arch amd64
```

#### 构建所有 Windows 和 macOS 版本

在 macOS 上执行以下命令来构建所有 Windows 和 macOS 平台的可执行文件：

```bash
# 构建所有 Windows 和 macOS 版本的桌面版和服务器版
# 不指定 os、arch、type 时，默认编译：
# - Windows amd64 桌面版和服务器版
# - macOS amd64 桌面版和服务器版
./build.sh

# 构建所有 Windows 和 macOS 版本的服务器版
./build.sh --type http

# 构建所有 Windows 和 macOS 版本的命令行版
# 不指定 os、arch 时，默认编译：
# - Windows amd64 命令行版
# - macOS amd64 命令行版
./build-cli.sh
```

### Linux 平台构建

#### 构建 Linux 服务器版

```bash
# 构建 Linux 平台的服务器版
./build-linux.sh

# 构建特定架构的 Linux 服务器版
./build-linux.sh --os linux --arch amd64
./build-linux.sh --os linux --arch arm64
```

#### 构建 Linux 命令行版

```bash
# 构建 Linux 平台的命令行版
./build-cli-linux.sh

# 构建特定架构的 Linux 命令行版
./build-cli-linux.sh --os linux --arch amd64
./build-cli-linux.sh --os linux --arch arm64
```

## 构建脚本说明

- **build.sh**：用于编译 Windows 和 macOS 版本的可执行文件
  - 支持指定 --os、--arch、--type 参数
  - 不指定参数时，默认编译 Windows amd64 和 macOS amd64 的桌面版本和服务器版本

- **build-cli.sh**：用于编译 Windows 和 macOS 版本的命令行工具
  - 支持指定 --os、--arch 参数
  - 不指定参数时，默认编译 Windows amd64 和 macOS amd64 的命令行版

- **build-linux.sh**：Linux 下的服务器版构建脚本
  - 支持 amd64 和 arm64 架构
  - 需要配套交叉编译工具链

- **build-cli-linux.sh**：Linux 下的命令行版构建脚本
  - 支持 amd64 和 arm64 架构
  - 需要配套交叉编译工具链

## 可执行程序路径

构建生成的可执行程序位于 `bin` 目录下，具体路径如下：

```
bin/
├── linux/
│   ├── amd64/
│   │   ├── packet-replay-http      # Linux 服务器版
│   │   └── packet-replay-cli       # Linux 命令行版
│   └── arm64/
│       ├── packet-replay-http      # Linux ARM64 服务器版
│       └── packet-replay-cli       # Linux ARM64 命令行版
├── windows/
│   └── amd64/
│       ├── packet-replay.exe       # Windows 桌面版
│       ├── packet-replay-http.exe  # Windows 服务器版
│       └── packet-replay-cli.exe   # Windows 命令行版
└── darwin/
    └── amd64/
        ├── packet-replay.app       # macOS 桌面版
        ├── packet-replay-http      # macOS 服务器版
        └── packet-replay-cli       # macOS 命令行版
```

## 使用

### Linux 平台

#### 服务器版

```bash
# 默认运行（监听 localhost:8080）
./packet-replay-http

# 指定 IP 和端口运行
./packet-replay-http -ip 0.0.0.0 -port 8080
```

**使用步骤**：

1. 运行构建生成的可执行文件
2. 打开浏览器访问 `http://localhost:8080`（或指定的 IP 和端口）
3. 在 Web 界面中选择网卡、添加数据包文件
4. 配置回放参数（模式、速度等）
5. 点击「开始发送」按钮开始回放

#### 命令行版

```bash
# 基本用法
./packet-replay-cli -i eth0 /path/to/pcap/file.pcap

# 指定回放模式
./packet-replay-cli -i eth0 -x 2.0 /path/to/pcap/file.pcap  # 2倍速
./packet-replay-cli -i eth0 -p 1000 /path/to/pcap/file.pcap  # 1000数据包/秒
./packet-replay-cli -i eth0 -M 10 /path/to/pcap/file.pcap    # 10Mbps
./packet-replay-cli -i eth0 -t /path/to/pcap/file.pcap        # 最大速度

# 循环回放
./packet-replay-cli -i eth0 -l 3 /path/to/pcap/file.pcap      # 循环3次

# 同时回放多个文件
./packet-replay-cli -i eth0 file1.pcap file2.pcap file3.pcap

# 同时回放多个文件夹
./packet-replay-cli -i eth0 /path/to/folder1 /path/to/folder2

# 混合回放文件和文件夹
./packet-replay-cli -i eth0 file1.pcap /path/to/folder1

# 列出可用网卡
./packet-replay-cli -L
```

### macOS 平台

#### 桌面版

1. 运行构建生成的 `packet-replay.app` 应用
2. 在界面中选择网卡、添加数据包文件
3. 配置回放参数（模式、速度等）
4. 点击「开始发送」按钮开始回放

#### 服务器版

```bash
# 默认运行（监听 localhost:8080）
./packet-replay-http

# 指定 IP 和端口运行
./packet-replay-http -ip 0.0.0.0 -port 8080
```

**使用步骤**：

1. 运行构建生成的可执行文件
2. 打开浏览器访问 `http://localhost:8080`（或指定的 IP 和端口）
3. 在 Web 界面中选择网卡、添加数据包文件
4. 配置回放参数（模式、速度等）
5. 点击「开始发送」按钮开始回放

#### 命令行版

```bash
# 基本用法
./packet-replay-cli -i en0 /path/to/pcap/file.pcap

# 指定回放模式
./packet-replay-cli -i en0 -x 2.0 /path/to/pcap/file.pcap  # 2倍速
./packet-replay-cli -i en0 -p 1000 /path/to/pcap/file.pcap  # 1000数据包/秒
./packet-replay-cli -i en0 -M 10 /path/to/pcap/file.pcap    # 10Mbps
./packet-replay-cli -i en0 -t /path/to/pcap/file.pcap        # 最大速度

# 循环回放
./packet-replay-cli -i en0 -l 3 /path/to/pcap/file.pcap      # 循环3次

# 同时回放多个文件
./packet-replay-cli -i en0 file1.pcap file2.pcap file3.pcap

# 同时回放多个文件夹
./packet-replay-cli -i en0 /path/to/folder1 /path/to/folder2

# 混合回放文件和文件夹
./packet-replay-cli -i en0 file1.pcap /path/to/folder1

# 列出可用网卡
./packet-replay-cli -L
```

### Windows 平台

#### 桌面版

1. 运行构建生成的 `packet-replay.exe` 可执行文件
2. 在界面中选择网卡、添加数据包文件
3. 配置回放参数（模式、速度等）
4. 点击「开始发送」按钮开始回放

#### 服务器版

```cmd
# 默认运行（监听 localhost:8080）
packet-replay-http.exe

# 指定 IP 和端口运行
packet-replay-http.exe -ip 0.0.0.0 -port 8080
```

**使用步骤**：

1. 运行构建生成的可执行文件
2. 打开浏览器访问 `http://localhost:8080`（或指定的 IP 和端口）
3. 在 Web 界面中选择网卡、添加数据包文件
4. 配置回放参数（模式、速度等）
5. 点击「开始发送」按钮开始回放

#### 命令行版

```cmd
# 基本用法
packet-replay-cli.exe -i Ethernet /path/to/pcap/file.pcap

# 指定回放模式
packet-replay-cli.exe -i Ethernet -x 2.0 /path/to/pcap/file.pcap  # 2倍速
packet-replay-cli.exe -i Ethernet -p 1000 /path/to/pcap/file.pcap  # 1000数据包/秒
packet-replay-cli.exe -i Ethernet -M 10 /path/to/pcap/file.pcap    # 10Mbps
packet-replay-cli.exe -i Ethernet -t /path/to/pcap/file.pcap        # 最大速度

# 循环回放
packet-replay-cli.exe -i Ethernet -l 3 /path/to/pcap/file.pcap      # 循环3次

# 同时回放多个文件
packet-replay-cli.exe -i Ethernet file1.pcap file2.pcap file3.pcap

# 同时回放多个文件夹
packet-replay-cli.exe -i Ethernet C:\path\to\folder1 C:\path\to\folder2

# 混合回放文件和文件夹
packet-replay-cli.exe -i Ethernet file1.pcap C:\path\to\folder1

# 列出可用网卡
packet-replay-cli.exe -L
```

### 命令行参数

#### 服务器版参数

```
Usage of packet-replay-http:
  -ip string
        服务器监听 IP 地址 (default "localhost")
  -port int
        服务器监听端口 (default 8080)
```

#### 命令行版参数

```
packet-replay-cli - 从 pcap文件中的网络流量重放
Version: 1.0.0
Usage:  packet-replay-cli [ -<flag> [<val>] | --<name>[{=| }<val>] ]... <pcap_file(s)> | <pcap_dir(s)>

Options:
  -i, --interface string   网卡设备
  -x, --multiplier float   倍速模式 (default 1)
  -p, --pps int            数据包/秒模式
  -M, --mbps float         带宽速率模式 (Mbps)
  -t, --topspeed           最大速度模式
  -l, --loop int           循环次数，0表示无限循环 (default 1)
  -d, --loopdelay int      循环之间的延迟 (ms)
  -L  --list-nics          列出所有可用的网卡设备
  -V, --version            显示版本号
      --stats int    打印统计信息的延时秒数 (0=不打印, 1-10=打印间隔) (default 1)
      --debug int          调试级别 (0-5) (default 0)
      --truncate-mtu       数据包超过MTU时截断发送 (默认不截断)
```

## 配置

服务器版和桌面版的配置文件为 `config.json`，可以配置以下参数：

```json
{
  "network": {
    "mtu": 1600,
    "sender_type": "bpf"
  },
  "app": {
    "title": "网络数据包播放器",
    "width": 1000,
    "height": 800,
    "log_level": "info"
  },
  "http": {
    "ip": "localhost",
    "port": 8080,
    "file_system": {
      "root_directory": "."
    }
  }
}
```

### 配置项说明

| 配置项 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| network.mtu | int | 1600 | 最大传输单元，单位为字节 |
| network.sender_type | string | 平台相关 | 发送器类型，可选值: bpf, pcap, pf-packet。Windows默认pcap，Linux默认pf-packet，macOS默认bpf |
| app.title | string | "网络数据包播放器" | 应用程序标题 |
| app.width | int | 1000 | 窗口宽度，单位为像素 |
| app.height | int | 800 | 窗口高度，单位为像素 |
| app.log_level | string | "info" | 日志级别，可选值: debug, info, warn, error |
| http.ip | string | "localhost" | 服务器监听 IP 地址 |
| http.port | int | 8080 | 服务器监听端口 |
| http.file_system.root_directory | string | "." | 服务器文件系统根目录 |

### 配置文件自动创建

当 `config.json` 文件不存在时，应用程序会自动创建一个包含默认配置的 `config.json` 文件。这样可以确保应用程序在首次运行时能够正常启动，无需手动创建配置文件。

默认配置包括：
- 网络配置：MTU为1600，发送器类型根据平台自动选择（Windows: pcap，Linux: pf-packet，macOS: bpf）
- 应用配置：标题为"网络数据包播放器"，窗口大小为1000x800，日志级别为info
- HTTP配置：监听localhost:8080，文件系统根目录为当前目录

## 依赖管理

项目使用 Go 模块进行依赖管理。定期更新依赖可以提高安全性和稳定性。

### 更新依赖

```bash
# 使用提供的脚本更新依赖
chmod +x update-dependencies.sh
./update-dependencies.sh
```

脚本会：

1. 检查可更新的依赖
2. 更新所有依赖
3. 检查依赖安全性
4. 清理依赖
5. 验证构建

## 安全注意事项

1. 服务器版默认允许所有跨域请求，生产环境中应配置更严格的 CORS 策略
2. 服务器版默认使用当前目录作为文件系统根目录，生产环境中应设置更严格的根目录
3. 定期更新依赖以修复安全漏洞
4. 部署在公网时应添加用户认证和授权机制

### 安全审计报告

详细的安全审计报告请查看 [security-audit.md](security-audit.md) 文件。

## 故障排除

### 构建失败

- 确保安装了正确版本的 Go 和 Node.js
- 确保 Wails 已正确安装（桌面版）
- 检查网络连接是否正常

### 运行失败

- 检查网卡是否存在
- 检查数据包文件是否存在且格式正确
- 检查端口是否被占用（服务器版）
- **网卡列表为空**：可能是 libpcap（Linux/macOS）或 npcap（Windows）没有正确安装，或者没有使用管理员权限运行程序

## 鸣谢

- **tcpreplay**：参考了其网络数据包回放的核心概念和实现思路
- **Wails**：使用其框架构建桌面版应用
- **Go**：使用 Go 语言开发核心功能
- **Gin**：使用 Gin 框架构建服务器版的 Web 接口
- **Vue.js**：使用 Vue.js 构建前端界面
- **Element Plus**：使用 Element Plus 组件库美化前端界面

## 许可证

[MIT License](LICENSE)
