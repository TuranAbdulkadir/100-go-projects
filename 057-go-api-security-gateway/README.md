# 🔐 Go API Security Gateway

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

An API security gateway with authentication and rate limiting.

## ✨ Features

- 🔑 **API Keys** - Authentication
- ⏱️ **Rate Limiting** - Protection
- 🚫 **IP Filtering** - Whitelist/blacklist
- 📋 **Logging** - Request tracking
- 📜 **Policies** - Security rules
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-api-security-gateway main.go
./go-api-security-gateway
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET/POST | `/api/keys` | List/Create keys |
| DELETE | `/api/keys/:id` | Revoke key |
| POST | `/api/validate` | Validate request |
| GET | `/api/logs` | Request logs |

## 📝 Usage

```bash
# Create API key
curl -X POST http://localhost:8080/api/keys \
  -d '{"name":"Production","scopes":["read","write"],"rate_limit":100}'
```

## 📄 License

MIT License
