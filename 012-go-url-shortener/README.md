# 🔗 Go URL Shortener

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A full-featured URL shortener with web UI, analytics, and expiration support.

## ✨ Features

- 🔗 **URL Shortening** - Generate short, unique codes
- 🌐 **Web UI** - Beautiful frontend interface
- 📊 **Analytics** - Click tracking and statistics
- ⏰ **Expiration** - Optional link expiration
- 🔄 **Redirect** - Fast HTTP redirects
- 🗑️ **Delete** - Remove unwanted links

## 🚀 Installation & Run

```bash
go build -o go-url-shortener main.go
./go-url-shortener
```

Open `http://localhost:8080` in your browser.

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/shorten` | Create short URL |
| GET | `/api/urls` | List all URLs |
| GET | `/api/stats` | Get statistics |
| DELETE | `/api/urls/:code` | Delete URL |
| GET | `/s/:code` | Redirect |

## 📝 Usage Examples

```bash
# Shorten a URL
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://github.com"}'

# With expiration (24 hours)
curl -X POST http://localhost:8080/api/shorten \
  -d '{"url":"https://example.com","expires_in":24}'

# Get all URLs
curl http://localhost:8080/api/urls

# Get stats
curl http://localhost:8080/api/stats

# Delete a URL
curl -X DELETE http://localhost:8080/api/urls/abc123
```

## 📄 License

MIT License
