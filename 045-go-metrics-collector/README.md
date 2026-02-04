# 📊 Go Metrics Collector

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A metrics collection system with time series storage and alerting.

## ✨ Features

- 📈 **Time Series** - Store metrics
- 🏷️ **Labels** - Multi-dimensional
- 🔔 **Alerts** - Threshold-based
- 📊 **Query** - Retrieve data
- 🧹 **Retention** - Auto cleanup
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-metrics-collector main.go
./go-metrics-collector
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/push` | Push metric |
| GET | `/api/query` | Query metrics |
| GET | `/api/latest` | Latest values |
| GET | `/api/alerts` | List alerts |
| POST | `/api/alerts` | Create alert |

## 📝 Usage

```bash
# Push metric
curl -X POST http://localhost:8080/api/push \
  -d '{"name":"cpu_usage","type":"gauge","labels":{"host":"server1"},"value":45.5}'

# Query
curl "http://localhost:8080/api/query?name=cpu_usage"
```

## 📄 License

MIT License
