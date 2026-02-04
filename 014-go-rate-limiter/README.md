# 🚦 Go Rate Limiter

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Algorithm](https://img.shields.io/badge/Algorithm-Token%20Bucket-blue?style=for-the-badge)

A production-ready rate limiter using the token bucket algorithm with HTTP middleware.

## ✨ Features

- 🪣 **Token Bucket Algorithm** - Smooth rate limiting
- 🔌 **HTTP Middleware** - Easy integration
- 📊 **Rate Limit Headers** - Standard X-RateLimit headers
- 🧹 **Auto Cleanup** - Removes inactive clients
- 🌐 **Web Demo** - Interactive testing UI
- 📈 **Statistics** - Real-time stats endpoint

## 🚀 Installation & Run

```bash
go build -o go-rate-limiter main.go
./go-rate-limiter
```

Open `http://localhost:8080` for the demo UI.

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/test` | Rate-limited test endpoint |
| GET | `/api/stats` | Limiter statistics |
| GET | `/api/health` | Health check |

## 🔧 Response Headers

```
X-RateLimit-Limit: 10
X-RateLimit-Remaining: 7
X-RateLimit-Reset: 45
Retry-After: 46
```

## 📝 Usage in Your Code

```go
// Create limiter: 100 req/min, bucket size 100
limiter := NewRateLimiter(100, time.Minute, 100)

// Use as middleware
handler := limiter.Middleware(yourHandler)
http.ListenAndServe(":8080", handler)
```

## ⚙️ Configuration

| Parameter | Default | Description |
|-----------|---------|-------------|
| rate | 10 | Tokens per interval |
| interval | 1 minute | Refill interval |
| bucketSize | 10 | Max tokens |

## 📄 License

MIT License
