package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// User represents a user with 2FA
type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	Secret      string    `json:"-"` // Base32 encoded secret
	Enabled     bool      `json:"enabled"`
	Verified    bool      `json:"verified"`
	BackupCodes []string  `json:"-"` // Backup codes
	CreatedAt   time.Time `json:"created_at"`
	LastUsed    time.Time `json:"last_used,omitempty"`
}

// TOTPConfig holds TOTP configuration
type TOTPConfig struct {
	Digits   int    `json:"digits"`
	Period   int    `json:"period"`
	Algorithm string `json:"algorithm"`
	Issuer   string `json:"issuer"`
}

// SetupResponse contains 2FA setup info
type SetupResponse struct {
	Secret      string   `json:"secret"`
	QRCodeURL   string   `json:"qr_code_url"`
	BackupCodes []string `json:"backup_codes"`
}

// Authenticator manages 2FA
type Authenticator struct {
	users   map[string]*User
	config  *TOTPConfig
	mu      sync.RWMutex
	userID  int
}

// NewAuthenticator creates a new authenticator
func NewAuthenticator() *Authenticator {
	return &Authenticator{
		users: make(map[string]*User),
		config: &TOTPConfig{
			Digits:    6,
			Period:    30,
			Algorithm: "SHA1",
			Issuer:    "GoAuth",
		},
	}
}

// RegisterUser registers a new user for 2FA
func (a *Authenticator) RegisterUser(username string) (*User, *SetupResponse, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Check if user already exists
	for _, u := range a.users {
		if u.Username == username {
			return nil, nil, fmt.Errorf("user already exists")
		}
	}

	// Generate secret
	secret, err := a.generateSecret(20)
	if err != nil {
		return nil, nil, err
	}

	// Generate backup codes
	backupCodes := a.generateBackupCodes(8)

	a.userID++
	user := &User{
		ID:          fmt.Sprintf("user_%d", a.userID),
		Username:    username,
		Secret:      secret,
		Enabled:     true,
		Verified:    false,
		BackupCodes: backupCodes,
		CreatedAt:   time.Now(),
	}

	a.users[user.ID] = user

	// Generate QR Code URL (Google Charts API format)
	qrURL := a.generateQRCodeURL(username, secret)

	return user, &SetupResponse{
		Secret:      secret,
		QRCodeURL:   qrURL,
		BackupCodes: backupCodes,
	}, nil
}

// generateSecret generates a random base32 secret
func (a *Authenticator) generateSecret(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(bytes), nil
}

// generateBackupCodes generates backup recovery codes
func (a *Authenticator) generateBackupCodes(count int) []string {
	codes := make([]string, count)
	for i := 0; i < count; i++ {
		bytes := make([]byte, 4)
		rand.Read(bytes)
		codes[i] = fmt.Sprintf("%08X", bytes)
	}
	return codes
}

// generateQRCodeURL generates otpauth URL for QR code
func (a *Authenticator) generateQRCodeURL(username, secret string) string {
	otpauth := fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&algorithm=%s&digits=%d&period=%d",
		url.PathEscape(a.config.Issuer),
		url.PathEscape(username),
		secret,
		url.QueryEscape(a.config.Issuer),
		a.config.Algorithm,
		a.config.Digits,
		a.config.Period,
	)
	return otpauth
}

// VerifyTOTP verifies a TOTP code
func (a *Authenticator) VerifyTOTP(userID, code string) (bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	user, ok := a.users[userID]
	if !ok {
		return false, fmt.Errorf("user not found")
	}

	if !user.Enabled {
		return false, fmt.Errorf("2FA not enabled")
	}

	// Check current, previous, and next time windows
	now := time.Now().Unix()
	for _, offset := range []int64{-1, 0, 1} {
		counter := (now / int64(a.config.Period)) + offset
		expectedCode := a.generateTOTP(user.Secret, counter)
		if code == expectedCode {
			user.LastUsed = time.Now()
			if !user.Verified {
				user.Verified = true
			}
			return true, nil
		}
	}

	return false, nil
}

