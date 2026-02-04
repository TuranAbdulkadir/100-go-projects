# 📚 Go Event Sourcing

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

An event sourcing implementation with event store, aggregates, snapshots, and subscriptions.

## ✨ Features

- 📝 **Event Store** - Append-only event log
- 🔄 **Aggregate Rebuild** - Reconstruct state
- 📸 **Snapshots** - Point-in-time state
- 🔔 **Subscriptions** - Event handlers
- 📊 **Versioning** - Optimistic concurrency
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-event-sourcing main.go
./go-event-sourcing
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/events` | All events |
| POST | `/api/events` | Append event |
| GET | `/api/events/:id` | Aggregate events |
| GET | `/api/aggregate/:type/:id` | Rebuild |
| POST | `/api/snapshot` | Create snapshot |

## 📝 Usage

```bash
# Append event
curl -X POST http://localhost:8080/api/events \
  -d '{"aggregate_id":"order-1","aggregate_type":"Order","event_type":"Created","payload":{"qty":2}}'

# Rebuild aggregate
curl http://localhost:8080/api/aggregate/Order/order-1
```

## 📄 License

MIT License
