# 🔍 Go Anomaly Detector

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A real-time anomaly detection system for metrics.

## ✨ Features

- 📊 **Metrics** - Time series tracking
- 📈 **Statistics** - Mean, StdDev, Z-score
- 🔔 **Detection** - Spikes & Drops
- ⚠️ **Severity** - Level classification
- 🔄 **Real-time** - Live monitoring
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-anomaly-detector main.go
./go-anomaly-detector
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET/POST | `/api/metrics` | List/Create |
| POST | `/api/data` | Add data point |
| GET | `/api/anomalies` | List anomalies |

## 📝 Detection Methods

- **Z-Score** - Standard deviation threshold
- **Spike Detection** - Value exceeds upper bound
- **Drop Detection** - Value falls below lower bound

## 📄 License

MIT License