// VerifyBackupCode verifies and consumes a backup code
func (a *Authenticator) VerifyBackupCode(userID, code string) (bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	user, ok := a.users[userID]
	if !ok {
		return false, fmt.Errorf("user not found")
	}

	for i, bc := range user.BackupCodes {
		if bc == code {
			// Remove used backup code
			user.BackupCodes = append(user.BackupCodes[:i], user.BackupCodes[i+1:]...)
			user.LastUsed = time.Now()
			return true, nil
		}
	}

	return false, nil
}

// generateTOTP generates a TOTP code for given counter
func (a *Authenticator) generateTOTP(secret string, counter int64) string {
	// Decode secret
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		return ""
	}

	// Convert counter to bytes (big-endian)
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(counter))

	// HMAC-SHA1
	h := hmac.New(sha1.New, key)
	h.Write(buf)
	hash := h.Sum(nil)

	// Dynamic truncation
	offset := hash[len(hash)-1] & 0x0f
	code := int32(hash[offset]&0x7f)<<24 |
		int32(hash[offset+1]&0xff)<<16 |
		int32(hash[offset+2]&0xff)<<8 |
		int32(hash[offset+3]&0xff)

	// Modulo to get desired digits
	otp := code % 1000000
	return fmt.Sprintf("%06d", otp)
}

// GetCurrentCode gets current TOTP code (for demo/testing)
func (a *Authenticator) GetCurrentCode(userID string) (string, int, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	user, ok := a.users[userID]
	if !ok {
		return "", 0, fmt.Errorf("user not found")
	}

	now := time.Now().Unix()
	counter := now / int64(a.config.Period)
	remaining := int(a.config.Period) - int(now%int64(a.config.Period))

	return a.generateTOTP(user.Secret, counter), remaining, nil
}

// DisableTOTP disables 2FA for a user
func (a *Authenticator) DisableTOTP(userID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	user, ok := a.users[userID]
	if !ok {
		return fmt.Errorf("user not found")
	}

	user.Enabled = false
	return nil
}

// ListUsers lists all users
func (a *Authenticator) ListUsers() []*User {
	a.mu.RLock()
	defer a.mu.RUnlock()

	result := make([]*User, 0, len(a.users))
	for _, u := range a.users {
		result = append(result, u)
	}
	return result
}

// Server handles HTTP requests
type Server struct {
	auth *Authenticator
}

func NewServer(auth *Authenticator) *Server {
	return &Server{auth: auth}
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
	case path == "/api/users" && r.Method == "GET":
		s.handleListUsers(w, r)
	case path == "/api/register" && r.Method == "POST":
		s.handleRegister(w, r)
	case path == "/api/verify" && r.Method == "POST":
		s.handleVerify(w, r)
	case path == "/api/verify-backup" && r.Method == "POST":
		s.handleVerifyBackup(w, r)
	case strings.HasPrefix(path, "/api/users/") && strings.HasSuffix(path, "/code") && r.Method == "GET":
		s.handleGetCode(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.auth.ListUsers())
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	user, setup, err := s.auth.RegisterUser(input.Username)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"user":  user,
		"setup": setup,
	})
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	var input struct {
		UserID string `json:"user_id"`
		Code   string `json:"code"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	valid, err := s.auth.VerifyTOTP(input.UserID, input.Code)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]bool{"valid": valid})
}

func (s *Server) handleVerifyBackup(w http.ResponseWriter, r *http.Request) {
	var input struct {
		UserID string `json:"user_id"`
		Code   string `json:"code"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	valid, err := s.auth.VerifyBackupCode(input.UserID, input.Code)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]bool{"valid": valid})
}

