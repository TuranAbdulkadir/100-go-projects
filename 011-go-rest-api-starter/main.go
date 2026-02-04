package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// User represents a user entity
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// APIResponse is a standard API response wrapper
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// Meta contains pagination and other metadata
type Meta struct {
	Total   int `json:"total,omitempty"`
	Page    int `json:"page,omitempty"`
	PerPage int `json:"per_page,omitempty"`
}

// Store is an in-memory data store
type Store struct {
	users  map[int64]*User
	nextID int64
	mu     sync.RWMutex
}

// NewStore creates a new store
func NewStore() *Store {
	return &Store{
		users:  make(map[int64]*User),
		nextID: 1,
	}
}

// CreateUser creates a new user
func (s *Store) CreateUser(name, email string) *User {
	s.mu.Lock()
	defer s.mu.Unlock()

	user := &User{
		ID:        s.nextID,
		Name:      name,
		Email:     email,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	s.users[s.nextID] = user
	s.nextID++
	return user
}

// GetUser retrieves a user by ID
func (s *Store) GetUser(id int64) *User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.users[id]
}

// GetAllUsers retrieves all users
func (s *Store) GetAllUsers() []*User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]*User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}
	return users
}

// UpdateUser updates a user
func (s *Store) UpdateUser(id int64, name, email string) *User {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[id]
	if !exists {
		return nil
	}

	if name != "" {
		user.Name = name
	}
	if email != "" {
		user.Email = email
	}
	user.UpdatedAt = time.Now()
	return user
}

// DeleteUser deletes a user
func (s *Store) DeleteUser(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[id]; !exists {
		return false
	}
	delete(s.users, id)
	return true
}

// Router handles HTTP routing
type Router struct {
	store *Store
}

// NewRouter creates a new router
func NewRouter(store *Store) *Router {
	return &Router{store: store}
}

// ServeHTTP implements http.Handler
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Content-Type", "application/json")

	if req.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Log request
	start := time.Now()
	defer func() {
		log.Printf("%s %s %v", req.Method, req.URL.Path, time.Since(start))
	}()

	// Route requests
	path := strings.TrimSuffix(req.URL.Path, "/")

	switch {
	case path == "/api/health":
		r.handleHealth(w, req)
	case path == "/api/users":
		r.handleUsers(w, req)
	case strings.HasPrefix(path, "/api/users/"):
		r.handleUser(w, req)
	default:
		r.sendError(w, http.StatusNotFound, "Endpoint not found")
	}
}

func (r *Router) handleHealth(w http.ResponseWriter, req *http.Request) {
	if req.Method != "GET" {
		r.sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	r.sendSuccess(w, http.StatusOK, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"version":   "1.0.0",
	}, nil)
}

func (r *Router) handleUsers(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case "GET":
		users := r.store.GetAllUsers()
		r.sendSuccess(w, http.StatusOK, users, &Meta{Total: len(users)})

	case "POST":
		var input struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
			r.sendError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}

		if input.Name == "" || input.Email == "" {
			r.sendError(w, http.StatusBadRequest, "Name and email are required")
			return
		}

		user := r.store.CreateUser(input.Name, input.Email)
		r.sendSuccess(w, http.StatusCreated, user, nil)

	default:
		r.sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (r *Router) handleUser(w http.ResponseWriter, req *http.Request) {
	// Extract user ID from path
	idStr := strings.TrimPrefix(req.URL.Path, "/api/users/")
	idStr = strings.TrimSuffix(idStr, "/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		r.sendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	switch req.Method {
	case "GET":
		user := r.store.GetUser(id)
		if user == nil {
			r.sendError(w, http.StatusNotFound, "User not found")
			return
		}
		r.sendSuccess(w, http.StatusOK, user, nil)

	case "PUT":
		var input struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
			r.sendError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}

		user := r.store.UpdateUser(id, input.Name, input.Email)
		if user == nil {
			r.sendError(w, http.StatusNotFound, "User not found")
			return
		}
		r.sendSuccess(w, http.StatusOK, user, nil)

	case "DELETE":
		if !r.store.DeleteUser(id) {
			r.sendError(w, http.StatusNotFound, "User not found")
			return
		}
		r.sendSuccess(w, http.StatusOK, map[string]string{"message": "User deleted"}, nil)

	default:
		r.sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (r *Router) sendSuccess(w http.ResponseWriter, status int, data interface{}, meta *Meta) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	})
}

func (r *Router) sendError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(APIResponse{
		Success: false,
		Error:   message,
	})
}

func main() {
	store := NewStore()
	router := NewRouter(store)

	// Seed some data
	store.CreateUser("John Doe", "john@example.com")
	store.CreateUser("Jane Smith", "jane@example.com")
	store.CreateUser("Bob Wilson", "bob@example.com")

	addr := ":8080"
	fmt.Println("🚀 Go REST API Starter")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("📡 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET    /api/health       - Health check")
	fmt.Println("   GET    /api/users        - List all users")
	fmt.Println("   POST   /api/users        - Create user")
	fmt.Println("   GET    /api/users/:id    - Get user")
	fmt.Println("   PUT    /api/users/:id    - Update user")
	fmt.Println("   DELETE /api/users/:id    - Delete user")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, router))
}
