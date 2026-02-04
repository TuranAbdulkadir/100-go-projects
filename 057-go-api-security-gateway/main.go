package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// SecurityPolicy represents API security rules
type SecurityPolicy struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Enabled         bool     `json:"enabled"`
	RateLimit       int      `json:"rate_limit"`       // requests per minute
	AllowedMethods  []string `json:"allowed_methods"`
	AllowedOrigins  []string `json:"allowed_origins"`
	RequireAuth     bool     `json:"require_auth"`
	AuthType        string   `json:"auth_type"` // api_key, jwt, oauth
	IPWhitelist     []string `json:"ip_whitelist,omitempty"`
	IPBlacklist     []string `json:"ip_blacklist,omitempty"`
	PathPrefix      string   `json:"path_prefix"`
}

// APIKey represents an API key
type APIKey struct {
	ID        string    `json:"id"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	Scopes    []string  `json:"scopes"`
	Enabled   bool      `json:"enabled"`
	RateLimit int       `json:"rate_limit"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	LastUsed  time.Time `json:"last_used,omitempty"`
	UsageCount int64    `json:"usage_count"`
}

// RequestLog represents a logged request
type RequestLog struct {
	ID         string    `json:"id"`
	Timestamp  time.Time `json:"timestamp"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	StatusCode int       `json:"status_code"`
	ClientIP   string    `json:"client_ip"`
	APIKeyID   string    `json:"api_key_id,omitempty"`
	Duration   int64     `json:"duration_ms"`
	Blocked    bool      `json:"blocked"`
	Reason     string    `json:"reason,omitempty"`
}

// RateLimiter tracks request rates
type RateLimiter struct {
	requests map[string][]time.Time
	mu       sync.Mutex
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		requests: make(map[string][]time.Time),
	}
}

func (rl *RateLimiter) Allow(key string, limit int) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-time.Minute)

	// Clean old requests
	validRequests := []time.Time{}
	for _, t := range rl.requests[key] {
		if t.After(cutoff) {
			validRequests = append(validRequests, t)
		}
	}

	if len(validRequests) >= limit {
		return false
	}

	validRequests = append(validRequests, now)
	rl.requests[key] = validRequests
	return true
}

// SecurityGateway is the API security gateway
type SecurityGateway struct {
	policies    map[string]*SecurityPolicy
	apiKeys     map[string]*APIKey
	logs        []*RequestLog
	rateLimiter *RateLimiter
	mu          sync.RWMutex
	policyID    int
	keyID       int
	logID       int64
}

// NewSecurityGateway creates a new gateway
func NewSecurityGateway() *SecurityGateway {
	sg := &SecurityGateway{
		policies:    make(map[string]*SecurityPolicy),
		apiKeys:     make(map[string]*APIKey),
		logs:        []*RequestLog{},
		rateLimiter: NewRateLimiter(),
	}

	// Add default policy
	sg.AddPolicy(&SecurityPolicy{
		Name:           "Default API Policy",
		RateLimit:      100,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"},
		AllowedOrigins: []string{"*"},
		RequireAuth:    true,
		AuthType:       "api_key",
		PathPrefix:     "/api",
	})

	return sg
}

// AddPolicy adds a security policy
func (sg *SecurityGateway) AddPolicy(policy *SecurityPolicy) *SecurityPolicy {
	sg.mu.Lock()
	defer sg.mu.Unlock()

	sg.policyID++
	policy.ID = fmt.Sprintf("policy_%d", sg.policyID)
	policy.Enabled = true
	sg.policies[policy.ID] = policy
	return policy
}

// CreateAPIKey creates a new API key
func (sg *SecurityGateway) CreateAPIKey(name string, scopes []string, rateLimit int, validDays int) *APIKey {
	sg.mu.Lock()
	defer sg.mu.Unlock()

	sg.keyID++

	// Generate random key
	key := fmt.Sprintf("sk_%d_%d", time.Now().Unix(), sg.keyID)

	var expiresAt time.Time
	if validDays > 0 {
		expiresAt = time.Now().AddDate(0, 0, validDays)
	}

	apiKey := &APIKey{
		ID:        fmt.Sprintf("key_%d", sg.keyID),
		Key:       key,
		Name:      name,
		Scopes:    scopes,
		Enabled:   true,
		RateLimit: rateLimit,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}

	sg.apiKeys[apiKey.Key] = apiKey
	return apiKey
}

// RevokeAPIKey revokes an API key
func (sg *SecurityGateway) RevokeAPIKey(keyID string) error {
	sg.mu.Lock()
	defer sg.mu.Unlock()

	for _, k := range sg.apiKeys {
		if k.ID == keyID {
			k.Enabled = false
			return nil
		}
	}
	return fmt.Errorf("API key not found")
}

// ValidateRequest validates an incoming request
func (sg *SecurityGateway) ValidateRequest(method, path, clientIP, apiKeyStr string) (bool, string) {
	sg.mu.Lock()
	defer sg.mu.Unlock()

	// Find matching policy
	var policy *SecurityPolicy
	for _, p := range sg.policies {
		if p.Enabled && strings.HasPrefix(path, p.PathPrefix) {
			policy = p
			break
		}
	}

	if policy == nil {
		return true, "" // No policy, allow
	}

	// Check IP blacklist
	for _, ip := range policy.IPBlacklist {
		if ip == clientIP {
			return false, "IP blacklisted"
		}
	}

	// Check IP whitelist (if set)
	if len(policy.IPWhitelist) > 0 {
		found := false
		for _, ip := range policy.IPWhitelist {
			if ip == clientIP {
				found = true
				break
			}
		}
		if !found {
			return false, "IP not whitelisted"
		}
	}

	// Check method
	methodAllowed := false
	for _, m := range policy.AllowedMethods {
		if m == method || m == "*" {
			methodAllowed = true
			break
		}
	}
	if !methodAllowed {
		return false, "Method not allowed"
	}

	// Check authentication
	if policy.RequireAuth {
		apiKey, ok := sg.apiKeys[apiKeyStr]
		if !ok {
			return false, "Invalid API key"
		}
		if !apiKey.Enabled {
			return false, "API key disabled"
		}
		if !apiKey.ExpiresAt.IsZero() && time.Now().After(apiKey.ExpiresAt) {
			return false, "API key expired"
		}

		// Check rate limit for API key
		keyRateLimit := apiKey.RateLimit
		if keyRateLimit == 0 {
			keyRateLimit = policy.RateLimit
		}
		if !sg.rateLimiter.Allow(apiKey.Key, keyRateLimit) {
			return false, "Rate limit exceeded"
		}

		// Update usage
		apiKey.LastUsed = time.Now()
		atomic.AddInt64(&apiKey.UsageCount, 1)
	} else {
		// IP-based rate limiting for unauthenticated requests
		if !sg.rateLimiter.Allow(clientIP, policy.RateLimit) {
			return false, "Rate limit exceeded"
		}
	}

	return true, ""
}

// LogRequest logs a request
func (sg *SecurityGateway) LogRequest(method, path, clientIP, apiKeyID string, statusCode int, duration int64, blocked bool, reason string) {
	sg.mu.Lock()
	defer sg.mu.Unlock()

	sg.logID++
	reqLog := &RequestLog{
		ID:         fmt.Sprintf("log_%d", sg.logID),
		Timestamp:  time.Now(),
		Method:     method,
		Path:       path,
		StatusCode: statusCode,
		ClientIP:   clientIP,
		APIKeyID:   apiKeyID,
		Duration:   duration,
		Blocked:    blocked,
		Reason:     reason,
	}

	sg.logs = append(sg.logs, reqLog)

	// Keep only last 1000 logs
	if len(sg.logs) > 1000 {
		sg.logs = sg.logs[len(sg.logs)-1000:]
	}
}

// GetLogs returns recent logs
func (sg *SecurityGateway) GetLogs(limit int) []*RequestLog {
	sg.mu.RLock()
	defer sg.mu.RUnlock()

	if limit > len(sg.logs) {
		limit = len(sg.logs)
	}
	return sg.logs[len(sg.logs)-limit:]
}

// GetStats returns gateway statistics
func (sg *SecurityGateway) GetStats() map[string]interface{} {
	sg.mu.RLock()
	defer sg.mu.RUnlock()

	blocked := 0
	for _, l := range sg.logs {
		if l.Blocked {
			blocked++
		}
	}

	activeKeys := 0
	for _, k := range sg.apiKeys {
		if k.Enabled {
			activeKeys++
		}
	}

	return map[string]interface{}{
		"total_requests":  len(sg.logs),
		"blocked":         blocked,
		"active_policies": len(sg.policies),
		"active_keys":     activeKeys,
	}
}

// ListAPIKeys lists all API keys
func (sg *SecurityGateway) ListAPIKeys() []*APIKey {
	sg.mu.RLock()
	defer sg.mu.RUnlock()

	result := make([]*APIKey, 0, len(sg.apiKeys))
	for _, k := range sg.apiKeys {
		// Mask the key
		keyCopy := *k
		if len(keyCopy.Key) > 10 {
			keyCopy.Key = keyCopy.Key[:10] + "..."
		}
		result = append(result, &keyCopy)
	}
	return result
}

// Server handles HTTP requests
type Server struct {
	gateway *SecurityGateway
}

func NewServer(gateway *SecurityGateway) *Server {
	return &Server{gateway: gateway}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/keys" && r.Method == "GET":
		s.handleListKeys(w, r)
	case path == "/api/keys" && r.Method == "POST":
		s.handleCreateKey(w, r)
	case strings.HasPrefix(path, "/api/keys/") && r.Method == "DELETE":
		s.handleRevokeKey(w, r)
	case path == "/api/policies" && r.Method == "GET":
		s.handleListPolicies(w, r)
	case path == "/api/validate" && r.Method == "POST":
		s.handleValidate(w, r)
	case path == "/api/logs" && r.Method == "GET":
		s.handleLogs(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListKeys(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.gateway.ListAPIKeys())
}

func (s *Server) handleCreateKey(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name      string   `json:"name"`
		Scopes    []string `json:"scopes"`
		RateLimit int      `json:"rate_limit"`
		ValidDays int      `json:"valid_days"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	key := s.gateway.CreateAPIKey(input.Name, input.Scopes, input.RateLimit, input.ValidDays)
	json.NewEncoder(w).Encode(key)
}

