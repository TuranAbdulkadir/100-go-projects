# 🔄 Go ETL Engine

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

An Extract-Transform-Load engine for data pipelines.

## ✨ Features

- 📥 **Extract** - Multiple sources
- 🔄 **Transform** - Data operations
- 📤 **Load** - Multiple destinations
- 📋 **Jobs** - Pipeline execution
- 📊 **Progress** - Real-time tracking
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-etl-engine main.go
./go-etl-engine
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/sources` | Create source |
| POST | `/api/sources/ingest` | Ingest data |
| POST | `/api/destinations` | Create destination |
| POST | `/api/jobs` | Create job |
| POST | `/api/jobs/run` | Run job |

## 📝 Transforms

- `uppercase:field` - Uppercase text
- `lowercase:field` - Lowercase text
- `multiply:field:factor` - Multiply number

## 📄 License

MIT License
