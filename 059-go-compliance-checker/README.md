# ✅ Go Compliance Checker

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A compliance auditing system for major frameworks.

## ✨ Features

- 📋 **GDPR** - EU data protection
- 💳 **PCI-DSS** - Payment cards
- 🔒 **SOC2** - Service orgs
- 📊 **Scoring** - Compliance %
- 📝 **Reports** - Audit trails
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-compliance-checker main.go
./go-compliance-checker
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/frameworks` | List frameworks |
| POST | `/api/audit` | Run audit |
| GET | `/api/reports` | Get reports |

## 📝 Usage

```bash
# Run GDPR audit
curl -X POST http://localhost:8080/api/audit \
  -d '{"framework":"GDPR"}'
```

## 📄 License

MIT License
