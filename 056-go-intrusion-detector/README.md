# 🛡️ Go Intrusion Detector

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

An intrusion detection system with rule-based threat detection.

## ✨ Features

- 🔍 **Detection** - SQL injection, XSS
- 📋 **Rules** - Pattern matching
- 🚫 **Blacklist** - IP blocking
- 🔐 **Brute Force** - Prevention
- ⚠️ **Alerts** - Threat levels
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-intrusion-detector main.go
./go-intrusion-detector
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/events` | Recent events |
| POST | `/api/analyze` | Analyze request |
| GET | `/api/blacklist` | Blocked IPs |
| GET | `/api/rules` | Active rules |

## 📝 Usage

```bash
# Analyze request
curl -X POST http://localhost:8080/api/analyze \
  -d '{"source_ip":"1.2.3.4","path":"/search?q=<script>"}'
```

## 📄 License

MIT License
