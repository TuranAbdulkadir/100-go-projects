# 🔄 Go Data Transformer

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A data transformation pipeline with filtering, normalization, and more.

## ✨ Features

- 📊 **Datasets** - Schema inference
- 🔧 **Pipelines** - Multi-step
- 🔍 **Filter** - Row filtering
- 📐 **Normalize** - Value scaling
- ✏️ **Rename/Drop** - Column ops
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-data-transformer main.go
./go-data-transformer
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/datasets` | Create dataset |
| POST | `/api/pipelines` | Create pipeline |
| POST | `/api/transforms` | Add transform |
| POST | `/api/execute` | Execute |

## 📝 Usage

```bash
# Add filter transform
curl -X POST http://localhost:8080/api/transforms \
  -d '{"pipeline_id":"pipe_1","type":"filter","config":{"column":"age","operator":"gt","value":25}}'
```

## 📄 License

MIT License
