package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Service represents a service in the mesh
type Service struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Address      string            `json:"address"`
	Port         int               `json:"port"`
	Status       string            `json:"status"` // active, inactive
	Retries      int               `json:"retries"`
	Timeout      time.Duration     `json:"timeout"`
	CircuitOpen  bool              `json:"circuit_open"`
	Failures     int               `json:"failures"`
	LastCheck    time.Time         `json:"last_check"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// Route represents a routing rule
type Route struct {
	ID          string            `json:"id"`
	Source      string            `json:"source"`       // Source service
	Destination string            `json:"destination"`  // Destination service
	Path        string            `json:"path"`         // Path prefix to match
	Weight      int               `json:"weight"`       // For traffic splitting
	Headers     map[string]string `json:"headers,omitempty"` // Header matching
	Enabled     bool              `json:"enabled"`
}

// RequestLog represents a logged request
type RequestLog struct {
	ID           string        `json:"id"`
	Source       string        `json:"source"`
	Destination  string        `json:"destination"`
	Path         string        `json:"path"`
	Method       string        `json:"method"`
	StatusCode   int           `json:"status_code"`
	Duration     time.Duration `json:"duration"`
	Timestamp    time.Time     `json:"timestamp"`
	Success      bool          `json:"success"`
}

// ServiceMesh manages service-to-service communication
type ServiceMesh struct {
	services      map[string]*Service
	routes        map[string]*Route
	logs          []*RequestLog
	mu            sync.RWMutex
	logID         int64
	routeID       int
	totalRequests int64
	totalSuccess  int64
	totalFailures int64
}

// NewServiceMesh creates a new service mesh
func NewServiceMesh() *ServiceMesh {
	sm := &ServiceMesh{
		services: make(map[string]*Service),
		routes:   make(map[string]*Route),
		logs:     []*RequestLog{},
	}

	// Start health check loop
	go sm.healthCheckLoop()

	return sm
}

// RegisterService registers a service
func (sm *ServiceMesh) RegisterService(service *Service) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if service.Retries == 0 {
		service.Retries = 3
	}
	if service.Timeout == 0 {
		service.Timeout = 30 * time.Second
	}
	service.Status = "active"
	service.LastCheck = time.Now()

	sm.services[service.Name] = service
}

// DeregisterService removes a service
func (sm *ServiceMesh) DeregisterService(name string) bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, ok := sm.services[name]; ok {
		delete(sm.services, name)
		return true
	}
	return false
}

// AddRoute adds a routing rule
func (sm *ServiceMesh) AddRoute(route *Route) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.routeID++
	route.ID = fmt.Sprintf("route_%d", sm.routeID)
	route.Enabled = true
	sm.routes[route.ID] = route
}

// GetRoute finds a matching route
func (sm *ServiceMesh) GetRoute(source, path string) *Route {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	for _, route := range sm.routes {
		if route.Enabled && route.Source == source && strings.HasPrefix(path, route.Path) {
			return route
		}
	}
	return nil
}

// Proxy forwards a request through the mesh
func (sm *ServiceMesh) Proxy(source, destination, path, method string, body io.Reader) (*http.Response, error) {
	sm.mu.RLock()
	service, ok := sm.services[destination]
	sm.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("service not found: %s", destination)
	}

	if service.CircuitOpen {
		return nil, fmt.Errorf("circuit breaker open for: %s", destination)
	}

	start := time.Now()
	atomic.AddInt64(&sm.totalRequests, 1)

	// Build target URL
	targetURL := fmt.Sprintf("http://%s:%d%s", service.Address, service.Port, path)
	
	// Create request
	req, err := http.NewRequest(method, targetURL, body)
	if err != nil {
		sm.recordFailure(service, source, destination, path, method, 0, time.Since(start))
		return nil, err
	}

	// Execute with retry
	var resp *http.Response
	var lastErr error

	client := &http.Client{Timeout: service.Timeout}

	for attempt := 0; attempt <= service.Retries; attempt++ {
		resp, lastErr = client.Do(req)
		if lastErr == nil && resp.StatusCode < 500 {
			break
		}
		time.Sleep(time.Duration(attempt*100) * time.Millisecond)
	}

	duration := time.Since(start)

	if lastErr != nil || (resp != nil && resp.StatusCode >= 500) {
		sm.recordFailure(service, source, destination, path, method, getStatusCode(resp), duration)
		return resp, lastErr
	}

	sm.recordSuccess(source, destination, path, method, resp.StatusCode, duration)
	return resp, nil
}

func getStatusCode(resp *http.Response) int {
	if resp == nil {
		return 0
	}
	return resp.StatusCode
}

func (sm *ServiceMesh) recordSuccess(source, dest, path, method string, status int, duration time.Duration) {
	atomic.AddInt64(&sm.totalSuccess, 1)

	sm.mu.Lock()
	defer sm.mu.Unlock()

	logEntry := &RequestLog{
		ID:          fmt.Sprintf("log_%d", atomic.AddInt64(&sm.logID, 1)),
		Source:      source,
		Destination: dest,
		Path:        path,
		Method:      method,
		StatusCode:  status,
		Duration:    duration,
		Timestamp:   time.Now(),
		Success:     true,
	}

	sm.logs = append(sm.logs, logEntry)
	if len(sm.logs) > 1000 {
		sm.logs = sm.logs[1:]
	}
}

func (sm *ServiceMesh) recordFailure(service *Service, source, dest, path, method string, status int, duration time.Duration) {
	atomic.AddInt64(&sm.totalFailures, 1)

	sm.mu.Lock()
	defer sm.mu.Unlock()

	service.Failures++
	if service.Failures >= 5 {
		service.CircuitOpen = true
	}

	logEntry := &RequestLog{
		ID:          fmt.Sprintf("log_%d", atomic.AddInt64(&sm.logID, 1)),
		Source:      source,
		Destination: dest,
		Path:        path,
		Method:      method,
		StatusCode:  status,
		Duration:    duration,
		Timestamp:   time.Now(),
		Success:     false,
	}

	sm.logs = append(sm.logs, logEntry)
	if len(sm.logs) > 1000 {
		sm.logs = sm.logs[1:]
	}
}

// healthCheckLoop checks service health
func (sm *ServiceMesh) healthCheckLoop() {
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		sm.mu.Lock()
		for _, service := range sm.services {
			// Reset circuit breaker after timeout
			if service.CircuitOpen && time.Since(service.LastCheck) > 30*time.Second {
				service.CircuitOpen = false
				service.Failures = 0
			}
			service.LastCheck = time.Now()
		}
		sm.mu.Unlock()
	}
}

// GetServices returns all services
func (sm *ServiceMesh) GetServices() []*Service {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	result := make([]*Service, 0, len(sm.services))
	for _, s := range sm.services {
		result = append(result, s)
	}
	return result
}

// GetRoutes returns all routes
func (sm *ServiceMesh) GetRoutes() []*Route {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	result := make([]*Route, 0, len(sm.routes))
	for _, r := range sm.routes {
		result = append(result, r)
	}
	return result
}

// GetLogs returns recent logs
func (sm *ServiceMesh) GetLogs(limit int) []*RequestLog {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if limit > len(sm.logs) {
		limit = len(sm.logs)
	}
	return sm.logs[len(sm.logs)-limit:]
}

// GetStats returns mesh statistics
func (sm *ServiceMesh) GetStats() map[string]interface{} {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	activeServices := 0
	circuitOpen := 0
	for _, s := range sm.services {
		if s.Status == "active" {
			activeServices++
		}
		if s.CircuitOpen {
			circuitOpen++
		}
	}

	successRate := float64(0)
	total := atomic.LoadInt64(&sm.totalRequests)
	if total > 0 {
		successRate = float64(sm.totalSuccess) / float64(total) * 100
	}

	return map[string]interface{}{
		"total_services":   len(sm.services),
		"active_services":  activeServices,
		"total_routes":     len(sm.routes),
		"circuits_open":    circuitOpen,
		"total_requests":   total,
		"total_success":    sm.totalSuccess,
		"total_failures":   sm.totalFailures,
		"success_rate":     fmt.Sprintf("%.2f%%", successRate),
	}
}

// Server handles HTTP requests
type Server struct {
	mesh *ServiceMesh
}

func NewServer(mesh *ServiceMesh) *Server {
	return &Server{mesh: mesh}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Source-Service")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/services" && r.Method == "GET":
		s.handleListServices(w, r)
	case path == "/api/services" && r.Method == "POST":
		s.handleRegister(w, r)
	case path == "/api/routes" && r.Method == "GET":
		s.handleListRoutes(w, r)
	case path == "/api/routes" && r.Method == "POST":
		s.handleAddRoute(w, r)
	case path == "/api/proxy" && r.Method == "POST":
		s.handleProxy(w, r)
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

func (s *Server) handleListServices(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.mesh.GetServices())
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var service Service
	if err := json.NewDecoder(r.Body).Decode(&service); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	s.mesh.RegisterService(&service)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(service)
}

func (s *Server) handleListRoutes(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.mesh.GetRoutes())
}

func (s *Server) handleAddRoute(w http.ResponseWriter, r *http.Request) {
	var route Route
	if err := json.NewDecoder(r.Body).Decode(&route); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	s.mesh.AddRoute(&route)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(route)
}

func (s *Server) handleProxy(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Source      string `json:"source"`
		Destination string `json:"destination"`
		Path        string `json:"path"`
		Method      string `json:"method"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	resp, err := s.mesh.Proxy(input.Source, input.Destination, input.Path, input.Method, nil)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status_code": resp.StatusCode,
		"success":     resp.StatusCode < 400,
	})
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.mesh.GetLogs(50))
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.mesh.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Service Mesh</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#e74c3c}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#e74c3c;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:20px;color:#e74c3c}
.services{display:grid;grid-template-columns:repeat(3,1fr);gap:10px}
.service{background:#0f3460;padding:15px;border-radius:8px}
.active{border-left:3px solid #27ae60}.inactive{border-left:3px solid #e74c3c}
table{width:100%%;border-collapse:collapse;font-size:12px}th,td{padding:6px;text-align:left;border-bottom:1px solid #0f3460}
</style>
</head>
<body>
<h1>🕸️ Go Service Mesh</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Register Service</h3>
<input id="name" placeholder="Name" value="user-service">
<input id="address" placeholder="Address" value="localhost">
<input id="port" type="number" placeholder="Port" value="8081">
<button onclick="registerService()">Register</button>
</div>
<div class="card">
<h3>🖥️ Services</h3>
<div class="services" id="services"></div>
</div>
<div class="card">
<h3>📋 Recent Requests</h3>
<table id="logs"><tr><th>Time</th><th>Source</th><th>Dest</th><th>Path</th><th>Status</th></tr></table>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_services+'</h3>Services</div>'+
        '<div class="stat"><h3>'+stats.total_routes+'</h3>Routes</div>'+
        '<div class="stat"><h3>'+stats.success_rate+'</h3>Success</div>'+
        '<div class="stat"><h3>'+stats.circuits_open+'</h3>Circuits Open</div>';
    const services=await(await fetch('/api/services')).json();
    document.getElementById('services').innerHTML=(services||[]).map(s=>
        '<div class="service '+(s.circuit_open?'inactive':'active')+'"><strong>'+s.name+'</strong><br>'+s.address+':'+s.port+'<br>'+(s.circuit_open?'⚠️ Circuit Open':'✅ Active')+'</div>'
    ).join('')||'<p>No services</p>';
    const logs=await(await fetch('/api/logs')).json();
    document.getElementById('logs').innerHTML='<tr><th>Time</th><th>Source</th><th>Dest</th><th>Path</th><th>Status</th></tr>'+
        (logs||[]).reverse().slice(0,10).map(l=>'<tr><td>'+new Date(l.timestamp).toLocaleTimeString()+'</td><td>'+l.source+'</td><td>'+l.destination+'</td><td>'+l.path+'</td><td style="color:'+(l.success?'#27ae60':'#e74c3c')+'">'+l.status_code+'</td></tr>').join('');
}
async function registerService(){
    await fetch('/api/services',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('name').value,
        address:document.getElementById('address').value,
        port:parseInt(document.getElementById('port').value)
    })});loadData();
}
loadData();setInterval(loadData,2000);
</script>
</body>
</html>`)
}

func main() {
	mesh := NewServiceMesh()

	// Register demo services
	mesh.RegisterService(&Service{Name: "user-service", Address: "localhost", Port: 8081})
	mesh.RegisterService(&Service{Name: "order-service", Address: "localhost", Port: 8082})
	mesh.RegisterService(&Service{Name: "payment-service", Address: "localhost", Port: 8083})
	mesh.RegisterService(&Service{Name: "inventory-service", Address: "localhost", Port: 8084})

	// Add demo routes
	mesh.AddRoute(&Route{Source: "api-gateway", Destination: "user-service", Path: "/users"})
	mesh.AddRoute(&Route{Source: "api-gateway", Destination: "order-service", Path: "/orders"})
	mesh.AddRoute(&Route{Source: "order-service", Destination: "payment-service", Path: "/payments"})

	server := NewServer(mesh)

	addr := ":8080"
	fmt.Println("🕸️ Go Service Mesh")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/services - List services")
	fmt.Println("   POST /api/services - Register service")
	fmt.Println("   GET  /api/routes   - List routes")
	fmt.Println("   POST /api/routes   - Add route")
	fmt.Println("   POST /api/proxy    - Proxy request")
	fmt.Println("   GET  /api/logs     - Request logs")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
