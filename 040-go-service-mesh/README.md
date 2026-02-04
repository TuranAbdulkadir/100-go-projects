# 🕸️ Go Service Mesh

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A service mesh for microservices with routing, circuit breaker, and observability.

## ✨ Features

- 🔗 **Service Registry** - Register/discover
- 🛤️ **Routing** - Path-based routing
- ⚡ **Circuit Breaker** - Fault tolerance
- 🔄 **Retries** - Automatic retry
- 📊 **Observability** - Request logging
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-service-mesh main.go
./go-service-mesh
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/services` | List services |
| POST | `/api/services` | Register |
| GET | `/api/routes` | List routes |
| POST | `/api/routes` | Add route |
| POST | `/api/proxy` | Proxy request |
| GET | `/api/logs` | Request logs |

## 📝 Usage

```bash
# Register service
curl -X POST http://localhost:8080/api/services \
  -d '{"name":"user-service","address":"localhost","port":8081}'

# Add route
curl -X POST http://localhost:8080/api/routes \
  -d '{"source":"gateway","destination":"user-service","path":"/users"}'
```

## 📄 License

MIT License
