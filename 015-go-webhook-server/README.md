# 📡 Go Webhook Server

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A complete webhook delivery system with subscriptions, HMAC signatures, and delivery tracking.

## ✨ Features

- 📬 **Event Emission** - Emit events to subscribers
- 🔐 **HMAC Signatures** - Secure webhook verification
- 📊 **Delivery Logs** - Track all deliveries
- 🎯 **Event Filtering** - Subscribe to specific events
- 🌐 **Web UI** - Interactive management interface
- ⚡ **Concurrent Delivery** - Parallel webhook sending

## 🚀 Installation & Run

```bash
go build -o go-webhook-server main.go
./go-webhook-server
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/subscribers` | List subscribers |
| POST | `/api/subscribers` | Add subscriber |
| DELETE | `/api/subscribers/:id` | Remove subscriber |
| POST | `/api/emit` | Emit event |
| GET | `/api/logs` | Delivery logs |

## 📝 Usage Examples

```bash
# Subscribe
curl -X POST http://localhost:8080/api/subscribers \
  -d '{"url":"https://example.com/webhook","events":["user.*"],"secret":"mysecret"}'

# Emit event
curl -X POST http://localhost:8080/api/emit \
  -d '{"event":"user.created","data":{"id":1,"name":"John"}}'
```

## 🔐 Webhook Headers

```
X-Webhook-ID: evt_123
X-Webhook-Event: user.created
X-Webhook-Timestamp: 2024-01-01T12:00:00Z
X-Webhook-Signature: sha256=abc123...
```

## 📄 License

MIT License
