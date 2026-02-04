# 🔐 Go Secrets Manager

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A secure secrets manager with AES-GCM encryption and versioning.

## ✨ Features

- 🔒 **AES-GCM Encryption** - Secure storage
- 📊 **Versioning** - History tracking
- ⏱️ **TTL** - Auto expiration
- 📋 **Policies** - Access control
- 🔍 **Path-based** - Hierarchical
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-secrets-manager main.go
./go-secrets-manager
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/secrets` | List secrets |
| POST | `/api/secrets` | Create |
| GET | `/api/secrets/:path` | Get value |
| PUT | `/api/secrets/:path` | Update |
| DELETE | `/api/secrets/:path` | Delete |

## 📝 Usage

```bash
# Create secret
curl -X POST http://localhost:8080/api/secrets \
  -d '{"path":"app/db/password","value":"secret123"}'

# Get secret
curl http://localhost:8080/api/secrets/app/db/password
```

## 📄 License

MIT License
