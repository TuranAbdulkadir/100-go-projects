# 🖥️ Go Infra Monitor

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

An infrastructure monitoring system with resource tracking and alerting.

## ✨ Features

- 📊 **Resources** - Track servers/DBs/caches
- 📈 **Metrics** - CPU/Memory/Disk/Network
- 🔔 **Alerts** - Threshold-based
- 🏷️ **Tags** - Resource labeling
- 🌍 **Multi-region** - Region awareness
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-infra-monitor main.go
./go-infra-monitor
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/resources` | List resources |
| POST | `/api/resources` | Register |
| GET | `/api/alerts` | List alerts |
| PUT | `/api/alerts/:id/acknowledge` | Acknowledge |
| PUT | `/api/alerts/:id/resolve` | Resolve |

## 📝 Usage

```bash
# Register resource
curl -X POST http://localhost:8080/api/resources \
  -d '{"name":"web-server","type":"server","region":"us-east-1","provider":"aws"}'

# Get active alerts
curl "http://localhost:8080/api/alerts?status=active"
```

## 📄 License

MIT License
