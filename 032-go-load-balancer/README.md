# ⚖️ Go Load Balancer

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A load balancer with multiple strategies: round-robin, least connections, weighted, and IP hash.

## ✨ Features

- 🔄 **Round Robin** - Sequential distribution
- 📊 **Least Connections** - Fewest active
- ⚖️ **Weighted** - Proportional distribution
- 🔐 **IP Hash** - Session affinity
- ❤️ **Health Checks** - Automatic failover
- 📈 **Statistics** - Request metrics

## 🚀 Installation & Run

```bash
go build -o go-load-balancer main.go
./go-load-balancer
```

Dashboard: `http://localhost:8080/admin`

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/admin` | Dashboard |
| GET | `/admin/stats` | Statistics |
| POST | `/admin/backends` | Add backend |
| DELETE | `/admin/backends` | Remove backend |
| * | `/*` | Proxy to backends |

## 📝 Usage

```bash
# Add backend
curl -X POST http://localhost:8080/admin/backends \
  -d '{"address":"http://localhost:8081","weight":1}'

# View stats
curl http://localhost:8080/admin/stats
```

## 📄 License

MIT License
