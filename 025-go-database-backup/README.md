# 💾 Go Database Backup

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A database backup tool with compression, restore, retention policy, and web UI.

## ✨ Features

- 💾 **Create Backups** - Compress files to ZIP
- 📥 **Restore** - Extract backups
- 🗑️ **Auto Cleanup** - Retention policy
- ⬇️ **Download** - Direct download
- 📊 **Statistics** - Usage tracking
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-database-backup main.go
./go-database-backup
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/backups` | List backups |
| POST | `/api/backups` | Create backup |
| DELETE | `/api/backups/:id` | Delete |
| POST | `/api/restore` | Restore |
| GET | `/api/download/:id` | Download |
| GET | `/api/stats` | Statistics |

## 📝 Usage

```bash
# Create backup
curl -X POST http://localhost:8080/api/backups \
  -d '{"name":"daily_backup"}'

# Restore backup
curl -X POST http://localhost:8080/api/restore \
  -d '{"id":"backup_daily","dest_dir":"./restored"}'
```

## 📄 License

MIT License
