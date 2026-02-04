# 🔍 Go Service Discovery

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A microservices service discovery system with registration, heartbeat, and health checks.

## ✨ Features

- 📝 **Service Registration** - Register instances
- 💓 **Heartbeat** - Keep-alive mechanism
- 🔍 **Discovery** - Find healthy instances
- ❤️ **Health Checks** - Automatic status updates
- 📊 **Statistics** - Registry metrics
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-service-discovery main.go
./go-service-discovery
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/register` | Register instance |
| DELETE | `/api/deregister` | Remove instance |
| PUT | `/api/heartbeat` | Send heartbeat |
| GET | `/api/discover/:name` | Find healthy |
| GET | `/api/services` | List all |
| GET | `/api/stats` | Statistics |

## 📝 Usage

```bash
# Register service
curl -X POST http://localhost:8080/api/register \
  -d '{"name":"user-service","host":"localhost","port":8081}'

# Discover healthy instances
curl http://localhost:8080/api/discover/user-service

# Send heartbeat
curl -X PUT http://localhost:8080/api/heartbeat \
  -d '{"name":"user-service","id":"user-service-localhost-8081"}'
```

## 📄 License

MIT License
