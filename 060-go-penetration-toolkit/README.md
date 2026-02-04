# 🔓 Go Penetration Toolkit

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A penetration testing toolkit for security assessments.

## ⚠️ DISCLAIMER

**FOR EDUCATIONAL AND AUTHORIZED USE ONLY**

Always obtain proper authorization before testing any systems.

## ✨ Features

- 🔍 **Port Scan** - Network scanning
- 🐛 **Vuln Scan** - Vulnerability detection
- 🔐 **Password Audit** - Strength analysis
- 🔒 **SSL Analysis** - TLS/SSL checks
- 📊 **Reports** - Findings export
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-penetration-toolkit main.go
./go-penetration-toolkit
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/scan/ports` | Port scan |
| POST | `/api/scan/vulns` | Vuln scan |
| POST | `/api/scan/passwords` | Password audit |
| POST | `/api/scan/ssl` | SSL analysis |

## 📝 Usage

```bash
# Port scan
curl -X POST http://localhost:8080/api/scan/ports \
  -d '{"target":"192.168.1.1"}'
```

## 📄 License

MIT License
