# 🔍 Go Port Scanner

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Security](https://img.shields.io/badge/Type-Security-red?style=for-the-badge)

A fast, concurrent TCP port scanner with service detection and banner grabbing.

## ✨ Features

- ⚡ **Concurrent Scanning** - Scan multiple ports simultaneously
- 🔍 **Service Detection** - Identifies common services
- 📡 **Banner Grabbing** - Captures service banners
- 🎯 **Flexible Targeting** - Range, common, or specific ports
- 🛡️ **Security Notes** - Highlights potential vulnerabilities

## 🚀 Installation

```bash
go build -o go-port-scanner main.go
```

## 📖 Usage

```bash
# Scan localhost (ports 1-1024)
./go-port-scanner -target localhost

# Scan full port range
./go-port-scanner -target 192.168.1.1 -start 1 -end 65535

# Scan only common ports
./go-port-scanner -target example.com -common

# Scan specific ports
./go-port-scanner -target 10.0.0.1 -ports 22,80,443,8080

# Increase concurrency
./go-port-scanner -target host -threads 500
```

## 🛠️ Options

| Flag | Default | Description |
|------|---------|-------------|
| `-target` | - | Target host (required) |
| `-start` | 1 | Start port number |
| `-end` | 1024 | End port number |
| `-timeout` | 500 | Connection timeout (ms) |
| `-threads` | 100 | Concurrent connections |
| `-common` | false | Scan common ports only |
| `-ports` | - | Specific ports to scan |

## 📝 Example Output

```
🔍 Go Port Scanner
════════════════════════════════════════════════════════════
🎯 Target: example.com (93.184.216.34)
🔍 Scanning 1024 ports on example.com

   ✅ Port 22 is OPEN (SSH)
      └── Banner: SSH-2.0-OpenSSH_8.4
   ✅ Port 80 is OPEN (HTTP)
   ✅ Port 443 is OPEN (HTTPS)

📊 Scan Results
════════════════════════════════════════════════════════════

🔓 Open Ports (3 found):
────────────────────────────────────────────────────────────
   PORT     SERVICE         BANNER
────────────────────────────────────────────────────────────
   22       SSH             SSH-2.0-OpenSSH_8.4
   80       HTTP            -
   443      HTTPS           -

🛡️  Security Notes:
   (No critical issues found)
```

## ⚠️ Legal Notice

Only scan systems you own or have explicit permission to test.

## 📄 License

MIT License
