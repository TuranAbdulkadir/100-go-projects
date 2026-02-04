# 🔄 Go Migration Tool

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A database migration tool with version tracking, rollback support, and web interface.

## ✨ Features

- 📝 **Create Migrations** - Generate migration files
- ⬆️ **Migrate** - Apply pending migrations
- ⬇️ **Rollback** - Revert migrations
- 🔄 **Reset** - Roll back all migrations
- 🆕 **Fresh** - Reset and re-migrate
- 📊 **Status** - View migration status

## 🚀 Installation & Run

```bash
go build -o go-migration-tool main.go
./go-migration-tool
```

Dashboard: `http://localhost:8080`

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/status` | Migration status |
| POST | `/api/create` | Create migration |
| POST | `/api/migrate` | Run all pending |
| POST | `/api/migrate?steps=1` | Run N migrations |
| POST | `/api/rollback` | Rollback last |
| POST | `/api/reset` | Reset all |
| POST | `/api/fresh` | Fresh migrate |

## 📝 CLI Usage

```bash
# Create migration
curl -X POST http://localhost:8080/api/create \
  -d '{"name":"create_users_table"}'

# Run migrations
curl -X POST http://localhost:8080/api/migrate

# Rollback
curl -X POST http://localhost:8080/api/rollback
```

## 📄 License

MIT License
