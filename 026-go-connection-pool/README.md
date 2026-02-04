# 🔌 Go Connection Pool

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A database connection pool with acquire/release, configurable limits, and TTL management.

## ✨ Features

- 🔌 **Connection Pooling** - Reuse connections
- ⏱️ **TTL Management** - Max lifetime & idle time
- 📊 **Statistics** - Wait count, duration
- 🔄 **Auto Cleanup** - Remove expired connections
- 🎮 **Load Simulation** - Test pool behavior
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-connection-pool main.go
./go-connection-pool
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/stats` | Pool statistics |
| GET | `/api/connections` | List connections |
| POST | `/api/acquire` | Acquire connection |
| POST | `/api/release` | Release connection |
| POST | `/api/simulate` | Simulate load |

## 📝 Usage

```go
pool := NewPool(PoolConfig{
    MaxOpen:        10,
    MaxIdle:        5,
    ConnMaxLife:    time.Hour,
    ConnMaxIdle:    10 * time.Minute,
    AcquireTimeout: 30 * time.Second,
})

conn, err := pool.Acquire(ctx)
// Use connection
pool.Release(conn)

stats := pool.Stats()
```

## 📄 License

MIT License
