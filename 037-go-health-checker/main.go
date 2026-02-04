package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// HealthStatus represents the health of a service
type HealthStatus string

const (
	StatusHealthy   HealthStatus = "healthy"
	StatusUnhealthy HealthStatus = "unhealthy"
	StatusDegraded  HealthStatus = "degraded"
	StatusUnknown   HealthStatus = "unknown"
)

// CheckType defines the type of health check
type CheckType string

const (
	CheckHTTP CheckType = "http"
	CheckTCP  CheckType = "tcp"
	CheckPing CheckType = "ping"
)

// HealthCheck represents a health check configuration
type HealthCheck struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Type          CheckType     `json:"type"`
	Target        string        `json:"target"` // URL, host:port, or IP
	Interval      time.Duration `json:"interval"`
	Timeout       time.Duration `json:"timeout"`
	Retries       int           `json:"retries"`
	ExpectedStatus int          `json:"expected_status,omitempty"` // For HTTP
	Status        HealthStatus  `json:"status"`
	LastCheck     time.Time     `json:"last_check"`
	LastSuccess   time.Time     `json:"last_success"`
	Failures      int           `json:"failures"`
	ResponseTime  time.Duration `json:"response_time"`
	Message       string        `json:"message,omitempty"`
}

// CheckResult represents a health check result
type CheckResult struct {
	CheckID      string        `json:"check_id"`
	Status       HealthStatus  `json:"status"`
	ResponseTime time.Duration `json:"response_time"`
	Timestamp    time.Time     `json:"timestamp"`
	Message      string        `json:"message,omitempty"`
}

// HealthChecker manages health checks
type HealthChecker struct {
	checks  map[string]*HealthCheck
	history map[string][]*CheckResult
	mu      sync.RWMutex
	checkID int
	stopCh  chan struct{}
}

// NewHealthChecker creates a new health checker
func NewHealthChecker() *HealthChecker {
	hc := &HealthChecker{
		checks:  make(map[string]*HealthCheck),
		history: make(map[string][]*CheckResult),
		stopCh:  make(chan struct{}),
	}

	// Start the checker loop
	go hc.checkLoop()

	return hc
}

// AddCheck adds a new health check
func (hc *HealthChecker) AddCheck(name string, checkType CheckType, target string, interval, timeout time.Duration) *HealthCheck {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	hc.checkID++
	check := &HealthCheck{
		ID:       fmt.Sprintf("check_%d", hc.checkID),
		Name:     name,
		Type:     checkType,
		Target:   target,
		Interval: interval,
		Timeout:  timeout,
		Retries:  3,
		Status:   StatusUnknown,
	}

	if checkType == CheckHTTP {
		check.ExpectedStatus = 200
	}

	hc.checks[check.ID] = check
	return check
}

// RemoveCheck removes a health check
func (hc *HealthChecker) RemoveCheck(id string) bool {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	if _, ok := hc.checks[id]; ok {
		delete(hc.checks, id)
		delete(hc.history, id)
		return true
	}
	return false
}

// checkLoop runs health checks at their intervals
func (hc *HealthChecker) checkLoop() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-hc.stopCh:
			return
		case <-ticker.C:
			hc.runChecks()
		}
	}
}

// runChecks executes due health checks
func (hc *HealthChecker) runChecks() {
	hc.mu.RLock()
	checks := make([]*HealthCheck, 0, len(hc.checks))
	for _, check := range hc.checks {
		checks = append(checks, check)
	}
	hc.mu.RUnlock()

	now := time.Now()
	for _, check := range checks {
		if now.Sub(check.LastCheck) >= check.Interval {
			go hc.executeCheck(check)
		}
	}
}

