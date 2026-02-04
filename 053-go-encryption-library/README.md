# 🔒 Go Encryption Library

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A comprehensive encryption library with multiple algorithms.

## ✨ Features

- 🔐 **AES-256-GCM** - Symmetric encryption
- ⚡ **ChaCha20** - High-performance
- 🔑 **RSA** - Asymmetric encryption
- #️⃣ **SHA-256** - Hashing
- 🔒 **Bcrypt** - Password hashing
- 🎲 **Random** - Secure random

## 🚀 Installation & Run

```bash
go mod tidy
go build -o go-encryption-library main.go
./go-encryption-library
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/encrypt` | Encrypt |
| POST | `/api/decrypt` | Decrypt |
| POST | `/api/hash` | Hash |
| POST | `/api/keys` | Generate RSA |
| GET | `/api/random` | Random bytes |

## 📝 Usage

```bash
# Encrypt
curl -X POST http://localhost:8080/api/encrypt \
  -d '{"plaintext":"hello","key":"secret","algorithm":"aes-256-gcm"}'
```

## 📄 License

MIT License
