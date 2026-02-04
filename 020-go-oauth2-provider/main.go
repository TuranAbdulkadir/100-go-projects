package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// OAuth2 configuration
const (
	AuthCodeExpiry    = 10 * time.Minute
	AccessTokenExpiry = 1 * time.Hour
	RefreshTokenExpiry = 24 * time.Hour * 30
)

// User represents a user
type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`
	Email    string `json:"email"`
}

// Client represents an OAuth2 client
type Client struct {
	ID          string   `json:"client_id"`
	Secret      string   `json:"client_secret"`
	Name        string   `json:"name"`
	RedirectURI string   `json:"redirect_uri"`
	Scopes      []string `json:"scopes"`
}

// AuthCode represents an authorization code
type AuthCode struct {
	Code        string
	ClientID    string
	UserID      string
	RedirectURI string
	Scope       string
	ExpiresAt   time.Time
	CodeChallenge string // PKCE
	CodeChallengeMethod string
}

// Token represents an access/refresh token
type Token struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int       `json:"expires_in"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	Scope        string    `json:"scope,omitempty"`
}

// TokenData stores token metadata
type TokenData struct {
	Token     string
	UserID    string
	ClientID  string
	Scope     string
	ExpiresAt time.Time
	Type      string // access or refresh
}

// Store holds all data
type Store struct {
	Users        map[string]*User
	Clients      map[string]*Client
	AuthCodes    map[string]*AuthCode
	Tokens       map[string]*TokenData
	mu           sync.RWMutex
}

// NewStore creates a new store
func NewStore() *Store {
	store := &Store{
		Users:     make(map[string]*User),
		Clients:   make(map[string]*Client),
		AuthCodes: make(map[string]*AuthCode),
		Tokens:    make(map[string]*TokenData),
	}

	// Demo user
	store.Users["user1"] = &User{
		ID:       "user1",
		Username: "demo",
		Password: hashPassword("demo123"),
		Email:    "demo@example.com",
	}

	// Demo client
	store.Clients["client1"] = &Client{
		ID:          "client1",
		Secret:      "secret123",
		Name:        "Demo App",
		RedirectURI: "http://localhost:8080/callback",
		Scopes:      []string{"read", "write", "profile"},
	}

	return store
}

func hashPassword(password string) string {
	h := sha256.New()
	h.Write([]byte(password))
	return hex.EncodeToString(h.Sum(nil))
}

func generateToken(length int) string {
	bytes := make([]byte, length)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)[:length]
}

// Server handles OAuth2 requests
type Server struct {
	store *Store
}