func (s *Server) handleRevokeKey(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/keys/")
	if err := s.gateway.RevokeAPIKey(id); err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Revoked"})
}

func (s *Server) handleListPolicies(w http.ResponseWriter, r *http.Request) {
	s.gateway.mu.RLock()
	defer s.gateway.mu.RUnlock()

	policies := make([]*SecurityPolicy, 0, len(s.gateway.policies))
	for _, p := range s.gateway.policies {
		policies = append(policies, p)
	}
	json.NewEncoder(w).Encode(policies)
}

func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Method   string `json:"method"`
		Path     string `json:"path"`
		ClientIP string `json:"client_ip"`
		APIKey   string `json:"api_key"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	valid, reason := s.gateway.ValidateRequest(input.Method, input.Path, input.ClientIP, input.APIKey)

	status := 200
	if !valid {
		status = 403
	}

	s.gateway.LogRequest(input.Method, input.Path, input.ClientIP, "", status, 0, !valid, reason)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"valid":  valid,
		"reason": reason,
	})
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.gateway.GetLogs(100))
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.gateway.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go API Security Gateway</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#00bcd4}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#00bcd4;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.danger{background:#e74c3c}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#00bcd4}
table{width:100%%;border-collapse:collapse;font-size:13px}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460}
.blocked{color:#e74c3c}.allowed{color:#27ae60}
</style>
</head>
<body>
<h1>🔐 Go API Security Gateway</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>🔑 Create API Key</h3>
<input id="keyName" placeholder="Key name" value="Production API">
<input id="keyScopes" placeholder="Scopes (comma-sep)" value="read,write">
<input id="keyLimit" type="number" placeholder="Rate limit" value="100">
<button onclick="createKey()">Create</button>
</div>
<div class="card">
<h3>🔑 API Keys</h3>
<table id="keys"><tr><th>Name</th><th>Key</th><th>Scopes</th><th>Usage</th><th>Actions</th></tr></table>
</div>
<div class="card">
<h3>📋 Recent Requests</h3>
<table id="logs"><tr><th>Time</th><th>Method</th><th>Path</th><th>IP</th><th>Status</th></tr></table>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_requests+'</h3>Requests</div>'+
        '<div class="stat"><h3>'+stats.blocked+'</h3>Blocked</div>'+
        '<div class="stat"><h3>'+stats.active_policies+'</h3>Policies</div>'+
        '<div class="stat"><h3>'+stats.active_keys+'</h3>API Keys</div>';
    const keys=await(await fetch('/api/keys')).json();
    document.getElementById('keys').innerHTML='<tr><th>Name</th><th>Key</th><th>Scopes</th><th>Usage</th><th>Actions</th></tr>'+
        (keys||[]).map(k=>'<tr><td>'+k.name+'</td><td><code>'+k.key+'</code></td><td>'+(k.scopes||[]).join(', ')+'</td><td>'+k.usage_count+'</td><td>'+(k.enabled?'<button class="danger" onclick="revokeKey(\''+k.id+'\')">Revoke</button>':'Revoked')+'</td></tr>').join('');
    const logs=await(await fetch('/api/logs')).json();
    document.getElementById('logs').innerHTML='<tr><th>Time</th><th>Method</th><th>Path</th><th>IP</th><th>Status</th></tr>'+
        (logs||[]).slice().reverse().slice(0,20).map(l=>'<tr><td>'+new Date(l.timestamp).toLocaleTimeString()+'</td><td>'+l.method+'</td><td>'+l.path+'</td><td>'+l.client_ip+'</td><td class="'+(l.blocked?'blocked':'allowed')+'">'+(l.blocked?'Blocked: '+l.reason:'Allowed')+'</td></tr>').join('');
}
async function createKey(){
    await fetch('/api/keys',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('keyName').value,scopes:document.getElementById('keyScopes').value.split(','),
        rate_limit:parseInt(document.getElementById('keyLimit').value),valid_days:365})});loadData();
}
async function revokeKey(id){await fetch('/api/keys/'+id,{method:'DELETE'});loadData();}
loadData();setInterval(loadData,5000);
</script>
</body>
</html>`)
}

func main() {
	gateway := NewSecurityGateway()

	// Create demo API keys
	gateway.CreateAPIKey("Development", []string{"read"}, 50, 30)
	gateway.CreateAPIKey("Production", []string{"read", "write", "admin"}, 1000, 365)

	server := NewServer(gateway)

	addr := ":8080"
	fmt.Println("🔐 Go API Security Gateway")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET/POST /api/keys - List/Create API keys")
	fmt.Println("   DELETE /api/keys/:id - Revoke key")
	fmt.Println("   POST /api/validate - Validate request")
	fmt.Println("   GET /api/logs - Request logs")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
