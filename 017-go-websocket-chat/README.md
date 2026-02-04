# 💬 Go WebSocket Chat

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![WebSocket](https://img.shields.io/badge/Protocol-WebSocket-blue?style=for-the-badge)

A real-time chat application using WebSockets with rooms, user tracking, and beautiful UI.

## ✨ Features

- 💬 **Real-time Messaging** - Instant message delivery
- 🏠 **Chat Rooms** - Multiple room support
- 👥 **User Tracking** - See who's online
- 🎨 **Beautiful UI** - Modern gradient design
- 📊 **Statistics** - Server stats API
- 🔔 **System Messages** - Join/leave notifications

## 🚀 Installation & Run

```bash
go mod tidy
go build -o go-websocket-chat main.go
./go-websocket-chat
```

Open `http://localhost:8080` in multiple browser tabs.

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| WS | `/ws?username=X&room=Y` | WebSocket connection |
| GET | `/api/stats` | Server statistics |
| GET | `/api/rooms` | List active rooms |

## 📝 Message Format

```json
{
  "type": "message",
  "username": "John",
  "content": "Hello!",
  "room": "general",
  "timestamp": "2024-01-01T12:00:00Z"
}
```

## 🔧 Dependencies

- [gorilla/websocket](https://github.com/gorilla/websocket)

## 📄 License

MIT License
