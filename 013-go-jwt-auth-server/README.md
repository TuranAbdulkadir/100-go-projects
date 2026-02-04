# 🔐 Go JWT Auth Server

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Security](https://img.shields.io/badge/Auth-JWT-red?style=for-the-badge)

A complete JWT authentication server with registration, login, token refresh, and role-based access control.

## ✨ Features

- 🔑 **JWT Tokens** - HS256 signed tokens
- 👤 **User Registration** - Create new accounts
- 🔐 **Login** - Authenticate and get tokens
- 🔄 **Token Refresh** - Extend session
- 👮 **Role-Based Access** - Admin/User roles
- 🔒 **Password Hashing** - SHA256 hashing

## 🚀 Installation & Run

```bash
go build -o go-jwt-auth-server main.go
./go-jwt-auth-server
```

## 📚 API Endpoints

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/register` | No | Register user |
| POST | `/api/login` | No | Login |
| POST | `/api/refresh` | Yes | Refresh token |
| GET | `/api/profile` | Yes | Get profile |
| GET | `/api/admin` | Yes (Admin) | Admin only |

## 📝 Usage Examples

```bash
# Register
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"john","password":"secret123","email":"john@example.com"}'

# Login
curl -X POST http://localhost:8080/api/login \
  -d '{"username":"admin","password":"admin123"}'

# Access protected route
TOKEN="your-jwt-token"
curl http://localhost:8080/api/profile \
  -H "Authorization: Bearer $TOKEN"

# Admin route
curl http://localhost:8080/api/admin \
  -H "Authorization: Bearer $TOKEN"
```

## 👤 Demo Users

| Username | Password | Role |
|----------|----------|------|
| admin | admin123 | admin |
| user | user123 | user |

## 📄 License

MIT License
