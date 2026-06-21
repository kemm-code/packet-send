# Network Packet Replayer

A tool for replaying network packets from pcap files, featuring Desktop, Server (Web UI), and CLI versions.

## Features

- Supports replaying pcap, pcapng, and cap format packet files
- Multiple replay modes: multiplier, packets/second, bandwidth rate, top speed
- Multi-NIC selection
- File and folder selection support
- CLI version for terminal use
- Web interface (Server version)
- Cross-platform (Windows, macOS, Linux)

## System Requirements

- Go 1.25.0 or later
- Node.js 16.0 or later (for frontend build)
- Wails 2.11.0 or later (for Desktop version build)
- **Windows**: Npcap 1.84 or later (tested with version 1.84 on Windows 11)
- **Linux**: libpcap library required
- **macOS**: libpcap is bundled with the system

## Runtime Permissions

This tool requires administrator/root privileges to bind network interfaces and send packets:

- **Windows**: Right-click the executable and select "Run as administrator"
- **Linux**: Use `sudo`, e.g. `sudo ./packet-replay-cli`
- **macOS**: Use `sudo`, e.g. `sudo ./packet-replay-cli` or enter the admin password in the Desktop version

## Installation

### Clone the Repository

```bash
git clone <repository-url>
cd packet-send
```

### Install Dependencies

```bash
# Install frontend dependencies
cd frontend
npm install
cd ..

# Install Go dependencies
go mod tidy
```

## Platform Support

- **Linux**: Server version and CLI version
- **Windows**: Desktop version, Server version and CLI version
- **macOS**: Desktop version, Server version and CLI version

## Building

### Windows and macOS Build

Run the following commands on macOS to build executables for Windows and macOS:

#### Build Desktop Version

```bash
# Build Windows Desktop version
./build.sh --os windows --arch amd64 --type desktop

# Build macOS Desktop version
./build.sh --os darwin --arch amd64 --type desktop
```

#### Build Server Version

```bash
# Build Windows Server version
./build.sh --os windows --arch amd64 --type http

# Build macOS Server version
./build.sh --os darwin --arch amd64 --type http
```

#### Build CLI Version

```bash
# Build Windows CLI version
./build-cli.sh --os windows --arch amd64

# Build macOS CLI version
./build-cli.sh --os darwin --arch amd64
```

#### Build All Windows and macOS Versions

```bash
# Build all Desktop and Server versions for Windows and macOS
# Without specifying os, arch, or type, it defaults to:
# - Windows amd64 Desktop and Server
# - macOS amd64 Desktop and Server
./build.sh

# Build all Windows and macOS Server versions only
./build.sh --type http

# Build all Windows and macOS CLI versions
# Without specifying os or arch, it defaults to:
# - Windows amd64 CLI
# - macOS amd64 CLI
./build-cli.sh
```

### Linux Build

#### Build Linux Server Version

```bash
# Build Linux Server version
./build-linux.sh

# Build for specific architectures
./build-linux.sh --os linux --arch amd64
./build-linux.sh --os linux --arch arm64
```

#### Build Linux CLI Version

```bash
# Build Linux CLI version
./build-cli-linux.sh

# Build for specific architectures
./build-cli-linux.sh --os linux --arch amd64
./build-cli-linux.sh --os linux --arch arm64
```

## Build Scripts Overview

- **build.sh**: Builds Windows and macOS executables
  - Supports `--os`, `--arch`, `--type` parameters
  - Defaults to Windows amd64 and macOS amd64 for both Desktop and Server versions

- **build-cli.sh**: Builds Windows and macOS CLI tools
  - Supports `--os`, `--arch` parameters
  - Defaults to Windows amd64 and macOS amd64 CLI versions

- **build-linux.sh**: Linux Server version build script
  - Supports amd64 and arm64 architectures
  - Requires the corresponding cross-compilation toolchain

- **build-cli-linux.sh**: Linux CLI version build script
  - Supports amd64 and arm64 architectures
  - Requires the corresponding cross-compilation toolchain

## Executable Output Paths

Built executables are located under the `bin` directory:

```
bin/
├── linux/
│   ├── amd64/
│   │   ├── packet-replay-http      # Linux Server version
│   │   └── packet-replay-cli       # Linux CLI version
│   └── arm64/
│       ├── packet-replay-http      # Linux ARM64 Server version
│       └── packet-replay-cli       # Linux ARM64 CLI version
├── windows/
│   └── amd64/
│       ├── packet-replay.exe       # Windows Desktop version
│       ├── packet-replay-http.exe  # Windows Server version
│       └── packet-replay-cli.exe   # Windows CLI version
└── darwin/
    └── amd64/
        ├── packet-replay.app       # macOS Desktop version
        ├── packet-replay-http      # macOS Server version
        └── packet-replay-cli       # macOS CLI version
```

