# 🎭 Go Saga Orchestrator

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A saga orchestrator for managing distributed transactions with compensation.

## ✨ Features

- 🎭 **Saga Pattern** - Distributed transactions
- 🔄 **Compensation** - Automatic rollback
- 📊 **Step Tracking** - Progress monitoring
- 📝 **Definitions** - Reusable templates
- ⚡ **Async Execution** - Non-blocking
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-saga-orchestrator main.go
./go-saga-orchestrator
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/sagas` | List sagas |
| POST | `/api/sagas` | Start saga |
| GET | `/api/sagas/:id` | Get saga |
| POST | `/api/definitions` | Define saga |
| GET | `/api/stats` | Statistics |

## 📝 Usage

```bash
# Define saga
curl -X POST http://localhost:8080/api/definitions \
  -d '{"name":"order","steps":[{"name":"Create","action":"create","compensation":"cancel"}]}'

# Start saga
curl -X POST http://localhost:8080/api/sagas \
  -d '{"name":"order-saga","context":{"order_id":"123"}}'
```

## 📄 License

MIT License
