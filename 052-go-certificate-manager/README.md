# 🔐 Go Certificate Manager

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A TLS/SSL certificate management system with CA, issuance, and revocation.

## ✨ Features

- 🏛️ **Root CA** - Self-signed CA
- 📜 **Issue** - Generate certificates
- ❌ **Revoke** - CRL management
- 📥 **Download** - PEM export
- ⏰ **Expiry** - Status tracking
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-certificate-manager main.go
./go-certificate-manager
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/certificates` | List all |
| POST | `/api/certificates` | Issue new |
| DELETE | `/api/certificates/:id` | Revoke |
| GET | `/api/certificates/:id/download` | Download |

## 📝 Usage

```bash
# Issue certificate
curl -X POST http://localhost:8080/api/certificates \
  -d '{"common_name":"example.com","organization":"Company","dns_names":["example.com"],"valid_days":365}'
```

## 📄 License

MIT License
