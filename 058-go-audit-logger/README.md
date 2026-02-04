# 📝 Go Audit Logger

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A comprehensive audit logging system for compliance and security.

## ✨ Features

- 📝 **Logging** - CRUD, Login, Security
- 🔍 **Search** - Filter events
- 📊 **Statistics** - Analytics
- 📦 **Export** - JSON export
- 📜 **Policies** - Retention rules
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-audit-logger main.go
./go-audit-logger
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET/POST | `/api/events` | Get/Log events |
| GET | `/api/search` | Search events |
| GET | `/api/stats` | Statistics |
| GET | `/api/export` | Export logs |

## 📝 Usage

```bash
# Log event
curl -X POST http://localhost:8080/api/events \
  -d '{"type":"login","actor":"user@example.com","action":"login"}' 

# Search events
curl "http://localhost:8080/api/search?actor=admin"
```

## 📄 License

MIT License
