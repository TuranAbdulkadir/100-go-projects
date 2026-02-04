package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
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

// Credential represents a stored credential
type Credential struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Username    string    `json:"username"`
	Password    string    `json:"-"` // Never expose
	URL         string    `json:"url,omitempty"`
	Notes       string    `json:"notes,omitempty"`
	Category    string    `json:"category"`
	Favorite    bool      `json:"favorite"`
	CreatedAt   time.Time `json:"created_at"`
	ModifiedAt  time.Time `json:"modified_at"`
	LastAccessed time.Time `json:"last_accessed,omitempty"`
}

// Vault represents a password vault
type Vault struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Credentials  map[string]*Credential
	Locked       bool          `json:"locked"`
	MasterKey    []byte        `json:"-"`
	CreatedAt    time.Time     `json:"created_at"`
	LastUnlocked time.Time     `json:"last_unlocked,omitempty"`
}

// PasswordStrength represents password strength
type PasswordStrength struct {
	Score       int      `json:"score"` // 0-100
	Level       string   `json:"level"` // weak, fair, good, strong, excellent
	Suggestions []string `json:"suggestions,omitempty"`
}

// PasswordVault manages password vaults
type PasswordVault struct {
	vaults     map[string]*Vault
	mu         sync.RWMutex
	vaultID    int
	credID     int
}

// NewPasswordVault creates a new password vault
func NewPasswordVault() *PasswordVault {
	return &PasswordVault{
		vaults: make(map[string]*Vault),
	}
}

// CreateVault creates a new vault
func (pv *PasswordVault) CreateVault(name, masterPassword string) (*Vault, error) {
	pv.mu.Lock()
	defer pv.mu.Unlock()

	// Hash master password for key derivation
	key := sha256.Sum256([]byte(masterPassword))

	pv.vaultID++
	vault := &Vault{
		ID:          fmt.Sprintf("vault_%d", pv.vaultID),
		Name:        name,
		Credentials: make(map[string]*Credential),
		Locked:      false,
		MasterKey:   key[:],
		CreatedAt:   time.Now(),
		LastUnlocked: time.Now(),
	}

	pv.vaults[vault.ID] = vault
	return vault, nil
}

// UnlockVault unlocks a vault
func (pv *PasswordVault) UnlockVault(vaultID, masterPassword string) error {
	pv.mu.Lock()
	defer pv.mu.Unlock()

	vault, ok := pv.vaults[vaultID]
	if !ok {
		return fmt.Errorf("vault not found")
	}

	key := sha256.Sum256([]byte(masterPassword))
	if string(key[:]) != string(vault.MasterKey) {
		return fmt.Errorf("invalid master password")
	}

	vault.Locked = false
	vault.LastUnlocked = time.Now()
	return nil
}

// LockVault locks a vault
func (pv *PasswordVault) LockVault(vaultID string) {
	pv.mu.Lock()
	defer pv.mu.Unlock()

	if vault, ok := pv.vaults[vaultID]; ok {
		vault.Locked = true
	}
}

// AddCredential adds a credential to vault
func (pv *PasswordVault) AddCredential(vaultID string, cred *Credential) (*Credential, error) {
	pv.mu.Lock()
	defer pv.mu.Unlock()

	vault, ok := pv.vaults[vaultID]
	if !ok {
		return nil, fmt.Errorf("vault not found")
	}

	if vault.Locked {
		return nil, fmt.Errorf("vault is locked")
	}

	pv.credID++
	cred.ID = fmt.Sprintf("cred_%d", pv.credID)
	cred.CreatedAt = time.Now()
	cred.ModifiedAt = time.Now()

	// Encrypt password
	encryptedPwd, err := pv.encrypt(cred.Password, vault.MasterKey)
	if err != nil {
		return nil, err
	}
	cred.Password = encryptedPwd

	vault.Credentials[cred.ID] = cred
	return cred, nil
}

// GetCredential retrieves a credential with decrypted password
func (pv *PasswordVault) GetCredential(vaultID, credID string) (*Credential, string, error) {
	pv.mu.Lock()
	defer pv.mu.Unlock()

	vault, ok := pv.vaults[vaultID]
	if !ok {
		return nil, "", fmt.Errorf("vault not found")
	}

	if vault.Locked {
		return nil, "", fmt.Errorf("vault is locked")
	}

	cred, ok := vault.Credentials[credID]
	if !ok {
		return nil, "", fmt.Errorf("credential not found")
	}

	// Decrypt password
	password, err := pv.decrypt(cred.Password, vault.MasterKey)
	if err != nil {
		return nil, "", err
	}

	cred.LastAccessed = time.Now()
	return cred, password, nil
}

