# 📝 Go Text Analyzer

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A text analysis tool with NLP features.

## ✨ Features

- 📊 **Statistics** - Word/sentence counts
- 🔤 **Keywords** - Extraction
- 😊 **Sentiment** - Analysis
- 📖 **Reading Level** - Flesch-Kincaid
- 🔗 **N-Grams** - Phrase frequency
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-text-analyzer main.go
./go-text-analyzer
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/documents` | Add document |
| POST | `/api/analyze` | Analyze doc |
| POST | `/api/analyze-text` | Direct analysis |
| POST | `/api/compare` | Compare docs |

## 📝 Usage

```bash
# Analyze text
curl -X POST http://localhost:8080/api/analyze-text \
  -d '{"text":"This is a wonderful day. I am very happy!"}'
```

## 📄 License

MIT License