## Usage

### Linux

#### Server Version

```bash
# Run with defaults (listens on localhost:8080)
./packet-replay-http

# Specify IP and port
./packet-replay-http -ip 0.0.0.0 -port 8080
```

**Steps**:

1. Run the built executable
2. Open your browser and visit `http://localhost:8080` (or the specified IP and port)
3. Select a network interface and add packet files
4. Configure replay parameters (mode, speed, etc.)
5. Click the "Start" button to begin replay

#### CLI Version

```bash
# Basic usage
./packet-replay-cli -i eth0 /path/to/pcap/file.pcap

# Specify replay mode
./packet-replay-cli -i eth0 -x 2.0 /path/to/pcap/file.pcap  # 2x multiplier
./packet-replay-cli -i eth0 -p 1000 /path/to/pcap/file.pcap  # 1000 packets/sec
./packet-replay-cli -i eth0 -M 10 /path/to/pcap/file.pcap    # 10Mbps
./packet-replay-cli -i eth0 -t /path/to/pcap/file.pcap        # Top speed

# Loop replay
./packet-replay-cli -i eth0 -l 3 /path/to/pcap/file.pcap      # Loop 3 times

# Replay multiple files
./packet-replay-cli -i eth0 file1.pcap file2.pcap file3.pcap

# Replay multiple folders
./packet-replay-cli -i eth0 /path/to/folder1 /path/to/folder2

# Mix files and folders
./packet-replay-cli -i eth0 file1.pcap /path/to/folder1

# List available network interfaces
./packet-replay-cli -L
```

### macOS

#### Desktop Version

1. Launch the `packet-replay.app` application
2. Select a network interface and add packet files in the UI
3. Configure replay parameters (mode, speed, etc.)
4. Click the "Start" button to begin replay

#### Server Version

```bash
# Run with defaults (listens on localhost:8080)
./packet-replay-http

# Specify IP and port
./packet-replay-http -ip 0.0.0.0 -port 8080
```

**Steps**:

1. Run the built executable
2. Open your browser and visit `http://localhost:8080` (or the specified IP and port)
3. Select a network interface and add packet files
4. Configure replay parameters (mode, speed, etc.)
5. Click the "Start" button to begin replay

#### CLI Version

```bash
# Basic usage
./packet-replay-cli -i en0 /path/to/pcap/file.pcap

# Specify replay mode
./packet-replay-cli -i en0 -x 2.0 /path/to/pcap/file.pcap  # 2x multiplier
./packet-replay-cli -i en0 -p 1000 /path/to/pcap/file.pcap  # 1000 packets/sec
./packet-replay-cli -i en0 -M 10 /path/to/pcap/file.pcap    # 10Mbps
./packet-replay-cli -i en0 -t /path/to/pcap/file.pcap        # Top speed

# Loop replay
./packet-replay-cli -i en0 -l 3 /path/to/pcap/file.pcap      # Loop 3 times

# Replay multiple files
./packet-replay-cli -i en0 file1.pcap file2.pcap file3.pcap

# Replay multiple folders
./packet-replay-cli -i en0 /path/to/folder1 /path/to/folder2

# Mix files and folders
./packet-replay-cli -i en0 file1.pcap /path/to/folder1

# List available network interfaces
./packet-replay-cli -L
```

### Windows

#### Desktop Version

1. Launch the `packet-replay.exe` executable
2. Select a network interface and add packet files in the UI
3. Configure replay parameters (mode, speed, etc.)
4. Click the "Start" button to begin replay

#### Server Version

```cmd
# Run with defaults (listens on localhost:8080)
packet-replay-http.exe

# Specify IP and port
packet-replay-http.exe -ip 0.0.0.0 -port 8080
```

**Steps**:

1. Run the built executable
2. Open your browser and visit `http://localhost:8080` (or the specified IP and port)
3. Select a network interface and add packet files
4. Configure replay parameters (mode, speed, etc.)
5. Click the "Start" button to begin replay

#### CLI Version

