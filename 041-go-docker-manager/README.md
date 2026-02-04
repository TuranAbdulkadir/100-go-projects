# 🐳 Go Docker Manager

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A Docker management API for containers, images, networks, and volumes.

## ✨ Features

- 📦 **Containers** - Create, start, stop, remove
- 🖼️ **Images** - Pull and list
- 🌐 **Networks** - Create custom networks
- 💾 **Volumes** - Persistent storage
- 📊 **Stats** - Resource monitoring
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-docker-manager main.go
./go-docker-manager
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/containers` | List all |
| POST | `/api/containers` | Create |
| POST | `/api/containers/:id/start` | Start |
| POST | `/api/containers/:id/stop` | Stop |
| DELETE | `/api/containers/:id` | Remove |
| POST | `/api/images` | Pull image |

## 📝 Usage

```bash
# Create container
curl -X POST http://localhost:8080/api/containers \
  -d '{"name":"web","image":"nginx:latest"}'

# Start container
curl -X POST http://localhost:8080/api/containers/c00000001/start
```

## 📄 License

MIT License
