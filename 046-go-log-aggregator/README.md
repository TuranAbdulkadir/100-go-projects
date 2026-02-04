# 📋 Go Log Aggregator

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A centralized log aggregation system with search and streaming.

## ✨ Features

- 📥 **Ingest** - Collect from sources
- 🔍 **Search** - Query & filter
- 📊 **Streams** - Group by source
- 🧹 **Retention** - Auto cleanup
- 📜 **Tail** - Live view
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-log-aggregator main.go
./go-log-aggregator
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/logs` | Ingest log |
| GET | `/api/logs` | Search |
| GET | `/api/tail` | Latest logs |
| GET | `/api/streams` | List streams |
| GET | `/api/stats` | Statistics |

## 📝 Usage

```bash
# Ingest log
curl -X POST http://localhost:8080/api/logs \
  -d '{"level":"info","message":"Request processed","source":"api-service"}'

# Search
curl "http://localhost:8080/api/logs?q=error&level=error"
```

## 📄 License

MIT License
