# ⚙️ Go Config Server

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A centralized configuration server for microservices with environments and versioning.

## ✨ Features

- 📦 **Applications** - Group configs by app
- 🌍 **Environments** - dev, staging, prod
- 📊 **Versioning** - Track config changes
- 💾 **Persistence** - Disk storage
- 🔔 **Watchers** - Config change events
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-config-server main.go
./go-config-server
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/apps` | List applications |
| POST | `/api/apps` | Create app |
| PUT | `/api/config` | Set config |
| GET | `/api/config` | Get config |
| DELETE | `/api/config` | Delete config |
| GET | `/api/configs` | All configs |

## 📝 Usage

```bash
# Set config
curl -X PUT http://localhost:8080/api/config \
  -d '{"app":"my-service","env":"dev","key":"db.host","value":"localhost"}'

# Get config
curl "http://localhost:8080/api/config?app=my-service&env=dev&key=db.host"
```

## 📄 License

MIT License
