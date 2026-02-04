# 🐘 Go PostgreSQL ORM

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Database](https://img.shields.io/badge/Database-PostgreSQL-336791?style=for-the-badge)

A lightweight ORM for PostgreSQL with model definitions, auto-migration, and CRUD operations.

## ✨ Features

- 📦 **Model Definition** - Struct tags for schema
- 🔄 **Auto Migration** - Create tables from models
- 🔍 **CRUD Operations** - Create, Read, Update, Delete
- 🔗 **Relationships** - Foreign key support
- 🔧 **Raw Queries** - Execute custom SQL
- 🏷️ **Struct Tags** - `db`, `pk`, `fk`, `unique`, `auto`

## 🚀 Installation & Run

```bash
go mod tidy
go build -o go-postgres-orm main.go
./go-postgres-orm
```

## 📦 Model Definition

```go
type User struct {
    BaseModel
    Name     string `json:"name" db:"name"`
    Email    string `json:"email" db:"email" unique:"true"`
    Password string `json:"-" db:"password"`
}

func (u User) TableName() string { return "users" }
```

## 📝 Usage

```go
orm, _ := NewORM("postgres://user:pass@localhost:5432/db")

// Auto-migrate
orm.Migrate(User{}, Post{})

// Create
orm.Create(&user)

// Find by ID
orm.Find(&user, 1)

// Where clause
orm.Where(User{}, map[string]interface{}{"active": true})

// Update
orm.Update(User{}, 1, map[string]interface{}{"name": "New Name"})

// Delete
orm.Delete(User{}, 1)

// Raw SQL
orm.Raw("SELECT * FROM users WHERE email LIKE $1", "%@example.com")
```

## 📄 License

MIT License
