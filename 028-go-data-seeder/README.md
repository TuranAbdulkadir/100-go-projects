# 🌱 Go Data Seeder

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A data seeder with faker for generating realistic test data.

## ✨ Features

- 🌱 **Fake Data Generation** - Names, emails, addresses
- 📊 **Schema-based Seeding** - Define data structures
- 🔧 **Multiple Types** - 20+ data types
- 🎲 **Randomized** - Unique data each time
- 📤 **JSON Export** - API output
- 🎨 **Web Interface**

## 🚀 Installation & Run

```bash
go build -o go-data-seeder main.go
./go-data-seeder
```

## 📝 Data Types

| Type | Description |
|------|-------------|
| `id` | Auto-incrementing ID |
| `uuid` | UUID v4 |
| `firstName` | First name |
| `lastName` | Last name |
| `fullName` | Full name |
| `email` | Email address |
| `phone` | Phone number |
| `address` | Street address |
| `city` | City name |
| `country` | Country |
| `company` | Company name |
| `int:min:max` | Integer range |
| `date` | Date |
| `datetime` | DateTime |
| `sentence` | Lorem ipsum |
| `status` | Random status |

## 📝 Usage

```bash
# Quick generate
curl "http://localhost:8080/api/quick?table=users&count=10"

# Custom schema
curl -X POST http://localhost:8080/api/seed \
  -d '{"schemas":[{"name":"products","count":5,"fields":{"id":"id","name":"product","price":"price"}}]}'
```

## 📄 License

MIT License
