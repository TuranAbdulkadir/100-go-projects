package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Task represents a todo item
type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Priority    string    `json:"priority"`
	Status      string    `json:"status"`
	Tags        []string  `json:"tags,omitempty"`
	DueDate     string    `json:"due_date,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TaskManager manages todo tasks
type TaskManager struct {
	Tasks    []Task `json:"tasks"`
	NextID   int    `json:"next_id"`
	FilePath string `json:"-"`
}

// NewTaskManager creates a new task manager
func NewTaskManager(filePath string) *TaskManager {
	tm := &TaskManager{
		Tasks:    []Task{},
		NextID:   1,
		FilePath: filePath,
	}
	tm.Load()
	return tm
}

// Load loads tasks from file
func (tm *TaskManager) Load() error {
	data, err := os.ReadFile(tm.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, tm)
}

// Save saves tasks to file
func (tm *TaskManager) Save() error {
	dir := filepath.Dir(tm.FilePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(tm, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(tm.FilePath, data, 0644)
}

// Add adds a new task
func (tm *TaskManager) Add(title, description, priority string, tags []string, dueDate string) *Task {
	task := Task{
		ID:          tm.NextID,
		Title:       title,
		Description: description,
		Priority:    priority,
		Status:      "pending",
		Tags:        tags,
		DueDate:     dueDate,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	tm.Tasks = append(tm.Tasks, task)
	tm.NextID++
	tm.Save()
	return &task
}

// List returns filtered tasks
func (tm *TaskManager) List(status, priority, tag string) []Task {
	var filtered []Task
	for _, task := range tm.Tasks {
		if status != "" && task.Status != status {
			continue
		}
		if priority != "" && task.Priority != priority {
			continue
		}
		if tag != "" && !contains(task.Tags, tag) {
			continue
		}
		filtered = append(filtered, task)
	}
	return filtered
}

// Complete marks a task as completed
func (tm *TaskManager) Complete(id int) bool {
	for i := range tm.Tasks {
		if tm.Tasks[i].ID == id {
			tm.Tasks[i].Status = "completed"
			tm.Tasks[i].UpdatedAt = time.Now()
			tm.Save()
			return true
		}
	}
	return false
}

// Delete removes a task
func (tm *TaskManager) Delete(id int) bool {
	for i := range tm.Tasks {
		if tm.Tasks[i].ID == id {
			tm.Tasks = append(tm.Tasks[:i], tm.Tasks[i+1:]...)
			tm.Save()
			return true
		}
	}
	return false
}

// Update updates a task
func (tm *TaskManager) Update(id int, title, description, priority, dueDate string) bool {
	for i := range tm.Tasks {
		if tm.Tasks[i].ID == id {
			if title != "" {
				tm.Tasks[i].Title = title
			}
			if description != "" {
				tm.Tasks[i].Description = description
			}
			if priority != "" {
				tm.Tasks[i].Priority = priority
			}
			if dueDate != "" {
				tm.Tasks[i].DueDate = dueDate
			}
			tm.Tasks[i].UpdatedAt = time.Now()
			tm.Save()
			return true
		}
	}
	return false
}

// Stats returns task statistics
func (tm *TaskManager) Stats() map[string]int {
	stats := map[string]int{
		"total":     len(tm.Tasks),
		"pending":   0,
		"completed": 0,
		"high":      0,
		"medium":    0,
		"low":       0,
	}
	for _, task := range tm.Tasks {
		stats[task.Status]++
		stats[task.Priority]++
	}
	return stats
}

// GetOverdue returns overdue tasks
func (tm *TaskManager) GetOverdue() []Task {
	var overdue []Task
	now := time.Now().Format("2006-01-02")
	for _, task := range tm.Tasks {
		if task.DueDate != "" && task.DueDate < now && task.Status == "pending" {
			overdue = append(overdue, task)
		}
	}
	return overdue
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// PriorityIcon returns emoji for priority level
func PriorityIcon(priority string) string {
	switch priority {
	case "high":
		return "🔴"
	case "medium":
		return "🟡"
	case "low":
		return "🟢"
	default:
		return "⚪"
	}
}

// StatusIcon returns emoji for status
func StatusIcon(status string) string {
	switch status {
	case "completed":
		return "✅"
	case "pending":
		return "⏳"
	default:
		return "📋"
	}
}

func printTask(task Task) {
	fmt.Printf("  %s %s #%d: %s\n", StatusIcon(task.Status), PriorityIcon(task.Priority), task.ID, task.Title)
	if task.Description != "" {
		fmt.Printf("       📝 %s\n", task.Description)
	}
	if task.DueDate != "" {
		fmt.Printf("       📅 Due: %s\n", task.DueDate)
	}
	if len(task.Tags) > 0 {
		fmt.Printf("       🏷️  %s\n", strings.Join(task.Tags, ", "))
	}
}

func printHelp() {
	fmt.Println(`📋 Go Todo CLI - Task Management

Commands:
  add      Add a new task
  list     List tasks (with filters)
  done     Mark task as completed
  delete   Delete a task
  update   Update a task
  stats    Show statistics
  overdue  Show overdue tasks

