# 📨 Go Message Queue

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

An in-memory message queue with topics, pub/sub, priority, retry, and dead letter queues.

## ✨ Features

- 📤 **Publish** - Send messages to topics
- 📥 **Consume** - Pull messages from topics
- 🔔 **Subscribe** - Real-time notifications
- ⚡ **Priority** - Priority-based ordering
- 🔄 **Retry** - Automatic retries with backoff
- ☠️ **Dead Letter** - Failed message handling

## 🚀 Installation & Run

```bash
go build -o go-message-queue main.go
./go-message-queue
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/topics` | List topics |
| POST | `/api/topics` | Create topic |
| POST | `/api/publish` | Publish message |
| POST | `/api/consume` | Consume message |
| GET | `/api/stats` | Statistics |

## 📝 Usage

```bash
# Publish
curl -X POST http://localhost:8080/api/publish \
  -d '{"topic":"orders","body":{"order_id":123}}'

# Consume
curl -X POST http://localhost:8080/api/consume \
  -d '{"topic":"orders"}'
```

## 📄 License

MIT License
