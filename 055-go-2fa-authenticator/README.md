# 🔐 Go 2FA Authenticator

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A TOTP-based two-factor authentication system.

## ✨ Features

- 📱 **TOTP** - Time-based OTP
- 📷 **QR Codes** - Easy setup
- 🔑 **Backup Codes** - Recovery
- ⏱️ **Time Windows** - Tolerance
- 👥 **Multi-user** - Management
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-2fa-authenticator main.go
./go-2fa-authenticator
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/register` | Register user |
| POST | `/api/verify` | Verify code |
| POST | `/api/verify-backup` | Use backup |
| GET | `/api/users/:id/code` | Get code |

## 📝 Usage

```bash
# Register
curl -X POST http://localhost:8080/api/register \
  -d '{"username":"user@example.com"}'

# Verify
curl -X POST http://localhost:8080/api/verify \
  -d '{"user_id":"user_1","code":"123456"}'
```

## 📄 License

MIT License
