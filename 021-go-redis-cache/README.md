# 🔴 Go Redis Cache

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A Redis-like in-memory cache with TTL, LRU eviction, and HTTP API.

## ✨ Features

- 🔴 **Redis-like API** - GET, SET, DELETE, INCR
- ⏰ **TTL Support** - Automatic expiration
- 🗑️ **LRU Eviction** - Memory management
- 📊 **Statistics** - Hit rate, counts
- 🔍 **Pattern Matching** - Key search
- 🎨 **Web Dashboard** - Visual interface

## 🚀 Installation & Run

```bash
go build -o go-redis-cache main.go
./go-redis-cache
```

Dashboard: `http://localhost:8080`

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/cache` | Set value |
| GET | `/api/cache/:key` | Get value |
| DELETE | `/api/cache/:key` | Delete |
| GET | `/api/keys` | List keys |
| GET | `/api/stats` | Statistics |
| POST | `/api/flush` | Clear all |
| POST | `/api/incr` | Increment |

## 📝 Usage

```bash
# Set value
curl -X POST http://localhost:8080/api/cache \
  -d '{"key":"greeting","value":"Hello","ttl":3600}'

# Get value
curl http://localhost:8080/api/cache/greeting

# Increment counter
curl -X POST http://localhost:8080/api/incr \
  -d '{"key":"counter"}'
```

## 📄 License

MIT License
