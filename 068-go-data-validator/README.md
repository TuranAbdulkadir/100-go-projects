# ✅ Go Data Validator

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A schema-based data validation library.

## ✨ Features

- 📋 **Schemas** - Reusable validation
- 🔤 **Types** - String/Number/Boolean
- ✉️ **Email** - Format validation
- 📏 **Length** - Min/Max constraints
- 🔢 **Range** - Number bounds
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-data-validator main.go
./go-data-validator
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET/POST | `/api/schemas` | List/Create |
| POST | `/api/validate` | Validate |
| POST | `/api/validate-direct` | Inline validate |

## 📝 Rule Types

- `required` - Field required
- `email` - Email format
- `min_length` / `max_length`
- `min` / `max` - Number range
- `pattern` - Regex match

## 📄 License

MIT License
