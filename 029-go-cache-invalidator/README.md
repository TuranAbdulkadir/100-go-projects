# 🔄 Go Cache Invalidator

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A cache invalidation system with multiple strategies: key, pattern, tag, and deferred invalidation.

## ✨ Features

- 🔑 **By Key** - Invalidate specific keys
- 📝 **By Pattern** - Regex/glob matching
- 🏷️ **By Tag** - Group invalidation
- ⏰ **Deferred** - Scheduled invalidation
- 🔗 **Dependencies** - Cascade invalidation
- 📊 **Event Tracking**

## 🚀 Installation & Run

```bash
go build -o go-cache-invalidator main.go
./go-cache-invalidator
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/cache` | Add cache entry |
| GET | `/api/cache` | List keys |
| POST | `/api/invalidate/key` | By key |
| POST | `/api/invalidate/pattern` | By pattern |
| POST | `/api/invalidate/tag` | By tag |
| POST | `/api/invalidate/all` | Clear all |
| POST | `/api/invalidate/deferred` | Scheduled |
| GET | `/api/events` | View events |

## 📝 Usage

```bash
# Add entry with tags
curl -X POST http://localhost:8080/api/cache \
  -d '{"key":"user:1","value":"John","tags":["users"]}'

# Invalidate by tag
curl -X POST http://localhost:8080/api/invalidate/tag \
  -d '{"tag":"users"}'

# Invalidate by pattern
curl -X POST http://localhost:8080/api/invalidate/pattern \
  -d '{"pattern":"user:*"}'
```

## 📄 License

MIT License