func NewServer(store *Store) *Server {
	return &Server{store: store}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/oauth/authorize":
		s.handleAuthorize(w, r)
	case path == "/oauth/token" && r.Method == "POST":
		s.handleToken(w, r)
	case path == "/oauth/userinfo" && r.Method == "GET":
		s.handleUserInfo(w, r)
	case path == "/oauth/revoke" && r.Method == "POST":
		s.handleRevoke(w, r)
	case path == "/oauth/clients" && r.Method == "GET":
		s.handleListClients(w, r)
	case path == "/login" && r.Method == "POST":
		s.handleLoginSubmit(w, r)
	case path == "/callback":
		s.handleCallback(w, r)
	case path == "/":
		s.handleHome(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	clientID := r.URL.Query().Get("client_id")
	redirectURI := r.URL.Query().Get("redirect_uri")
	responseType := r.URL.Query().Get("response_type")
	scope := r.URL.Query().Get("scope")
	state := r.URL.Query().Get("state")
	codeChallenge := r.URL.Query().Get("code_challenge")
	codeChallengeMethod := r.URL.Query().Get("code_challenge_method")

	// Validate client
	s.store.mu.RLock()
	client, ok := s.store.Clients[clientID]
	s.store.mu.RUnlock()

	if !ok {
		http.Error(w, "Invalid client_id", http.StatusBadRequest)
		return
	}

	if responseType != "code" {
		http.Error(w, "Only 'code' response_type supported", http.StatusBadRequest)
		return
	}

	// Show login form
	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <title>OAuth2 Login</title>
    <style>
        body { font-family: Arial, sans-serif; background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%); min-height: 100vh; display: flex; justify-content: center; align-items: center; }
        .card { background: white; padding: 40px; border-radius: 15px; box-shadow: 0 10px 40px rgba(0,0,0,0.3); width: 400px; }
        h2 { color: #333; margin-bottom: 5px; }
        .app-name { color: #667eea; font-size: 14px; }
        input { width: 100%%; padding: 12px; margin: 10px 0; border: 1px solid #ddd; border-radius: 8px; box-sizing: border-box; }
        button { width: 100%%; padding: 15px; background: #667eea; color: white; border: none; border-radius: 8px; cursor: pointer; font-size: 16px; }
        button:hover { background: #5a6fd6; }
        .scopes { background: #f5f5f5; padding: 15px; border-radius: 8px; margin: 15px 0; }
        .scope { display: inline-block; background: #667eea; color: white; padding: 5px 10px; border-radius: 15px; margin: 3px; font-size: 12px; }
        .cancel { margin-top: 15px; text-align: center; }
        .cancel a { color: #999; text-decoration: none; }
    </style>
</head>
<body>
    <div class="card">
        <h2>🔐 Sign In</h2>
        <p class="app-name">%s wants to access your account</p>
        
        <div class="scopes">
            <strong>Requested permissions:</strong><br>
            %s
        </div>
        
        <form method="POST" action="/login">
            <input type="hidden" name="client_id" value="%s">
            <input type="hidden" name="redirect_uri" value="%s">
            <input type="hidden" name="scope" value="%s">
            <input type="hidden" name="state" value="%s">
            <input type="hidden" name="code_challenge" value="%s">
            <input type="hidden" name="code_challenge_method" value="%s">
            <input type="text" name="username" placeholder="Username" required>
            <input type="password" name="password" placeholder="Password" required>
            <button type="submit">Authorize</button>
        </form>
        
        <div class="cancel">
            <a href="%s?error=access_denied&state=%s">Cancel</a>
        </div>
        
        <p style="font-size: 12px; color: #999; margin-top: 20px;">Demo: username=demo, password=demo123</p>
    </div>
</body>
</html>`,
		client.Name,
		formatScopes(scope),
		clientID,
		redirectURI,
		scope,
		state,
		codeChallenge,
		codeChallengeMethod,
		redirectURI,
		state,
	)

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func formatScopes(scope string) string {
	scopes := strings.Split(scope, " ")
	html := ""
	for _, s := range scopes {
		if s != "" {
			html += fmt.Sprintf(`<span class="scope">%s</span>`, s)
		}
	}
	return html
}

func (s *Server) handleLoginSubmit(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	username := r.FormValue("username")
	password := r.FormValue("password")
	clientID := r.FormValue("client_id")
	redirectURI := r.FormValue("redirect_uri")
	scope := r.FormValue("scope")
	state := r.FormValue("state")
	codeChallenge := r.FormValue("code_challenge")
	codeChallengeMethod := r.FormValue("code_challenge_method")

	// Authenticate user
	var user *User
	s.store.mu.RLock()
	for _, u := range s.store.Users {
		if u.Username == username && u.Password == hashPassword(password) {
			user = u
			break
		}
	}
	s.store.mu.RUnlock()

	if user == nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Generate authorization code
	code := generateToken(32)
	authCode := &AuthCode{
		Code:        code,
		ClientID:    clientID,
		UserID:      user.ID,
		RedirectURI: redirectURI,
		Scope:       scope,
		ExpiresAt:   time.Now().Add(AuthCodeExpiry),
		CodeChallenge: codeChallenge,
		CodeChallengeMethod: codeChallengeMethod,
	}

	s.store.mu.Lock()
	s.store.AuthCodes[code] = authCode
	s.store.mu.Unlock()

	// Redirect with code
	redirect := fmt.Sprintf("%s?code=%s", redirectURI, code)
	if state != "" {
		redirect += "&state=" + state
	}

	http.Redirect(w, r, redirect, http.StatusFound)
}

func (s *Server) handleToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	grantType := r.FormValue("grant_type")

	switch grantType {
	case "authorization_code":
		s.handleAuthCodeGrant(w, r)
	case "refresh_token":
		s.handleRefreshTokenGrant(w, r)
	case "client_credentials":
		s.handleClientCredentialsGrant(w, r)
	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "unsupported_grant_type"})
	}
}

func (s *Server) handleAuthCodeGrant(w http.ResponseWriter, r *http.Request) {
	code := r.FormValue("code")
	clientID := r.FormValue("client_id")
	clientSecret := r.FormValue("client_secret")
	codeVerifier := r.FormValue("code_verifier")

	// Validate auth code
	s.store.mu.Lock()
	authCode, ok := s.store.AuthCodes[code]
	if ok {
		delete(s.store.AuthCodes, code)
	}
	s.store.mu.Unlock()

	if !ok || time.Now().After(authCode.ExpiresAt) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
		return
	}

	// Validate client
	s.store.mu.RLock()
	client, clientOK := s.store.Clients[clientID]
	s.store.mu.RUnlock()

	if !clientOK {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid_client"})
		return
	}

	// Verify PKCE or client secret
	if authCode.CodeChallenge != "" {
		// PKCE verification
		h := sha256.New()
		h.Write([]byte(codeVerifier))
		challenge := base64.RawURLEncoding.EncodeToString(h.Sum(nil))
		if challenge != authCode.CodeChallenge {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
			return
		}
	} else if client.Secret != clientSecret {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid_client"})
		return
	}

	// Generate tokens
	accessToken := generateToken(64)
	refreshToken := generateToken(64)

	s.store.mu.Lock()
	s.store.Tokens[accessToken] = &TokenData{
		Token:     accessToken,
		UserID:    authCode.UserID,
		ClientID:  clientID,
		Scope:     authCode.Scope,
		ExpiresAt: time.Now().Add(AccessTokenExpiry),
		Type:      "access",
	}
	s.store.Tokens[refreshToken] = &TokenData{
		Token:     refreshToken,
		UserID:    authCode.UserID,
		ClientID:  clientID,
		Scope:     authCode.Scope,
		ExpiresAt: time.Now().Add(RefreshTokenExpiry),
		Type:      "refresh",
	}
	s.store.mu.Unlock()

	json.NewEncoder(w).Encode(Token{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(AccessTokenExpiry.Seconds()),
		RefreshToken: refreshToken,
		Scope:        authCode.Scope,
	})
}

func (s *Server) handleRefreshTokenGrant(w http.ResponseWriter, r *http.Request) {
	refreshToken := r.FormValue("refresh_token")

	s.store.mu.Lock()
	tokenData, ok := s.store.Tokens[refreshToken]
	if ok && tokenData.Type == "refresh" && time.Now().Before(tokenData.ExpiresAt) {
		// Generate new access token
		accessToken := generateToken(64)
		s.store.Tokens[accessToken] = &TokenData{
			Token:     accessToken,
			UserID:    tokenData.UserID,
			ClientID:  tokenData.ClientID,
			Scope:     tokenData.Scope,
			ExpiresAt: time.Now().Add(AccessTokenExpiry),
			Type:      "access",
		}
		s.store.mu.Unlock()

		json.NewEncoder(w).Encode(Token{
			AccessToken: accessToken,
			TokenType:   "Bearer",
			ExpiresIn:   int(AccessTokenExpiry.Seconds()),
			Scope:       tokenData.Scope,
		})
		return
	}
	s.store.mu.Unlock()

	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
}

func (s *Server) handleClientCredentialsGrant(w http.ResponseWriter, r *http.Request) {
	clientID := r.FormValue("client_id")
	clientSecret := r.FormValue("client_secret")

	s.store.mu.RLock()
	client, ok := s.store.Clients[clientID]
	s.store.mu.RUnlock()

	if !ok || client.Secret != clientSecret {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid_client"})
		return
	}

	accessToken := generateToken(64)
	s.store.mu.Lock()
	s.store.Tokens[accessToken] = &TokenData{
		Token:     accessToken,
		ClientID:  clientID,
		Scope:     strings.Join(client.Scopes, " "),
		ExpiresAt: time.Now().Add(AccessTokenExpiry),
		Type:      "access",
	}
	s.store.mu.Unlock()

	json.NewEncoder(w).Encode(Token{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(AccessTokenExpiry.Seconds()),
		Scope:       strings.Join(client.Scopes, " "),
	})
}

func (s *Server) handleUserInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get token from header
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid_token"})
		return
	}

	token := strings.TrimPrefix(auth, "Bearer ")

	s.store.mu.RLock()
	tokenData, ok := s.store.Tokens[token]
	if !ok || tokenData.Type != "access" || time.Now().After(tokenData.ExpiresAt) {
		s.store.mu.RUnlock()
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid_token"})
		return
	}

	user := s.store.Users[tokenData.UserID]
	s.store.mu.RUnlock()

	if user == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "user_not_found"})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"sub":      user.ID,
		"username": user.Username,
		"email":    user.Email,
	})
}

func (s *Server) handleRevoke(w http.ResponseWriter, r *http.Request) {
	token := r.FormValue("token")

	s.store.mu.Lock()
	delete(s.store.Tokens, token)
	s.store.mu.Unlock()

	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleListClients(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	s.store.mu.RLock()
	clients := make([]*Client, 0)
	for _, c := range s.store.Clients {
		clients = append(clients, c)
	}
	s.store.mu.RUnlock()

	json.NewEncoder(w).Encode(clients)
}

func (s *Server) handleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	errParam := r.URL.Query().Get("error")

	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <title>OAuth2 Callback</title>
    <style>
        body { font-family: Arial, sans-serif; background: #f5f5f5; display: flex; justify-content: center; align-items: center; min-height: 100vh; }
        .card { background: white; padding: 40px; border-radius: 15px; box-shadow: 0 5px 20px rgba(0,0,0,0.1); text-align: center; }
        .success { color: #27ae60; }
        .error { color: #e74c3c; }
        code { background: #f0f0f0; padding: 10px 15px; border-radius: 5px; display: block; margin: 15px 0; word-break: break-all; }
    </style>
</head>
<body>
    <div class="card">
        %s
    </div>
</body>
</html>`,
		func() string {
			if errParam != "" {
				return fmt.Sprintf(`<h2 class="error">❌ Authorization Failed</h2><p>Error: %s</p>`, errParam)
			}
			return fmt.Sprintf(`<h2 class="success">✅ Authorization Successful!</h2>
<p>Authorization Code:</p><code>%s</code>
<p>State: %s</p>
<p>Now exchange this code for an access token.</p>`, code, state)
		}(),
	)

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Go OAuth2 Server</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        h1 { color: #667eea; }
        .card { background: #f5f5f5; padding: 20px; border-radius: 10px; margin: 20px 0; }
        code { background: #e0e0e0; padding: 2px 6px; border-radius: 3px; }
        a { color: #667eea; }
        button { background: #667eea; color: white; padding: 15px 30px; border: none; border-radius: 8px; cursor: pointer; font-size: 16px; }
    </style>
</head>
<body>
    <h1>🔐 Go OAuth2 Server</h1>
    
    <div class="card">
        <h3>📚 Endpoints</h3>
        <ul>
            <li><code>GET /oauth/authorize</code> - Authorization endpoint</li>
            <li><code>POST /oauth/token</code> - Token endpoint</li>
            <li><code>GET /oauth/userinfo</code> - User info endpoint</li>
            <li><code>POST /oauth/revoke</code> - Revoke token</li>
        </ul>
    </div>
    
    <div class="card">
        <h3>🧪 Try It</h3>
        <p>Demo Client: <code>client_id=client1</code>, <code>client_secret=secret123</code></p>
        <p>Demo User: <code>demo / demo123</code></p>
        <br>
        <a href="/oauth/authorize?client_id=client1&redirect_uri=http://localhost:8080/callback&response_type=code&scope=read profile&state=xyz">
            <button>🚀 Start OAuth2 Flow</button>
        </a>
    </div>
    
    <div class="card">
        <h3>📝 Supported Grant Types</h3>
        <ul>
            <li><strong>authorization_code</strong> - Standard OAuth2 flow</li>
            <li><strong>refresh_token</strong> - Token refresh</li>
            <li><strong>client_credentials</strong> - Machine-to-machine</li>
        </ul>
    </div>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func main() {
	store := NewStore()
	server := NewServer(store)

	addr := ":8080"
	fmt.Println("🔐 Go OAuth2 Provider")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /oauth/authorize - Authorization")
	fmt.Println("   POST /oauth/token     - Token exchange")
	fmt.Println("   GET  /oauth/userinfo  - User info")
	fmt.Println("   POST /oauth/revoke    - Revoke token")
	fmt.Println()
	fmt.Println("🧪 Demo: http://localhost:8080")
	fmt.Println("   Client: client1 / secret123")
	fmt.Println("   User: demo / demo123")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
