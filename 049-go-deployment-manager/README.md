# 🚀 Go Deployment Manager

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A deployment management system with environments, releases, and rollbacks.

## ✨ Features

- 🌍 **Environments** - dev/staging/prod
- 📦 **Releases** - Version management
- 🚀 **Deploy** - Release to env
- ⏪ **Rollback** - Revert changes
- 📊 **Status** - Health monitoring
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-deployment-manager main.go
./go-deployment-manager
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/environments` | Create env |
| POST | `/api/releases` | Create release |
| POST | `/api/deploy` | Deploy |
| POST | `/api/rollback` | Rollback |
| GET | `/api/deployments/:id` | Get deployment |

## 📝 Usage

```bash
# Create release
curl -X POST http://localhost:8080/api/releases \
  -d '{"version":"v1.0.0","image":"myapp:1.0.0"}'

# Deploy
curl -X POST http://localhost:8080/api/deploy \
  -d '{"release_id":"rel_1","env_id":"env_1","replicas":3}'
```

## 📄 License

MIT License
