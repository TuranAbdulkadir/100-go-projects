# 📊 Go Stream Processor

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A real-time stream processor with windowed aggregations.

## ✨ Features

- 📨 **Events** - Real-time stream
- 📊 **Aggregations** - Count/Sum/Avg
- ⏱️ **Windows** - Tumbling/Sliding
- 👥 **Consumers** - Offset tracking
- 📈 **Metrics** - Live stats
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-stream-processor main.go
./go-stream-processor
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/events` | Recent events |
| GET/POST | `/api/aggregations` | List/Create |
| POST | `/api/consumers` | Create consumer |
| POST | `/api/consume` | Consume events |

## 📝 Usage

```bash
# Create aggregation
curl -X POST http://localhost:8080/api/aggregations \
  -d '{"name":"clicks","event_type":"click","operation":"count","window_size":60}'
```

## 📄 License

MIT License
