package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

// Model is the base interface for all models
type Model interface {
	TableName() string
}

// BaseModel provides common fields
type BaseModel struct {
	ID        int64     `json:"id" db:"id" pk:"true" auto:"true"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// User model
type User struct {
	BaseModel
	Name     string `json:"name" db:"name"`
	Email    string `json:"email" db:"email" unique:"true"`
	Password string `json:"-" db:"password"`
	Active   bool   `json:"active" db:"active"`
}

func (u User) TableName() string { return "users" }

// Post model
type Post struct {
	BaseModel
	Title    string `json:"title" db:"title"`
	Content  string `json:"content" db:"content"`
	AuthorID int64  `json:"author_id" db:"author_id" fk:"users.id"`
	Author   *User  `json:"author,omitempty" db:"-"`
}

func (p Post) TableName() string { return "posts" }

// ORM provides database operations
type ORM struct {
	db *sql.DB
}

// NewORM creates a new ORM instance
func NewORM(dsn string) (*ORM, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &ORM{db: db}, nil
}

// Close closes the database connection
func (o *ORM) Close() error {
	return o.db.Close()
}

// Migrate creates tables for models
func (o *ORM) Migrate(models ...Model) error {
	for _, model := range models {
		if err := o.createTable(model); err != nil {
			return err
		}
	}
	return nil
}

func (o *ORM) createTable(model Model) error {
	tableName := model.TableName()
	t := reflect.TypeOf(model)

	var columns []string
	var constraints []string

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Handle embedded BaseModel
		if field.Type.Kind() == reflect.Struct && field.Anonymous {
			for j := 0; j < field.Type.NumField(); j++ {
				subField := field.Type.Field(j)
				if col := o.fieldToColumn(subField); col != "" {
					columns = append(columns, col)
				}
			}
			continue
		}

		dbTag := field.Tag.Get("db")
		if dbTag == "" || dbTag == "-" {
			continue
		}

		if col := o.fieldToColumn(field); col != "" {
			columns = append(columns, col)
		}

		if field.Tag.Get("fk") != "" {
			ref := field.Tag.Get("fk")
			parts := strings.Split(ref, ".")
			if len(parts) == 2 {
				constraints = append(constraints,
					fmt.Sprintf("FOREIGN KEY (%s) REFERENCES %s(%s)", dbTag, parts[0], parts[1]))
			}
		}
	}

	query := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n  %s", tableName, strings.Join(columns, ",\n  "))
	if len(constraints) > 0 {
		query += ",\n  " + strings.Join(constraints, ",\n  ")
	}
	query += "\n)"

	_, err := o.db.Exec(query)
	return err
}

func (o *ORM) fieldToColumn(field reflect.StructField) string {
	dbTag := field.Tag.Get("db")
	if dbTag == "" || dbTag == "-" {
		return ""
	}

	var sqlType string
	switch field.Type.Kind() {
	case reflect.Int, reflect.Int64:
		sqlType = "BIGINT"
	case reflect.Int32:
		sqlType = "INTEGER"
	case reflect.String:
		sqlType = "VARCHAR(255)"
	case reflect.Bool:
		sqlType = "BOOLEAN DEFAULT FALSE"
	case reflect.Float64:
		sqlType = "DOUBLE PRECISION"
	default:
		if field.Type == reflect.TypeOf(time.Time{}) {
			sqlType = "TIMESTAMP DEFAULT CURRENT_TIMESTAMP"
		} else {
			return ""
		}
	}

	col := fmt.Sprintf("%s %s", dbTag, sqlType)

	if field.Tag.Get("pk") == "true" {
		col += " PRIMARY KEY"
	}
	if field.Tag.Get("auto") == "true" {
		col = fmt.Sprintf("%s SERIAL PRIMARY KEY", dbTag)
	}
	if field.Tag.Get("unique") == "true" {
		col += " UNIQUE"
	}

	return col
}

// Create inserts a new record
func (o *ORM) Create(model Model) error {
	t := reflect.TypeOf(model)
	v := reflect.ValueOf(model)

	if t.Kind() == reflect.Ptr {
		t = t.Elem()
		v = v.Elem()
	}

	var columns []string
	var placeholders []string
	var values []interface{}
	idx := 1

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Handle embedded BaseModel
		if field.Type.Kind() == reflect.Struct && field.Anonymous {
			for j := 0; j < field.Type.NumField(); j++ {
				subField := field.Type.Field(j)
				dbTag := subField.Tag.Get("db")
				if dbTag == "" || dbTag == "-" || subField.Tag.Get("auto") == "true" {
					continue
				}
				if dbTag == "created_at" || dbTag == "updated_at" {
					columns = append(columns, dbTag)
					placeholders = append(placeholders, "CURRENT_TIMESTAMP")
					continue
				}
			}
			continue
		}

		dbTag := field.Tag.Get("db")
		if dbTag == "" || dbTag == "-" || field.Tag.Get("auto") == "true" {
			continue
		}

		columns = append(columns, dbTag)
		placeholders = append(placeholders, fmt.Sprintf("$%d", idx))
		values = append(values, v.Field(i).Interface())
		idx++
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s) RETURNING id",
		model.TableName(),
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)

	var id int64
	err := o.db.QueryRow(query, values...).Scan(&id)
	if err != nil {
		return err
	}

	// Set ID on model if it's a pointer
	modelValue := reflect.ValueOf(model)
	if modelValue.Kind() == reflect.Ptr {
		baseModel := modelValue.Elem().FieldByName("BaseModel")
		if baseModel.IsValid() {
			idField := baseModel.FieldByName("ID")
			if idField.CanSet() {
				idField.SetInt(id)
			}
		}
	}

	return nil
}

// Find retrieves a record by ID
func (o *ORM) Find(model Model, id int64) error {
	query := fmt.Sprintf("SELECT * FROM %s WHERE id = $1", model.TableName())
	return o.queryRow(query, model, id)
}

// FindAll retrieves all records
func (o *ORM) FindAll(model Model) ([]map[string]interface{}, error) {
	query := fmt.Sprintf("SELECT * FROM %s", model.TableName())
	return o.queryAll(query)
}

// Where retrieves records matching conditions
func (o *ORM) Where(model Model, conditions map[string]interface{}) ([]map[string]interface{}, error) {
	var whereClauses []string
	var values []interface{}
	idx := 1

	for col, val := range conditions {
		whereClauses = append(whereClauses, fmt.Sprintf("%s = $%d", col, idx))
		values = append(values, val)
		idx++
	}

	query := fmt.Sprintf("SELECT * FROM %s WHERE %s",
		model.TableName(), strings.Join(whereClauses, " AND "))

	return o.queryAllWithArgs(query, values...)
}

// Update updates a record
func (o *ORM) Update(model Model, id int64, updates map[string]interface{}) error {
	var setClauses []string
	var values []interface{}
	idx := 1

	for col, val := range updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, idx))
		values = append(values, val)
		idx++
	}

	setClauses = append(setClauses, "updated_at = CURRENT_TIMESTAMP")
	values = append(values, id)

	query := fmt.Sprintf("UPDATE %s SET %s WHERE id = $%d",
		model.TableName(), strings.Join(setClauses, ", "), idx)

	_, err := o.db.Exec(query, values...)
	return err
}

// Delete removes a record
func (o *ORM) Delete(model Model, id int64) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE id = $1", model.TableName())
	_, err := o.db.Exec(query, id)
	return err
}

// Raw executes a raw SQL query
func (o *ORM) Raw(query string, args ...interface{}) ([]map[string]interface{}, error) {
	return o.queryAllWithArgs(query, args...)
}

func (o *ORM) queryRow(query string, model Model, args ...interface{}) error {
	rows, err := o.db.Query(query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	if !rows.Next() {
		return sql.ErrNoRows
	}

	columns, _ := rows.Columns()
	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))

	for i := range columns {
		valuePtrs[i] = &values[i]
	}

	return rows.Scan(valuePtrs...)
}

func (o *ORM) queryAll(query string) ([]map[string]interface{}, error) {
	return o.queryAllWithArgs(query)
}

func (o *ORM) queryAllWithArgs(query string, args ...interface{}) ([]map[string]interface{}, error) {
	rows, err := o.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, _ := rows.Columns()
	var results []map[string]interface{}

	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range columns {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = values[i]
		}
		results = append(results, row)
	}

	return results, nil
}

// Server handles HTTP requests
type Server struct {
	orm *ORM
}

func NewServer(orm *ORM) *Server {
	return &Server{orm: orm}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/users" && r.Method == "GET":
		s.handleListUsers(w, r)
	case path == "/api/users" && r.Method == "POST":
		s.handleCreateUser(w, r)
	case strings.HasPrefix(path, "/api/users/") && r.Method == "GET":
		s.handleGetUser(w, r)
	case strings.HasPrefix(path, "/api/users/") && r.Method == "PUT":
		s.handleUpdateUser(w, r)
	case strings.HasPrefix(path, "/api/users/") && r.Method == "DELETE":
		s.handleDeleteUser(w, r)
	case path == "/api/query" && r.Method == "POST":
		s.handleRawQuery(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.orm.FindAll(User{})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(users)
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if err := s.orm.Create(&user); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (s *Server) handleGetUser(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	results, err := s.orm.Where(User{}, map[string]interface{}{"id": id})
	if err != nil || len(results) == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "User not found"})
		return
	}

	json.NewEncoder(w).Encode(results[0])
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if err := s.orm.Update(User{}, id, updates); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Updated"})
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	if err := s.orm.Delete(User{}, id); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
}

func (s *Server) handleRawQuery(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Query string        `json:"query"`
		Args  []interface{} `json:"args"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	results, err := s.orm.Raw(input.Query, input.Args...)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(results)
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go PostgreSQL ORM</title></head>
<body style="font-family:Arial;max-width:800px;margin:50px auto;padding:20px">
<h1>🐘 Go PostgreSQL ORM</h1>
<p>A lightweight ORM for PostgreSQL with model definition, migrations, and CRUD operations.</p>
<h2>API Endpoints</h2>
<ul>
<li>GET /api/users - List users</li>
<li>POST /api/users - Create user</li>
<li>GET /api/users/:id - Get user</li>
<li>PUT /api/users/:id - Update user</li>
<li>DELETE /api/users/:id - Delete user</li>
<li>POST /api/query - Execute raw SQL</li>
</ul>
</body>
</html>`)
}

func main() {
	// Connection string (update with your credentials)
	dsn := "postgres://postgres:password@localhost:5432/orm_test?sslmode=disable"

	fmt.Println("🐘 Go PostgreSQL ORM")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Println()
	fmt.Println("Note: This requires a PostgreSQL database.")
	fmt.Println("Update the DSN in main.go to connect.")
	fmt.Println()
	fmt.Println("DSN Format: postgres://user:pass@host:5432/dbname?sslmode=disable")
	fmt.Println()

	orm, err := NewORM(dsn)
	if err != nil {
		log.Printf("⚠️  Database connection failed: %v", err)
		log.Println("Running in demo mode without database...")
		
		// Run without database for demo
		fmt.Println()
		fmt.Printf("🌐 Server: http://localhost:8080\n")
		fmt.Println("Press Ctrl+C to stop")
		log.Fatal(http.ListenAndServe(":8080", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Database not connected. Update DSN in main.go",
				"dsn_format": "postgres://user:pass@host:5432/dbname?sslmode=disable",
			})
		})))
		return
	}
	defer orm.Close()

	// Auto-migrate tables
	if err := orm.Migrate(User{}, Post{}); err != nil {
		log.Printf("Migration error: %v", err)
	}

	server := NewServer(orm)

	fmt.Printf("🌐 Server running on http://localhost:8080\n")
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(":8080", server))
}
