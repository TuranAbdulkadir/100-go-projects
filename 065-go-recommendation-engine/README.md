# 🎯 Go Recommendation Engine

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A recommendation engine with collaborative filtering.

## ✨ Features

- 👤 **Personalized** - User preferences
- 🤝 **Collaborative** - User similarity
- 📦 **Content-Based** - Item features
- ⭐ **Ratings** - User feedback
- 🔥 **Popular** - Trending items
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-recommendation-engine main.go
./go-recommendation-engine
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/items` | List items |
| GET | `/api/users` | List users |
| POST | `/api/rate` | Rate item |
| GET | `/api/recommend` | Get recommendations |
| GET | `/api/similar` | Similar items |

## 📝 Usage

```bash
# Get recommendations
curl "http://localhost:8080/api/recommend?user_id=user_1"

# Rate item
curl -X POST http://localhost:8080/api/rate \
  -d '{"user_id":"user_1","item_id":"item_5","score":5}'
```

## 📄 License

MIT License
