# 🌐 Go API Gateway

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A lightweight API gateway with service registry, health checks, and request logging.

## ✨ Features

- 🔀 **Reverse Proxy** - Route requests to backend services
- 📡 **Service Registry** - Dynamic service registration
- ❤️ **Health Checks** - Automatic health monitoring
- 📊 **Request Logging** - Track all requests
- 🎨 **Dashboard** - Visual management interface
- 🔧 **Path Rewriting** - Strip prefixes automatically

## 🚀 Installation & Run

```bash
go build -o go-api-gateway main.go
./go-api-gateway
```

Dashboard: `http://localhost:8080/gateway`

## 📚 Admin Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/gateway/services` | List services |
| POST | `/gateway/services` | Register service |
| DELETE | `/gateway/services/:name` | Remove service |
| GET | `/gateway/stats` | Statistics |
| GET | `/gateway/logs` | Request logs |

## 📝 Usage

```bash
# Register a service
curl -X POST http://localhost:8080/gateway/services \
  -d '{"name":"users","target":"http://localhost:3001","prefix":"/api/users"}'

# Requests to /api/users/* are now proxied to localhost:3001
curl http://localhost:8080/api/users/1
```

## 📄 License

MIT License