// ListCredentials lists all credentials in a vault (without passwords)
func (pv *PasswordVault) ListCredentials(vaultID string) ([]*Credential, error) {
	pv.mu.RLock()
	defer pv.mu.RUnlock()

	vault, ok := pv.vaults[vaultID]
	if !ok {
		return nil, fmt.Errorf("vault not found")
	}

	if vault.Locked {
		return nil, fmt.Errorf("vault is locked")
	}

	result := make([]*Credential, 0, len(vault.Credentials))
	for _, c := range vault.Credentials {
		result = append(result, c)
	}
	return result, nil
}

// DeleteCredential deletes a credential
func (pv *PasswordVault) DeleteCredential(vaultID, credID string) error {
	pv.mu.Lock()
	defer pv.mu.Unlock()

	vault, ok := pv.vaults[vaultID]
	if !ok {
		return fmt.Errorf("vault not found")
	}

	if vault.Locked {
		return fmt.Errorf("vault is locked")
	}

	delete(vault.Credentials, credID)
	return nil
}

// GeneratePassword generates a random password
func (pv *PasswordVault) GeneratePassword(length int, includeSymbols bool) string {
	chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	if includeSymbols {
		chars += "!@#$%^&*()_+-=[]{}|;:,.<>?"
	}

	password := make([]byte, length)
	charLen := len(chars)

	for i := range password {
		b := make([]byte, 1)
		rand.Read(b)
		password[i] = chars[int(b[0])%charLen]
	}

	return string(password)
}

// CheckPasswordStrength checks password strength
func (pv *PasswordVault) CheckPasswordStrength(password string) *PasswordStrength {
	score := 0
	suggestions := []string{}

	// Length
	if len(password) >= 8 {
		score += 20
	} else {
		suggestions = append(suggestions, "Use at least 8 characters")
	}
	if len(password) >= 12 {
		score += 10
	}
	if len(password) >= 16 {
		score += 10
	}

	// Character types
	hasLower := false
	hasUpper := false
	hasDigit := false
	hasSymbol := false

	for _, c := range password {
		switch {
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= '0' && c <= '9':
			hasDigit = true
		default:
			hasSymbol = true
		}
	}

	if hasLower {
		score += 15
	} else {
		suggestions = append(suggestions, "Add lowercase letters")
	}
	if hasUpper {
		score += 15
	} else {
		suggestions = append(suggestions, "Add uppercase letters")
	}
	if hasDigit {
		score += 15
	} else {
		suggestions = append(suggestions, "Add numbers")
	}
	if hasSymbol {
		score += 15
	} else {
		suggestions = append(suggestions, "Add symbols")
	}

	level := "weak"
	switch {
	case score >= 90:
		level = "excellent"
	case score >= 70:
		level = "strong"
	case score >= 50:
		level = "good"
	case score >= 30:
		level = "fair"
	}

	return &PasswordStrength{
		Score:       score,
		Level:       level,
		Suggestions: suggestions,
	}
}

// encrypt encrypts data with AES-GCM
func (pv *PasswordVault) encrypt(plaintext string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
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

// decrypt decrypts data with AES-GCM
func (pv *PasswordVault) decrypt(ciphertext string, key []byte) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]

	plaintext, err := aesGCM.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// ListVaults lists all vaults
func (pv *PasswordVault) ListVaults() []*Vault {
	pv.mu.RLock()
	defer pv.mu.RUnlock()

	result := make([]*Vault, 0, len(pv.vaults))
	for _, v := range pv.vaults {
		// Don't expose credentials in list
		vaultCopy := &Vault{
			ID:           v.ID,
			Name:         v.Name,
			Locked:       v.Locked,
			CreatedAt:    v.CreatedAt,
			LastUnlocked: v.LastUnlocked,
		}
		result = append(result, vaultCopy)
	}
	return result
}

// Server handles HTTP requests
type Server struct {
	vault *PasswordVault
}

