# 🔒 Go Password Vault

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A secure password manager with encrypted vaults and password generation.

## ✨ Features

- 🔐 **Vaults** - Encrypted storage
- 🔑 **Generator** - Strong passwords
- 💪 **Strength** - Check passwords
- 🔒 **Lock/Unlock** - Master password
- 📁 **Categories** - Organization
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-password-vault main.go
./go-password-vault
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET/POST | `/api/vaults` | List/Create |
| POST | `/api/vaults/:id/unlock` | Unlock |
| POST | `/api/vaults/:id/lock` | Lock |
| GET | `/api/generate` | Generate |
| POST | `/api/strength` | Check |

## 📝 Usage

```bash
# Create vault
curl -X POST http://localhost:8080/api/vaults \
  -d '{"name":"Personal","master_password":"secret123"}'

# Generate password
curl http://localhost:8080/api/generate
```

## 📄 License

MIT License
