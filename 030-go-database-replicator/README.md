# 🔄 Go Database Replicator

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A database replication system with master-slave architecture, WAL, and failover simulation.

## ✨ Features

- 👑 **Master-Slave** - Classic replication
- 📝 **Write-Ahead Log** - Transaction logging
- 🔄 **Automatic Sync** - Continuous replication
- 📊 **Lag Monitoring** - Track slave lag
- ⚠️ **Failover** - Simulate node failures
- 🎯 **Read Load Balancing**

## 🚀 Installation & Run

```bash
go build -o go-database-replicator main.go
./go-database-replicator
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/write` | Write to master |
| GET | `/api/read` | Read (add ?slave=true) |
| GET | `/api/stats` | Replication stats |
| GET | `/api/wal` | View WAL entries |
| POST | `/api/failover` | Toggle slave |
| GET | `/api/data/:node` | Node data |

## 📝 Usage

```bash
# Write to master
curl -X POST http://localhost:8080/api/write \
  -d '{"table":"users","key":"1","data":{"name":"John"}}'

# Read from slave
curl "http://localhost:8080/api/read?table=users&key=1&slave=true"

# Toggle slave failure
curl -X POST http://localhost:8080/api/failover \
  -d '{"slave_id":"slave-1"}'
```

## 📄 License

MIT License