Usage:
  go-todo-cli add "Task title" [-d description] [-p priority] [-t tags] [--due date]
  go-todo-cli list [-s status] [-p priority] [-t tag]
  go-todo-cli done <id>
  go-todo-cli delete <id>
  go-todo-cli update <id> [-title "New title"] [-d description] [-p priority]
  go-todo-cli stats
  go-todo-cli overdue

Options:
  -p, --priority   Priority: high, medium, low (default: medium)
  -d, --desc       Task description
  -t, --tags       Comma-separated tags
  -s, --status     Filter by status: pending, completed
  --due            Due date (YYYY-MM-DD format)

Examples:
  go-todo-cli add "Buy groceries" -p high -t shopping --due 2024-12-31
  go-todo-cli list -s pending -p high
  go-todo-cli done 1`)
}

func main() {
	homeDir, _ := os.UserHomeDir()
	dataFile := filepath.Join(homeDir, ".go-todo", "tasks.json")

	if len(os.Args) < 2 {
		printHelp()
		return
	}

	tm := NewTaskManager(dataFile)
	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("❌ Error: Task title required")
			return
		}
		title := os.Args[2]
		fs := flag.NewFlagSet("add", flag.ExitOnError)
		desc := fs.String("d", "", "Description")
		priority := fs.String("p", "medium", "Priority")
		tags := fs.String("t", "", "Tags (comma-separated)")
		due := fs.String("due", "", "Due date")
		fs.Parse(os.Args[3:])

		var tagList []string
		if *tags != "" {
			tagList = strings.Split(*tags, ",")
		}

		task := tm.Add(title, *desc, *priority, tagList, *due)
		fmt.Printf("✅ Task #%d added: %s\n", task.ID, task.Title)

	case "list":
		fs := flag.NewFlagSet("list", flag.ExitOnError)
		status := fs.String("s", "", "Status filter")
		priority := fs.String("p", "", "Priority filter")
		tag := fs.String("t", "", "Tag filter")
		fs.Parse(os.Args[2:])

		tasks := tm.List(*status, *priority, *tag)
		if len(tasks) == 0 {
			fmt.Println("📭 No tasks found")
			return
		}

		// Sort by priority
		sort.Slice(tasks, func(i, j int) bool {
			order := map[string]int{"high": 0, "medium": 1, "low": 2}
			return order[tasks[i].Priority] < order[tasks[j].Priority]
		})

		fmt.Printf("\n📋 Tasks (%d)\n", len(tasks))
		fmt.Println(strings.Repeat("─", 50))
		for _, task := range tasks {
			printTask(task)
		}

	case "done":
		if len(os.Args) < 3 {
			fmt.Println("❌ Error: Task ID required")
			return
		}
		var id int
		fmt.Sscanf(os.Args[2], "%d", &id)
		if tm.Complete(id) {
			fmt.Printf("✅ Task #%d marked as completed\n", id)
		} else {
			fmt.Printf("❌ Task #%d not found\n", id)
		}

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("❌ Error: Task ID required")
			return
		}
		var id int
		fmt.Sscanf(os.Args[2], "%d", &id)
		if tm.Delete(id) {
			fmt.Printf("🗑️ Task #%d deleted\n", id)
		} else {
			fmt.Printf("❌ Task #%d not found\n", id)
		}

	case "update":
		if len(os.Args) < 3 {
			fmt.Println("❌ Error: Task ID required")
			return
		}
		var id int
		fmt.Sscanf(os.Args[2], "%d", &id)
		fs := flag.NewFlagSet("update", flag.ExitOnError)
		title := fs.String("title", "", "New title")
		desc := fs.String("d", "", "New description")
		priority := fs.String("p", "", "New priority")
		due := fs.String("due", "", "New due date")
		fs.Parse(os.Args[3:])

		if tm.Update(id, *title, *desc, *priority, *due) {
			fmt.Printf("✏️ Task #%d updated\n", id)
		} else {
			fmt.Printf("❌ Task #%d not found\n", id)
		}

	case "stats":
		stats := tm.Stats()
		fmt.Println("\n📊 Task Statistics")
		fmt.Println(strings.Repeat("─", 30))
		fmt.Printf("  📋 Total:     %d\n", stats["total"])
		fmt.Printf("  ⏳ Pending:   %d\n", stats["pending"])
		fmt.Printf("  ✅ Completed: %d\n", stats["completed"])
		fmt.Println()
		fmt.Printf("  🔴 High:   %d\n", stats["high"])
		fmt.Printf("  🟡 Medium: %d\n", stats["medium"])
		fmt.Printf("  🟢 Low:    %d\n", stats["low"])

	case "overdue":
		overdue := tm.GetOverdue()
		if len(overdue) == 0 {
			fmt.Println("🎉 No overdue tasks!")
			return
		}
		fmt.Printf("\n⚠️ Overdue Tasks (%d)\n", len(overdue))
		fmt.Println(strings.Repeat("─", 50))
		for _, task := range overdue {
			printTask(task)
		}

	default:
		printHelp()
	}
}
