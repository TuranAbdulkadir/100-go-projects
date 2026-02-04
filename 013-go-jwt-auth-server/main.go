package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	SecretKey     = "your-256-bit-secret-key-here-32b" // In production, use environment variable
	TokenDuration = 24 * time.Hour
)

// Claims represents JWT claims
type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Exp      int64  `json:"exp"`
	Iat      int64  `json:"iat"`
}

// User represents a user
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"` // Never expose password
	Email    string `json:"email"`
	Role     string `json:"role"`
}

// UserStore stores users
type UserStore struct {
	users  map[string]*User
	nextID int64
	mu     sync.RWMutex
}

// NewUserStore creates a new user store
func NewUserStore() *UserStore {
	store := &UserStore{
		users:  make(map[string]*User),
		nextID: 1,
	}
	// Add demo user
	store.Register("admin", "admin123", "admin@example.com", "admin")
	store.Register("user", "user123", "user@example.com", "user")
	return store
}

// Register registers a new user
func (s *UserStore) Register(username, password, email, role string) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[username]; exists {
		return nil, fmt.Errorf("username already exists")
	}

	user := &User{
		ID:       s.nextID,
		Username: username,
		Password: hashPassword(password),
		Email:    email,
		Role:     role,
	}
	s.users[username] = user
	s.nextID++
	return user, nil
}

// Authenticate authenticates a user
func (s *UserStore) Authenticate(username, password string) *User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[username]
	if !exists {
		return nil
	}

	if user.Password != hashPassword(password) {
		return nil
	}

	return user
}

// GetUser gets a user by username
func (s *UserStore) GetUser(username string) *User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.users[username]
}

func hashPassword(password string) string {
	h := sha256.New()
	h.Write([]byte(password))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// JWT functions

// base64URLEncode encodes data to base64url format
func base64URLEncode(data []byte) string {
	return strings.TrimRight(base64.URLEncoding.EncodeToString(data), "=")
}

// base64URLDecode decodes base64url data
func base64URLDecode(s string) ([]byte, error) {
	// Add padding if necessary
	switch len(s) % 4 {
	case 2:
		s += "=="
	case 3:
		s += "="
	}
	return base64.URLEncoding.DecodeString(s)
}

// GenerateToken generates a JWT token
func GenerateToken(user *User) (string, error) {
	header := map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	}

	now := time.Now()
	claims := Claims{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
		Role:     user.Role,
		Iat:      now.Unix(),
		Exp:      now.Add(TokenDuration).Unix(),
	}

	// Encode header
	headerJSON, _ := json.Marshal(header)
	headerB64 := base64URLEncode(headerJSON)

	// Encode claims
	claimsJSON, _ := json.Marshal(claims)
	claimsB64 := base64URLEncode(claimsJSON)

	// Create signature
	message := headerB64 + "." + claimsB64
	h := hmac.New(sha256.New, []byte(SecretKey))
	h.Write([]byte(message))
	signature := base64URLEncode(h.Sum(nil))

	return message + "." + signature, nil
}

// VerifyToken verifies and parses a JWT token
func VerifyToken(token string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid token format")
	}

	// Verify signature
	message := parts[0] + "." + parts[1]
	h := hmac.New(sha256.New, []byte(SecretKey))
	h.Write([]byte(message))
	expectedSignature := base64URLEncode(h.Sum(nil))

	if parts[2] != expectedSignature {
		return nil, fmt.Errorf("invalid signature")
	}

	// Decode claims
	claimsJSON, err := base64URLDecode(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid claims encoding")
	}

	var claims Claims
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		return nil, fmt.Errorf("invalid claims format")
	}

	// Check expiration
	if time.Now().Unix() > claims.Exp {
		return nil, fmt.Errorf("token expired")
	}

	return &claims, nil
}

// Server handles HTTP requests
type Server struct {
	store *UserStore
}

// NewServer creates a new server
func NewServer(store *UserStore) *Server {
	return &Server{store: store}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/register" && r.Method == "POST":
		s.handleRegister(w, r)
	case path == "/api/login" && r.Method == "POST":
		s.handleLogin(w, r)
	case path == "/api/refresh" && r.Method == "POST":
		s.handleRefresh(w, r)
	case path == "/api/profile" && r.Method == "GET":
		s.handleProfile(w, r)
	case path == "/api/admin" && r.Method == "GET":
		s.handleAdmin(w, r)
	default:
		s.sendError(w, http.StatusNotFound, "Endpoint not found")
	}
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		s.sendError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if input.Username == "" || input.Password == "" || input.Email == "" {
		s.sendError(w, http.StatusBadRequest, "All fields are required")
		return
	}

	user, err := s.store.Register(input.Username, input.Password, input.Email, "user")
	if err != nil {
		s.sendError(w, http.StatusConflict, err.Error())
		return
	}

	token, _ := GenerateToken(user)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"user":    user,
		"token":   token,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		s.sendError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	user := s.store.Authenticate(input.Username, input.Password)
	if user == nil {
		s.sendError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	token, _ := GenerateToken(user)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"user":    user,
		"token":   token,
		"expires": time.Now().Add(TokenDuration).Format(time.RFC3339),
	})
}

func (s *Server) handleRefresh(w http.ResponseWriter, r *http.Request) {
	claims := s.requireAuth(w, r)
	if claims == nil {
		return
	}

	user := s.store.GetUser(claims.Username)
	if user == nil {
		s.sendError(w, http.StatusUnauthorized, "User not found")
		return
	}

	token, _ := GenerateToken(user)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"token":   token,
		"expires": time.Now().Add(TokenDuration).Format(time.RFC3339),
	})
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	claims := s.requireAuth(w, r)
	if claims == nil {
		return
	}

	user := s.store.GetUser(claims.Username)
	if user == nil {
		s.sendError(w, http.StatusNotFound, "User not found")
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"user":    user,
	})
}

func (s *Server) handleAdmin(w http.ResponseWriter, r *http.Request) {
	claims := s.requireAuth(w, r)
	if claims == nil {
		return
	}

	if claims.Role != "admin" {
		s.sendError(w, http.StatusForbidden, "Admin access required")
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Welcome to admin area!",
		"admin":   claims.Username,
	})
}

func (s *Server) requireAuth(w http.ResponseWriter, r *http.Request) *Claims {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		s.sendError(w, http.StatusUnauthorized, "Authorization header required")
		return nil
	}

	if !strings.HasPrefix(authHeader, "Bearer ") {
		s.sendError(w, http.StatusUnauthorized, "Bearer token required")
		return nil
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := VerifyToken(token)
	if err != nil {
		s.sendError(w, http.StatusUnauthorized, err.Error())
		return nil
	}

	return claims
}

func (s *Server) sendError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   message,
	})
}

func main() {
	store := NewUserStore()
	server := NewServer(store)

	addr := ":8080"
	fmt.Println("🔐 Go JWT Auth Server")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/register  - Register new user")
	fmt.Println("   POST /api/login     - Login and get token")
	fmt.Println("   POST /api/refresh   - Refresh token")
	fmt.Println("   GET  /api/profile   - Get user profile (auth required)")
	fmt.Println("   GET  /api/admin     - Admin only endpoint")
	fmt.Println()
	fmt.Println("👤 Demo Users:")
	fmt.Println("   admin / admin123 (admin role)")
	fmt.Println("   user / user123 (user role)")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
