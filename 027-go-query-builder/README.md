# 🔧 Go Query Builder

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A fluent SQL query builder supporting SELECT, INSERT, UPDATE, DELETE with JOINs and WHERE clauses.

## ✨ Features

- 🔧 **Fluent API** - Chainable methods
- 📝 **SELECT/INSERT/UPDATE/DELETE**
- 🔗 **JOINs** - INNER, LEFT, RIGHT
- 🔍 **WHERE** - =, >, <, IN, BETWEEN, NULL
- 📊 **ORDER BY, LIMIT, OFFSET**
- 🛡️ **Parameterized Queries**

## 🚀 Installation & Run

```bash
go build -o go-query-builder main.go
./go-query-builder
```

## 📝 Usage

```go
// SELECT
q := NewQuery().Table("users").
    Select("id", "name", "email").
    Where("status", "=", "active").
    OrderByDesc("created_at").
    Limit(10)
sql, params := q.Build()

// INSERT
q := NewQuery().Table("users").
    Insert(map[string]interface{}{
        "name":  "John",
        "email": "john@example.com",
    })

// UPDATE
q := NewQuery().Table("users").
    Update(map[string]interface{}{"status": "inactive"}).
    Where("id", "=", 1)

// DELETE
q := NewQuery().Table("users").Delete().
    Where("expired", "=", true)

// JOIN
q := NewQuery().Table("posts").
    Select("posts.*", "users.name").
    LeftJoin("users", "users.id = posts.author_id")
```

## 📄 License

MIT License
