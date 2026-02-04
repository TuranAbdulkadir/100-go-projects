package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Secret represents a stored secret
type Secret struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Path        string            `json:"path"` // e.g., "app/database/password"
	Value       string            `json:"-"`    // Never expose in JSON
	Version     int               `json:"version"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	ExpiresAt   time.Time         `json:"expires_at,omitempty"`
	AccessCount int               `json:"access_count"`
}

// SecretVersion represents a historical version
type SecretVersion struct {
	Version   int       `json:"version"`
	Value     string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

// Policy represents an access policy
type Policy struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Paths       []string `json:"paths"` // Allowed path patterns
	Permissions []string `json:"permissions"` // read, write, delete
}

// SecretsManager manages secrets with encryption
type SecretsManager struct {
	secrets    map[string]*Secret // path -> secret
	versions   map[string][]*SecretVersion
	policies   map[string]*Policy
	key        []byte // Encryption key
	mu         sync.RWMutex
	secretID   int
	policyID   int
}

// NewSecretsManager creates a new secrets manager
func NewSecretsManager(encryptionKey string) *SecretsManager {
	// Derive 32-byte key from string
	key := make([]byte, 32)
	copy(key, []byte(encryptionKey))

	return &SecretsManager{
		secrets:  make(map[string]*Secret),
		versions: make(map[string][]*SecretVersion),
		policies: make(map[string]*Policy),
		key:      key,
	}
}

// encrypt encrypts plaintext using AES-GCM
func (sm *SecretsManager) encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(sm.key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decrypt decrypts ciphertext using AES-GCM
func (sm *SecretsManager) decrypt(ciphertext string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(sm.key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// CreateSecret creates a new secret
func (sm *SecretsManager) CreateSecret(path, value string, metadata map[string]string, ttl time.Duration) (*Secret, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Encrypt the value
	encrypted, err := sm.encrypt(value)
	if err != nil {
		return nil, err
	}

	sm.secretID++
	secret := &Secret{
		ID:        fmt.Sprintf("sec_%d", sm.secretID),
		Name:      pathName(path),
		Path:      path,
		Value:     encrypted,
		Version:   1,
		Metadata:  metadata,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if ttl > 0 {
		secret.ExpiresAt = time.Now().Add(ttl)
	}

	sm.secrets[path] = secret

	// Store version
	sm.versions[path] = []*SecretVersion{{
		Version:   1,
		Value:     encrypted,
		CreatedAt: time.Now(),
	}}

	return secret, nil
}

// GetSecret retrieves a secret
func (sm *SecretsManager) GetSecret(path string) (string, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	secret, ok := sm.secrets[path]
	if !ok {
		return "", fmt.Errorf("secret not found: %s", path)
	}

	// Check expiration
	if !secret.ExpiresAt.IsZero() && time.Now().After(secret.ExpiresAt) {
		return "", fmt.Errorf("secret expired: %s", path)
	}

	secret.AccessCount++

	// Decrypt
	return sm.decrypt(secret.Value)
}

// UpdateSecret updates a secret value
func (sm *SecretsManager) UpdateSecret(path, value string) (*Secret, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	secret, ok := sm.secrets[path]
	if !ok {
		return nil, fmt.Errorf("secret not found: %s", path)
	}

	// Encrypt new value
	encrypted, err := sm.encrypt(value)
	if err != nil {
		return nil, err
	}

	secret.Value = encrypted
	secret.Version++
	secret.UpdatedAt = time.Now()

	// Add version
	sm.versions[path] = append(sm.versions[path], &SecretVersion{
		Version:   secret.Version,
		Value:     encrypted,
		CreatedAt: time.Now(),
	})

	return secret, nil
}

// DeleteSecret deletes a secret
func (sm *SecretsManager) DeleteSecret(path string) bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, ok := sm.secrets[path]; ok {
		delete(sm.secrets, path)
		delete(sm.versions, path)
		return true
	}
	return false
}

// ListSecrets lists all secrets (without values)
func (sm *SecretsManager) ListSecrets(prefix string) []*Secret {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	result := []*Secret{}
	for path, secret := range sm.secrets {
		if prefix == "" || strings.HasPrefix(path, prefix) {
			result = append(result, secret)
		}
	}
	return result
}

// GetVersions returns version history for a secret
func (sm *SecretsManager) GetVersions(path string) []*SecretVersion {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.versions[path]
}

// CreatePolicy creates an access policy
func (sm *SecretsManager) CreatePolicy(name string, paths, permissions []string) *Policy {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.policyID++
	policy := &Policy{
		ID:          fmt.Sprintf("pol_%d", sm.policyID),
		Name:        name,
		Paths:       paths,
		Permissions: permissions,
	}

	sm.policies[policy.ID] = policy
	return policy
}

// GetStats returns manager statistics
func (sm *SecretsManager) GetStats() map[string]interface{} {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	totalVersions := 0
	for _, v := range sm.versions {
		totalVersions += len(v)
	}

	expired := 0
	for _, s := range sm.secrets {
		if !s.ExpiresAt.IsZero() && time.Now().After(s.ExpiresAt) {
			expired++
		}
	}

	return map[string]interface{}{
		"total_secrets":  len(sm.secrets),
		"total_versions": totalVersions,
		"total_policies": len(sm.policies),
		"expired":        expired,
	}
}

// pathName extracts the name from a path
func pathName(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return path
}

// Server handles HTTP requests
type Server struct {
	manager *SecretsManager
}

func NewServer(manager *SecretsManager) *Server {
	return &Server{manager: manager}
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
	case path == "/api/secrets" && r.Method == "GET":
		s.handleList(w, r)
	case path == "/api/secrets" && r.Method == "POST":
		s.handleCreate(w, r)
	case strings.HasPrefix(path, "/api/secrets/") && r.Method == "GET":
		s.handleGet(w, r)
	case strings.HasPrefix(path, "/api/secrets/") && r.Method == "PUT":
		s.handleUpdate(w, r)
	case strings.HasPrefix(path, "/api/secrets/") && r.Method == "DELETE":
		s.handleDelete(w, r)
	case path == "/api/policies" && r.Method == "POST":
		s.handleCreatePolicy(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	prefix := r.URL.Query().Get("prefix")
	json.NewEncoder(w).Encode(s.manager.ListSecrets(prefix))
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Path     string            `json:"path"`
		Value    string            `json:"value"`
		Metadata map[string]string `json:"metadata"`
		TTL      int               `json:"ttl"` // seconds
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	secret, err := s.manager.CreateSecret(input.Path, input.Value, input.Metadata, time.Duration(input.TTL)*time.Second)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(secret)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/secrets/")

	value, err := s.manager.GetSecret(path)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"path":  path,
		"value": value,
	})
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/secrets/")

	var input struct {
		Value string `json:"value"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	secret, err := s.manager.UpdateSecret(path, input.Value)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(secret)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/secrets/")

	if s.manager.DeleteSecret(path) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleCreatePolicy(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name        string   `json:"name"`
		Paths       []string `json:"paths"`
		Permissions []string `json:"permissions"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	policy := s.manager.CreatePolicy(input.Name, input.Paths, input.Permissions)
	json.NewEncoder(w).Encode(policy)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.manager.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Secrets Manager</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#ffd700}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px;width:200px}
button{padding:10px 20px;background:#ffd700;color:#1a1a2e;border:none;border-radius:5px;cursor:pointer;margin:5px;font-weight:bold}
.danger{background:#e74c3c;color:white}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#ffd700}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460}
</style>
</head>
<body>
<h1>🔐 Go Secrets Manager</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Create Secret</h3>
<input id="path" placeholder="Path (e.g., app/db/pass)" value="app/database/password">
<input id="value" placeholder="Value" type="password" value="super-secret-123">
<button onclick="createSecret()">Create</button>
</div>
<div class="card">
<h3>🔍 Get Secret</h3>
<input id="getPath" placeholder="Path" value="app/database/password">
<button onclick="getSecret()">Get</button>
<pre id="result"></pre>
</div>
<div class="card">
<h3>📋 Secrets</h3>
<table id="secrets"><tr><th>Path</th><th>Version</th><th>Updated</th><th>Actions</th></tr></table>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_secrets+'</h3>Secrets</div>'+
        '<div class="stat"><h3>'+stats.total_versions+'</h3>Versions</div>'+
        '<div class="stat"><h3>'+stats.total_policies+'</h3>Policies</div>'+
        '<div class="stat"><h3>'+stats.expired+'</h3>Expired</div>';
    const secrets=await(await fetch('/api/secrets')).json();
    document.getElementById('secrets').innerHTML='<tr><th>Path</th><th>Version</th><th>Updated</th><th>Actions</th></tr>'+
        (secrets||[]).map(s=>'<tr><td>'+s.path+'</td><td>v'+s.version+'</td><td>'+new Date(s.updated_at).toLocaleString()+'</td><td><button class="danger" onclick="deleteSecret(\''+s.path+'\')">Delete</button></td></tr>').join('');
}
async function createSecret(){
    await fetch('/api/secrets',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        path:document.getElementById('path').value,value:document.getElementById('value').value})});loadData();
}
async function getSecret(){
    const res=await fetch('/api/secrets/'+document.getElementById('getPath').value);
    document.getElementById('result').textContent=JSON.stringify(await res.json(),null,2);
}
async function deleteSecret(path){await fetch('/api/secrets/'+path,{method:'DELETE'});loadData();}
loadData();setInterval(loadData,5000);
</script>
</body>
</html>`)
}

func main() {
	manager := NewSecretsManager("my-super-secret-encryption-key!")

	// Create demo secrets
	manager.CreateSecret("app/database/password", "postgres-secret-123", nil, 0)
	manager.CreateSecret("app/database/host", "db.example.com:5432", nil, 0)
	manager.CreateSecret("app/api/key", "sk_live_1234567890abcdef", map[string]string{"env": "production"}, 0)
	manager.CreateSecret("app/jwt/secret", "jwt-signing-key-very-secret", nil, 0)

	// Create demo policy
	manager.CreatePolicy("database-read", []string{"app/database/*"}, []string{"read"})

	server := NewServer(manager)

	addr := ":8080"
	fmt.Println("🔐 Go Secrets Manager")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET    /api/secrets      - List secrets")
	fmt.Println("   POST   /api/secrets      - Create secret")
	fmt.Println("   GET    /api/secrets/:path - Get secret")
	fmt.Println("   PUT    /api/secrets/:path - Update")
	fmt.Println("   DELETE /api/secrets/:path - Delete")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