```cmd
# Basic usage
packet-replay-cli.exe -i Ethernet /path/to/pcap/file.pcap

# Specify replay mode
packet-replay-cli.exe -i Ethernet -x 2.0 /path/to/pcap/file.pcap  # 2x multiplier
packet-replay-cli.exe -i Ethernet -p 1000 /path/to/pcap/file.pcap  # 1000 packets/sec
packet-replay-cli.exe -i Ethernet -M 10 /path/to/pcap/file.pcap    # 10Mbps
packet-replay-cli.exe -i Ethernet -t /path/to/pcap/file.pcap        # Top speed

# Loop replay
packet-replay-cli.exe -i Ethernet -l 3 /path/to/pcap/file.pcap      # Loop 3 times

# Replay multiple files
packet-replay-cli.exe -i Ethernet file1.pcap file2.pcap file3.pcap

# Replay multiple folders
packet-replay-cli.exe -i Ethernet C:\path\to\folder1 C:\path\to\folder2

# Mix files and folders
packet-replay-cli.exe -i Ethernet file1.pcap C:\path\to\folder1

# List available network interfaces
packet-replay-cli.exe -L
```

### CLI Arguments

#### Server Version Arguments

```
Usage of packet-replay-http:
  -ip string
        Server listening IP address (default "localhost")
  -port int
        Server listening port (default 8080)
```

#### CLI Version Arguments

```
packet-replay-cli - Replay network traffic from pcap files
Version: 1.0.0
Usage:  packet-replay-cli [ -<flag> [<val>] | --<name>[{=| }<val>] ]... <pcap_file(s)> | <pcap_dir(s)>

Options:
  -i, --interface string   Network interface device
  -x, --multiplier float   Multiplier mode (default 1)
  -p, --pps int            Packets/second mode
  -M, --mbps float         Bandwidth rate mode (Mbps)
  -t, --topspeed           Top speed mode
  -l, --loop int           Loop count, 0 for infinite (default 1)
  -d, --loopdelay int      Delay between loops (ms)
  -L  --list-nics          List all available network interfaces
  -V, --version            Display version
      --stats int          Statistics print interval in seconds (0=disable, 1-10=interval) (default 1)
      --debug int          Debug level (0-5) (default 0)
      --truncate-mtu       Truncate packets exceeding MTU (default: do not truncate)
```

## Configuration

The Server and Desktop versions use `config.json` for configuration:

```json
{
  "network": {
    "mtu": 1600,
    "sender_type": "bpf"
  },
  "app": {
    "title": "Network Packet Replayer",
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

### Configuration Options

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| network.mtu | int | 1600 | Maximum Transmission Unit, in bytes |
| network.sender_type | string | platform-specific | Sender type: bpf, pcap, pf-packet. Defaults: Windows=pcap, Linux=pf-packet, macOS=bpf |
| app.title | string | "Network Packet Replayer" | Application window title |
| app.width | int | 1000 | Window width in pixels |
| app.height | int | 800 | Window height in pixels |
| app.log_level | string | "info" | Log level: debug, info, warn, error |
| http.ip | string | "localhost" | Server listening IP address |
| http.port | int | 8080 | Server listening port |
| http.file_system.root_directory | string | "." | Server file system root directory |

### Automatic Config File Creation

When `config.json` does not exist, the application will automatically create one with default settings, ensuring the first run works without manual setup.

Default configuration:
- Network: MTU 1600, sender type auto-selected by platform (Windows: pcap, Linux: pf-packet, macOS: bpf)
- App: Title "Network Packet Replayer", window size 1000x800, log level info
- HTTP: Listens on localhost:8080, file system root is the current directory

## Dependency Management

The project uses Go modules for dependency management. Regular updates improve security and stability.

### Updating Dependencies

```bash
# Use the provided script to update dependencies
chmod +x update-dependencies.sh
./update-dependencies.sh
```

The script will:

1. Check for updatable dependencies
2. Update all dependencies
3. Check dependency security
4. Clean up dependencies
5. Verify the build

## Security Notes

1. The Server version allows all cross-origin requests by default; configure stricter CORS policies for production
2. The Server version uses the current directory as the file system root by default; set a more restrictive root for production
3. Regularly update dependencies to fix security vulnerabilities
4. Add user authentication and authorization when deploying on public networks

### Security Audit Report

See [security-audit.md](security-audit.md) for a detailed security audit report.

## Troubleshooting

### Build Failures

- Ensure the correct versions of Go and Node.js are installed
- Ensure Wails is properly installed (Desktop version)
- Check network connectivity

### Runtime Failures

- Verify the network interface exists
- Verify packet files exist and are in the correct format
- Check if the port is already in use (Server version)
- **Empty network interface list**: libpcap (Linux/macOS) or npcap (Windows) may not be properly installed, or the program was not run with administrator/root privileges

## Acknowledgments

- **tcpreplay**: Inspired by its core concepts and implementation of network packet replay
- **Wails**: Used to build the Desktop version
- **Go**: Core functionality developed in Go
- **Gin**: Used for Web API routing in the Server version
- **Vue.js**: Frontend UI built with Vue.js
- **Element Plus**: UI component library for the frontend

## License

[MIT License](LICENSE)