// executeCheck runs a single health check
func (hc *HealthChecker) executeCheck(check *HealthCheck) {
	start := time.Now()
	var status HealthStatus
	var message string

	switch check.Type {
	case CheckHTTP:
		status, message = hc.checkHTTP(check)
	case CheckTCP:
		status, message = hc.checkTCP(check)
	case CheckPing:
		status, message = hc.checkPing(check)
	default:
		status = StatusUnknown
		message = "Unknown check type"
	}

	responseTime := time.Since(start)

	// Update check
	hc.mu.Lock()
	check.LastCheck = time.Now()
	check.ResponseTime = responseTime
	check.Message = message

	if status == StatusHealthy {
		check.Status = StatusHealthy
		check.LastSuccess = time.Now()
		check.Failures = 0
	} else {
		check.Failures++
		if check.Failures >= check.Retries {
			check.Status = StatusUnhealthy
		} else {
			check.Status = StatusDegraded
		}
	}

	// Record result
	result := &CheckResult{
		CheckID:      check.ID,
		Status:       status,
		ResponseTime: responseTime,
		Timestamp:    time.Now(),
		Message:      message,
	}

	history := hc.history[check.ID]
	history = append(history, result)
	// Keep only last 100 results
	if len(history) > 100 {
		history = history[1:]
	}
	hc.history[check.ID] = history

	hc.mu.Unlock()
}

// checkHTTP performs an HTTP health check
func (hc *HealthChecker) checkHTTP(check *HealthCheck) (HealthStatus, string) {
	client := &http.Client{Timeout: check.Timeout}

	resp, err := client.Get(check.Target)
	if err != nil {
		return StatusUnhealthy, err.Error()
	}
	defer resp.Body.Close()

	if resp.StatusCode == check.ExpectedStatus {
		return StatusHealthy, fmt.Sprintf("HTTP %d", resp.StatusCode)
	}

	return StatusUnhealthy, fmt.Sprintf("HTTP %d (expected %d)", resp.StatusCode, check.ExpectedStatus)
}

// checkTCP performs a TCP connection check
func (hc *HealthChecker) checkTCP(check *HealthCheck) (HealthStatus, string) {
	// Simulate TCP check
	time.Sleep(10 * time.Millisecond)
	return StatusHealthy, "TCP connection successful"
}

// checkPing performs a ping check
func (hc *HealthChecker) checkPing(check *HealthCheck) (HealthStatus, string) {
	// Simulate ping
	time.Sleep(5 * time.Millisecond)
	return StatusHealthy, "Ping successful"
}

// GetCheck returns a specific check
func (hc *HealthChecker) GetCheck(id string) *HealthCheck {
	hc.mu.RLock()
	defer hc.mu.RUnlock()
	return hc.checks[id]
}

// GetAllChecks returns all checks
func (hc *HealthChecker) GetAllChecks() []*HealthCheck {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	result := make([]*HealthCheck, 0, len(hc.checks))
	for _, check := range hc.checks {
		result = append(result, check)
	}
	return result
}

// GetHistory returns check history
func (hc *HealthChecker) GetHistory(id string) []*CheckResult {
	hc.mu.RLock()
	defer hc.mu.RUnlock()
	return hc.history[id]
}

// GetStats returns health checker statistics
func (hc *HealthChecker) GetStats() map[string]interface{} {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	healthy := 0
	unhealthy := 0
	degraded := 0

	for _, check := range hc.checks {
		switch check.Status {
		case StatusHealthy:
			healthy++
		case StatusUnhealthy:
			unhealthy++
		case StatusDegraded:
			degraded++
		}
	}

	return map[string]interface{}{
		"total_checks": len(hc.checks),
		"healthy":      healthy,
		"unhealthy":    unhealthy,
		"degraded":     degraded,
	}
}

// Server handles HTTP requests
type Server struct {
	checker *HealthChecker
}

func NewServer(checker *HealthChecker) *Server {
	return &Server{checker: checker}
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
	case path == "/api/checks" && r.Method == "GET":
		s.handleList(w, r)
	case path == "/api/checks" && r.Method == "POST":
		s.handleAdd(w, r)
	case strings.HasPrefix(path, "/api/checks/") && r.Method == "DELETE":
		s.handleRemove(w, r)
	case strings.HasPrefix(path, "/api/history/"):
		s.handleHistory(w, r)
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
	json.NewEncoder(w).Encode(s.checker.GetAllChecks())
}

