# 🏗️ Go Terraform Provider

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A Terraform-like infrastructure provider with plan, apply, and state management.

## ✨ Features

- 📋 **Plan** - Preview changes
- ✅ **Apply** - Execute changes
- 📊 **State** - Track resources
- 🗑️ **Destroy** - Remove resources
- 📤 **Outputs** - Export values
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-terraform-provider main.go
./go-terraform-provider
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/plan` | Create plan |
| POST | `/api/apply` | Apply plan |
| GET | `/api/state` | Get state |
| DELETE | `/api/resources/:type/:name` | Destroy |
| POST | `/api/output` | Set output |

## 📝 Usage

```bash
# Create plan
curl -X POST http://localhost:8080/api/plan \
  -d '{"resources":[{"type":"instance","name":"web","provider":"aws","attributes":{"type":"t3.medium"}}]}'

# Apply plan
curl -X POST http://localhost:8080/api/apply \
  -d '{"plan_id":"plan_1"}'
```

## 📄 License

MIT License
