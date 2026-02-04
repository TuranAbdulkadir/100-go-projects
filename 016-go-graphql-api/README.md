# 🚀 Go GraphQL API

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![API](https://img.shields.io/badge/API-GraphQL-e10098?style=for-the-badge)

A GraphQL API server with built-in playground, queries, mutations, and data relationships.

## ✨ Features

- 🔍 **Queries** - Fetch users, posts with relationships
- ✏️ **Mutations** - Create, update, delete data
- 🎮 **Playground** - Interactive GraphQL UI
- 🔗 **Relationships** - Nested data fetching
- 📦 **Zero Dependencies** - Pure Go implementation

## 🚀 Installation & Run

```bash
go build -o go-graphql-api main.go
./go-graphql-api
```

Open `http://localhost:8080` for GraphQL Playground.

## 📝 Schema

### Queries
```graphql
query { users { id name email posts { title } } }
query { user(id: 1) { name email } }
query { posts { id title author { name } } }
query { post(id: 1) { title content } }
```

### Mutations
```graphql
mutation { createUser(name: "Alice", email: "alice@test.com") { id } }
mutation { createPost(title: "Hello", content: "World", authorId: 1) { id } }
mutation { deletePost(id: 1) }
```

## 📝 Usage

```bash
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ users { id name } }"}'
```

## 📄 License

MIT License