func (s *Server) handleGetCode(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	userID := parts[3]

	code, remaining, err := s.auth.GetCurrentCode(userID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":      code,
		"remaining": remaining,
	})
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go 2FA Authenticator</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#e91e63}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#e91e63;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.code{font-size:48px;font-family:monospace;letter-spacing:10px;color:#e91e63;background:#0f3460;padding:20px;border-radius:10px;text-align:center}
.timer{font-size:14px;color:#95a5a6;text-align:center}
.valid{color:#27ae60}.invalid{color:#e74c3c}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460}
</style>
</head>
<body>
<h1>🔐 Go 2FA Authenticator</h1>
<div class="card">
<h3>📝 Register User</h3>
<input id="username" placeholder="Username" value="john.doe">
<button onclick="register()">Register</button>
</div>
<div class="card">
<h3>🔢 Current Code</h3>
<div class="code" id="currentCode">------</div>
<div class="timer" id="timer">Expires in: --s</div>
</div>
<div class="card">
<h3>✅ Verify Code</h3>
<select id="userSelect"></select>
<input id="code" placeholder="6-digit code" maxlength="6">
<button onclick="verify()">Verify</button>
<span id="result"></span>
</div>
<div class="card">
<h3>👥 Registered Users</h3>
<table id="users"><tr><th>Username</th><th>Enabled</th><th>Verified</th><th>Last Used</th></tr></table>
</div>
<div class="card" id="setupInfo" style="display:none">
<h3>🔑 Setup Info</h3>
<p><strong>Secret:</strong> <code id="secret"></code></p>
<p><strong>QR URL:</strong> <a id="qrurl" href="#" target="_blank">Open</a></p>
<p><strong>Backup Codes:</strong> <code id="backups"></code></p>
</div>
<script>
let currentUser=null;
async function loadData(){
    const users=await(await fetch('/api/users')).json();
    document.getElementById('users').innerHTML='<tr><th>Username</th><th>Enabled</th><th>Verified</th><th>Last Used</th></tr>'+
        (users||[]).map(u=>'<tr><td>'+u.username+'</td><td>'+(u.enabled?'✅':'❌')+'</td><td>'+(u.verified?'✅':'❌')+'</td><td>'+(u.last_used?new Date(u.last_used).toLocaleString():'-')+'</td></tr>').join('');
    document.getElementById('userSelect').innerHTML=(users||[]).map(u=>'<option value="'+u.id+'">'+u.username+'</option>').join('');
    if(users&&users.length>0&&!currentUser)currentUser=users[0].id;
}
async function register(){
    const res=await(await fetch('/api/register',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({username:document.getElementById('username').value})})).json();
    if(res.setup){
        currentUser=res.user.id;
        document.getElementById('setupInfo').style.display='block';
        document.getElementById('secret').textContent=res.setup.secret;
        document.getElementById('qrurl').href=res.setup.qr_code_url;
        document.getElementById('backups').textContent=res.setup.backup_codes.join(', ');
    }
    loadData();
}
async function verify(){
    const res=await(await fetch('/api/verify',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        user_id:document.getElementById('userSelect').value,code:document.getElementById('code').value})})).json();
    document.getElementById('result').textContent=res.valid?'✅ Valid':'❌ Invalid';
    document.getElementById('result').className=res.valid?'valid':'invalid';
    loadData();
}
async function updateCode(){
    if(!currentUser)return;
    try{
        const res=await(await fetch('/api/users/'+currentUser+'/code')).json();
        document.getElementById('currentCode').textContent=res.code;
        document.getElementById('timer').textContent='Expires in: '+res.remaining+'s';
    }catch(e){}
}
loadData();setInterval(updateCode,1000);
</script>
</body>
</html>`)
}

func main() {
	auth := NewAuthenticator()
	server := NewServer(auth)

	// Register demo user
	auth.RegisterUser("demo@example.com")

	addr := ":8080"
	fmt.Println("🔐 Go 2FA Authenticator")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/register     - Register user")
	fmt.Println("   POST /api/verify       - Verify TOTP")
	fmt.Println("   POST /api/verify-backup- Verify backup")
	fmt.Println("   GET  /api/users/:id/code - Get current code")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