func NewServer(vault *PasswordVault) *Server {
	return &Server{vault: vault}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/vaults" && r.Method == "GET":
		s.handleListVaults(w, r)
	case path == "/api/vaults" && r.Method == "POST":
		s.handleCreateVault(w, r)
	case strings.HasPrefix(path, "/api/vaults/") && strings.HasSuffix(path, "/unlock") && r.Method == "POST":
		s.handleUnlock(w, r)
	case strings.HasPrefix(path, "/api/vaults/") && strings.HasSuffix(path, "/lock") && r.Method == "POST":
		s.handleLock(w, r)
	case strings.HasSuffix(path, "/credentials") && r.Method == "GET":
		s.handleListCredentials(w, r)
	case strings.HasSuffix(path, "/credentials") && r.Method == "POST":
		s.handleAddCredential(w, r)
	case path == "/api/generate" && r.Method == "GET":
		s.handleGenerate(w, r)
	case path == "/api/strength" && r.Method == "POST":
		s.handleStrength(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListVaults(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.vault.ListVaults())
}

func (s *Server) handleCreateVault(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name           string `json:"name"`
		MasterPassword string `json:"master_password"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	vault, err := s.vault.CreateVault(input.Name, input.MasterPassword)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(vault)
}

func (s *Server) handleUnlock(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	vaultID := parts[3]

	var input struct {
		MasterPassword string `json:"master_password"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if err := s.vault.UnlockVault(vaultID, input.MasterPassword); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Unlocked"})
}

func (s *Server) handleLock(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	vaultID := parts[3]
	s.vault.LockVault(vaultID)
	json.NewEncoder(w).Encode(map[string]string{"message": "Locked"})
}

func (s *Server) handleListCredentials(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	vaultID := parts[3]

	creds, err := s.vault.ListCredentials(vaultID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(creds)
}

func (s *Server) handleAddCredential(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	vaultID := parts[3]

	var cred Credential
	json.NewDecoder(r.Body).Decode(&cred)

	result, err := s.vault.AddCredential(vaultID, &cred)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(result)
}

func (s *Server) handleGenerate(w http.ResponseWriter, r *http.Request) {
	password := s.vault.GeneratePassword(16, true)
	json.NewEncoder(w).Encode(map[string]string{"password": password})
}

func (s *Server) handleStrength(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.vault.CheckPasswordStrength(input.Password))
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Password Vault</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#9b59b6}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#9b59b6;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.danger{background:#e74c3c}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460}
.strength{padding:5px 10px;border-radius:5px;display:inline-block}
.weak{background:#e74c3c}.fair{background:#f39c12}.good{background:#3498db}.strong{background:#27ae60}.excellent{background:#9b59b6}
</style>
</head>
<body>
<h1>🔒 Go Password Vault</h1>
<div class="card">
<h3>🔐 Create Vault</h3>
<input id="vaultName" placeholder="Vault name" value="My Vault">
<input id="masterPwd" type="password" placeholder="Master password" value="master123">
<button onclick="createVault()">Create</button>
</div>
<div class="card">
<h3>🔑 Password Generator</h3>
<button onclick="generate()">Generate</button>
<input id="generated" readonly style="width:300px">
<span id="strength" class="strength"></span>
</div>
<div class="card">
<h3>📋 Vaults</h3>
<table id="vaults"><tr><th>Name</th><th>Status</th><th>Created</th></tr></table>
</div>
<script>
async function loadData(){
    const vaults=await(await fetch('/api/vaults')).json();
    document.getElementById('vaults').innerHTML='<tr><th>Name</th><th>Status</th><th>Created</th></tr>'+
        (vaults||[]).map(v=>'<tr><td>'+v.name+'</td><td>'+(v.locked?'🔒 Locked':'🔓 Unlocked')+'</td><td>'+new Date(v.created_at).toLocaleDateString()+'</td></tr>').join('');
}
async function createVault(){
    await fetch('/api/vaults',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('vaultName').value,master_password:document.getElementById('masterPwd').value})});loadData();
}
async function generate(){
    const res=await(await fetch('/api/generate')).json();
    document.getElementById('generated').value=res.password;
    const str=await(await fetch('/api/strength',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({password:res.password})})).json();
    document.getElementById('strength').textContent=str.level+' ('+str.score+')';
    document.getElementById('strength').className='strength '+str.level;
}
loadData();
</script>
</body>
</html>`)
}

func main() {
	vault := NewPasswordVault()

	// Create demo vault
	v, _ := vault.CreateVault("Personal", "master123")
	vault.AddCredential(v.ID, &Credential{
		Title:    "Gmail",
		Username: "user@gmail.com",
		Password: "gmail-password-123",
		URL:      "https://gmail.com",
		Category: "Email",
	})
	vault.AddCredential(v.ID, &Credential{
		Title:    "GitHub",
		Username: "developer",
		Password: "github-secret-456",
		URL:      "https://github.com",
		Category: "Development",
	})

	server := NewServer(vault)

	addr := ":8080"
	fmt.Println("🔒 Go Password Vault")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET/POST /api/vaults - List/Create")
	fmt.Println("   POST /api/vaults/:id/unlock - Unlock")
	fmt.Println("   POST /api/vaults/:id/lock - Lock")
	fmt.Println("   GET  /api/generate - Generate password")
	fmt.Println("   POST /api/strength - Check strength")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
