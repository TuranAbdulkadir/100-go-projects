# ❤️ Go Health Checker

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A service health checker with HTTP, TCP, and Ping checks.

## ✨ Features

- 🌐 **HTTP Checks** - Status code validation
- 🔌 **TCP Checks** - Port connectivity
- 📡 **Ping Checks** - ICMP reachability
- ⏱️ **Response Time** - Latency tracking
- 📊 **History** - Check result history
- 🔔 **Auto Recovery**

## 🚀 Installation & Run

```bash
go build -o go-health-checker main.go
./go-health-checker
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/checks` | List all |
| POST | `/api/checks` | Add check |
| DELETE | `/api/checks/:id` | Remove |
| GET | `/api/history/:id` | History |
| GET | `/api/stats` | Statistics |

## 📝 Usage

```bash
# Add HTTP check
curl -X POST http://localhost:8080/api/checks \
  -d '{"name":"Google","type":"http","target":"https://google.com","interval":30}'

# View stats
curl http://localhost:8080/api/stats
```

## 📄 License

MIT License