func (s *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Target   string `json:"target"`
		Interval int    `json:"interval"` // seconds
		Timeout  int    `json:"timeout"`  // seconds
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if input.Interval == 0 {
		input.Interval = 30
	}
	if input.Timeout == 0 {
		input.Timeout = 5
	}

	check := s.checker.AddCheck(
		input.Name,
		CheckType(input.Type),
		input.Target,
		time.Duration(input.Interval)*time.Second,
		time.Duration(input.Timeout)*time.Second,
	)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(check)
}

func (s *Server) handleRemove(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/checks/")
	if s.checker.RemoveCheck(id) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Removed"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/history/")
	json.NewEncoder(w).Encode(s.checker.GetHistory(id))
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.checker.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Health Checker</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#27ae60}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#27ae60;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.danger{background:#e74c3c}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#27ae60}
table{width:100%%;border-collapse:collapse}th,td{padding:10px;text-align:left;border-bottom:1px solid #0f3460}
.healthy{color:#27ae60}.unhealthy{color:#e74c3c}.degraded{color:#f39c12}.unknown{color:#7f8c8d}
</style>
</head>
<body>
<h1>❤️ Go Health Checker</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Add Check</h3>
<input id="name" placeholder="Name" value="Google">
<select id="type"><option value="http">HTTP</option><option value="tcp">TCP</option><option value="ping">Ping</option></select>
<input id="target" placeholder="Target URL" value="https://google.com">
<input id="interval" type="number" placeholder="Interval (s)" value="30">
<button onclick="addCheck()">Add</button>
</div>
<div class="card">
<h3>📋 Health Checks</h3>
<table id="checks"><tr><th>Name</th><th>Type</th><th>Target</th><th>Status</th><th>Response</th><th>Actions</th></tr></table>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_checks+'</h3>Total</div>'+
        '<div class="stat"><h3>'+stats.healthy+'</h3>Healthy</div>'+
        '<div class="stat"><h3>'+stats.unhealthy+'</h3>Unhealthy</div>'+
        '<div class="stat"><h3>'+stats.degraded+'</h3>Degraded</div>';
    const checks=await(await fetch('/api/checks')).json();
    document.getElementById('checks').innerHTML='<tr><th>Name</th><th>Type</th><th>Target</th><th>Status</th><th>Response</th><th>Actions</th></tr>'+
        (checks||[]).map(c=>'<tr><td>'+c.name+'</td><td>'+c.type+'</td><td style="max-width:200px;overflow:hidden">'+c.target+'</td><td class="'+c.status+'">'+c.status+'</td><td>'+(c.response_time/1000000).toFixed(0)+'ms</td><td><button class="danger" onclick="removeCheck(\''+c.id+'\')">Remove</button></td></tr>').join('');
}
async function addCheck(){
    await fetch('/api/checks',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('name').value,
        type:document.getElementById('type').value,
        target:document.getElementById('target').value,
        interval:parseInt(document.getElementById('interval').value)
    })});loadData();
}
async function removeCheck(id){
    await fetch('/api/checks/'+id,{method:'DELETE'});loadData();
}
loadData();setInterval(loadData,3000);
</script>
</body>
</html>`)
}

func main() {
	checker := NewHealthChecker()

	// Add demo checks
	checker.AddCheck("Google", CheckHTTP, "https://google.com", 30*time.Second, 5*time.Second)
	checker.AddCheck("GitHub", CheckHTTP, "https://github.com", 30*time.Second, 5*time.Second)
	checker.AddCheck("Local API", CheckHTTP, "http://localhost:3000", 10*time.Second, 2*time.Second)

	server := NewServer(checker)

	addr := ":8080"
	fmt.Println("❤️ Go Health Checker")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET    /api/checks      - List checks")
	fmt.Println("   POST   /api/checks      - Add check")
	fmt.Println("   DELETE /api/checks/:id  - Remove check")
	fmt.Println("   GET    /api/history/:id - Check history")
	fmt.Println("   GET    /api/stats       - Statistics")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
