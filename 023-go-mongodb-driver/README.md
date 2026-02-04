# 🍃 Go MongoDB Driver

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Database](https://img.shields.io/badge/Database-MongoDB-4DB33D?style=for-the-badge)

A MongoDB-like document database driver with full CRUD, aggregation, and query operators.

## ✨ Features

- 📄 **Document Store** - JSON documents
- 🔍 **Query Operators** - $eq, $gt, $lt, $in, $regex
- 📊 **Aggregation** - $match, $project, $limit
- 🔑 **Indexing** - Field indexes
- 🗃️ **Collections** - Multiple collections per database
- 🌐 **REST API** - HTTP interface

## 🚀 Installation & Run

```bash
go build -o go-mongodb-driver main.go
./go-mongodb-driver
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/:db/:col` | Find all |
| GET | `/api/:db/:col/:id` | Find by ID |
| POST | `/api/:db/:col` | Insert |
| PUT | `/api/:db/:col/:id` | Update |
| DELETE | `/api/:db/:col/:id` | Delete |

## 📝 Usage

```go
client := NewClient()
users := client.Database("test").Collection("users")

// Insert
id, _ := users.InsertOne(ctx, Document{"name": "John"})

// Find
docs, _ := users.Find(ctx, Document{"name": "John"})

// Query operators
users.Find(ctx, Document{"age": Document{"$gt": 21}})

// Update
users.UpdateOne(ctx, filter, Document{"$set": Document{"name": "Jane"}})

// Delete
users.DeleteOne(ctx, filter)
```

## 📄 License

MIT License
