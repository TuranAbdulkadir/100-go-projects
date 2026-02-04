# 🌐 Go Distributed Cache

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A distributed cache with consistent hashing for even key distribution across nodes.

## ✨ Features

- 🔄 **Consistent Hashing** - Even distribution
- 🖥️ **Virtual Nodes** - Load balancing
- 📊 **Hit Rate Tracking** - Performance metrics
- 🔍 **Key Location** - Find responsible node
- ⏱️ **TTL Support** - Expiration
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-distributed-cache main.go
./go-distributed-cache
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/cache` | Set value |
| GET | `/api/cache` | Get value |
| DELETE | `/api/cache` | Delete |
| GET | `/api/nodes` | List nodes |
| POST | `/api/nodes` | Add node |
| GET | `/api/locate` | Find node for key |

## 📝 Usage

```bash
# Set value
curl -X POST http://localhost:8080/api/cache \
  -d '{"key":"user:1","value":{"name":"John"},"ttl":300}'

# Get value
curl "http://localhost:8080/api/cache?key=user:1"

# Locate key
curl "http://localhost:8080/api/locate?key=user:1"
```

## 📄 License

MIT License
