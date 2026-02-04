# 🖥️ Go System Monitor

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Platform](https://img.shields.io/badge/Platform-Cross--Platform-blue?style=for-the-badge)

Real-time system monitoring tool with beautiful terminal UI displaying CPU, Memory, Disk, and Network statistics.

## ✨ Features

- 🔲 **CPU Monitoring** - Real-time CPU usage with model info and core count
- 💾 **Memory Monitoring** - Total, used, and free memory with percentage
- 📀 **Disk Monitoring** - Disk space usage statistics
- 🌐 **Network Monitoring** - Upload/download speeds and total data transferred
- 📊 **Visual Progress Bars** - Color-coded progress indicators
- 🔄 **Auto-Refresh** - Updates every second

## 🚀 Installation

```bash
cd 003-go-system-monitor
go mod tidy
go build -o go-system-monitor main.go
```

## 📖 Usage

```bash
./go-system-monitor
```

Press `Ctrl+C` to exit.

## 📸 Screenshot

```
╔══════════════════════════════════════════════════════════════╗
║               🖥️  GO SYSTEM MONITOR                          ║
╠══════════════════════════════════════════════════════════════╣
║  Host: DESKTOP-ABC123      Platform: Windows 11             ║
║  Uptime: 5d 12h 30m                                         ║
╠══════════════════════════════════════════════════════════════╣
║  🔲 CPU: Intel Core i7-12700K                               ║
║     Cores: 12  Usage: 45.2% █████████████░░░░░░░░░░░░░      ║
╠══════════════════════════════════════════════════════════════╣
║  💾 Memory:                                                  ║
║     Total: 32.0 GiB  Used: 18.5 GiB  Free: 13.5 GiB         ║
║     Usage: 57.8% ██████████████████░░░░░░░░░░               ║
╠══════════════════════════════════════════════════════════════╣
║  📀 Disk (C:):                                              ║
║     Total: 512 GiB   Used: 320 GiB   Free: 192 GiB          ║
║     Usage: 62.5% ███████████████████░░░░░░░░░               ║
╠══════════════════════════════════════════════════════════════╣
║  🌐 Network:                                                 ║
║     ↑ Sent: 1.2 MiB/s   Total: 15.3 GiB                    ║
║     ↓ Recv: 3.5 MiB/s   Total: 42.1 GiB                    ║
╚══════════════════════════════════════════════════════════════╝
```

## 🔧 Dependencies

- [gopsutil](https://github.com/shirou/gopsutil) - Cross-platform system information library

## 📄 License

MIT License
