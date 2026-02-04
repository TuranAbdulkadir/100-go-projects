# 📋 Go Todo CLI

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A powerful command-line task manager with priorities, tags, due dates, and statistics.

## ✨ Features

- ➕ **Add Tasks** - With priority, tags, description, and due dates
- 📋 **List & Filter** - By status, priority, or tags
- ✅ **Complete Tasks** - Mark tasks as done
- 🗑️ **Delete Tasks** - Remove tasks
- ✏️ **Update Tasks** - Modify existing tasks
- 📊 **Statistics** - View task summary
- ⚠️ **Overdue Alerts** - Track overdue tasks
- 💾 **Persistent Storage** - JSON file storage

## 🚀 Installation

```bash
go build -o go-todo-cli main.go
```

## 📖 Usage

```bash
# Add a task
./go-todo-cli add "Buy groceries" -p high -d "Milk, eggs, bread" -t shopping --due 2024-12-31

# List all tasks
./go-todo-cli list

# List pending high-priority tasks
./go-todo-cli list -s pending -p high

# Mark task as done
./go-todo-cli done 1

# Delete a task
./go-todo-cli delete 2

# Update a task
./go-todo-cli update 1 -title "New title" -p medium

# View statistics
./go-todo-cli stats

# View overdue tasks
./go-todo-cli overdue
```

## 🛠️ Commands

| Command | Description |
|---------|-------------|
| `add` | Add a new task |
| `list` | List tasks with filters |
| `done` | Mark task as completed |
| `delete` | Delete a task |
| `update` | Update task details |
| `stats` | Show statistics |
| `overdue` | Show overdue tasks |

## 📝 Example Output

```
📋 Tasks (3)
──────────────────────────────────────────────────
  ⏳ 🔴 #1: Complete project proposal
       📝 Write initial draft
       📅 Due: 2024-12-15
       🏷️  work, urgent
  ⏳ 🟡 #2: Buy groceries
       📅 Due: 2024-12-31
       🏷️  shopping
  ✅ 🟢 #3: Read book chapter
```

## 📄 License

MIT License
