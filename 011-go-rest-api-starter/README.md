# 🚀 Go REST API Starter

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![API](https://img.shields.io/badge/Type-REST%20API-blue?style=for-the-badge)

A production-ready REST API starter template with CRUD operations, CORS support, and structured responses.

## ✨ Features

- 🔄 **Full CRUD** - Create, Read, Update, Delete operations
- 🌐 **CORS Support** - Cross-origin requests enabled
- 📦 **Structured Responses** - Consistent JSON response format
- 💾 **In-Memory Store** - Thread-safe data storage
- 📊 **Request Logging** - All requests logged with timing
- ❤️ **Health Check** - Built-in health endpoint

## 🚀 Installation & Run

```bash
go build -o go-rest-api-starter main.go
./go-rest-api-starter
```

Server starts at `http://localhost:8080`

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/health` | Health check |
| GET | `/api/users` | List all users |
| POST | `/api/users` | Create user |
| GET | `/api/users/:id` | Get user by ID |
| PUT | `/api/users/:id` | Update user |
| DELETE | `/api/users/:id` | Delete user |

## 📝 Usage Examples

```bash
# Health check
curl http://localhost:8080/api/health

# List users
curl http://localhost:8080/api/users

# Create user
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com"}'

# Get user
curl http://localhost:8080/api/users/1

# Update user
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated"}'

# Delete user
curl -X DELETE http://localhost:8080/api/users/1
```

## 📄 Response Format

```json
{
  "success": true,
  "data": {...},
  "meta": {
    "total": 10
  }
}
```

## 📄 License

MIT License
