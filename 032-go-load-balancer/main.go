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

// LoadBalancingStrategy defines the load balancing algorithm
type LoadBalancingStrategy string

const (
	StrategyRoundRobin   LoadBalancingStrategy = "round-robin"
	StrategyLeastConn    LoadBalancingStrategy = "least-connections"
	StrategyWeighted     LoadBalancingStrategy = "weighted"
	StrategyIPHash       LoadBalancingStrategy = "ip-hash"
	StrategyRandom       LoadBalancingStrategy = "random"
)

// Backend represents an upstream server
type Backend struct {
	URL           *url.URL
	Address       string            `json:"address"`
	Weight        int               `json:"weight"`
	Alive         bool              `json:"alive"`
	Connections   int64             `json:"connections"`
	TotalRequests int64             `json:"total_requests"`
	TotalErrors   int64             `json:"total_errors"`
	LastCheck     time.Time         `json:"last_check"`
	mu            sync.RWMutex
}

func (b *Backend) IsAlive() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.Alive
}

func (b *Backend) SetAlive(alive bool) {
	b.mu.Lock()
	b.Alive = alive
	b.LastCheck = time.Now()
	b.mu.Unlock()
}

// LoadBalancer manages backend servers and distributes requests
type LoadBalancer struct {
	backends    []*Backend
	strategy    LoadBalancingStrategy
	current     uint64
	mu          sync.RWMutex
}

// NewLoadBalancer creates a new load balancer
func NewLoadBalancer(strategy LoadBalancingStrategy) *LoadBalancer {
	lb := &LoadBalancer{
		backends: []*Backend{},
		strategy: strategy,
	}

	// Start health check goroutine
	go lb.healthCheckLoop()

	return lb
}

// AddBackend adds a backend server
func (lb *LoadBalancer) AddBackend(address string, weight int) error {
	serverURL, err := url.Parse(address)
	if err != nil {
		return err
	}

	backend := &Backend{
		URL:     serverURL,
		Address: address,
		Weight:  weight,
		Alive:   true,
	}

	lb.mu.Lock()
	lb.backends = append(lb.backends, backend)
	lb.mu.Unlock()

	return nil
}

// RemoveBackend removes a backend server
func (lb *LoadBalancer) RemoveBackend(address string) bool {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	for i, b := range lb.backends {
		if b.Address == address {
			lb.backends = append(lb.backends[:i], lb.backends[i+1:]...)
			return true
		}
	}
	return false
}

// GetNextBackend returns the next backend based on strategy
func (lb *LoadBalancer) GetNextBackend(clientIP string) *Backend {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	if len(lb.backends) == 0 {
		return nil
	}

	// Get alive backends
	var alive []*Backend
	for _, b := range lb.backends {
		if b.IsAlive() {
			alive = append(alive, b)
		}
	}

	if len(alive) == 0 {
		return nil
	}

	switch lb.strategy {
	case StrategyRoundRobin:
		return lb.roundRobin(alive)
	case StrategyLeastConn:
		return lb.leastConnections(alive)
	case StrategyWeighted:
		return lb.weighted(alive)
	case StrategyIPHash:
		return lb.ipHash(alive, clientIP)
	default:
		return lb.roundRobin(alive)
	}
}

func (lb *LoadBalancer) roundRobin(backends []*Backend) *Backend {
	next := atomic.AddUint64(&lb.current, 1)
	return backends[next%uint64(len(backends))]
}

func (lb *LoadBalancer) leastConnections(backends []*Backend) *Backend {
	var selected *Backend
	minConns := int64(^uint64(0) >> 1) // Max int64

	for _, b := range backends {
		conns := atomic.LoadInt64(&b.Connections)
		if conns < minConns {
			minConns = conns
			selected = b
		}
	}
	return selected
}

func (lb *LoadBalancer) weighted(backends []*Backend) *Backend {
	totalWeight := 0
	for _, b := range backends {
		totalWeight += b.Weight
	}

	next := int(atomic.AddUint64(&lb.current, 1)) % totalWeight
	for _, b := range backends {
		next -= b.Weight
		if next < 0 {
			return b
		}
	}
	return backends[0]
}

func (lb *LoadBalancer) ipHash(backends []*Backend, clientIP string) *Backend {
	hash := 0
	for _, c := range clientIP {
		hash = hash*31 + int(c)
	}
	if hash < 0 {
		hash = -hash
	}
	return backends[hash%len(backends)]
}

// healthCheckLoop periodically checks backend health
func (lb *LoadBalancer) healthCheckLoop() {
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		lb.mu.RLock()
		backends := lb.backends
		lb.mu.RUnlock()

		for _, b := range backends {
			go lb.checkHealth(b)
		}
	}
}

func (lb *LoadBalancer) checkHealth(b *Backend) {
	resp, err := http.Get(b.URL.String())
	if err != nil {
		b.SetAlive(false)
		return
	}
	resp.Body.Close()
	b.SetAlive(resp.StatusCode < 500)
}

// Serve handles incoming requests
func (lb *LoadBalancer) Serve(w http.ResponseWriter, r *http.Request) {
	clientIP := strings.Split(r.RemoteAddr, ":")[0]
	backend := lb.GetNextBackend(clientIP)

	if backend == nil {
		http.Error(w, "No available backends", http.StatusServiceUnavailable)
		return
	}

	atomic.AddInt64(&backend.Connections, 1)
	atomic.AddInt64(&backend.TotalRequests, 1)
	defer atomic.AddInt64(&backend.Connections, -1)

	// Create reverse proxy
	proxy := httputil.NewSingleHostReverseProxy(backend.URL)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		atomic.AddInt64(&backend.TotalErrors, 1)
		backend.SetAlive(false)
		http.Error(w, "Backend unavailable", http.StatusBadGateway)
	}

	proxy.ServeHTTP(w, r)
}

// GetStats returns load balancer statistics
func (lb *LoadBalancer) GetStats() map[string]interface{} {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	backendStats := []map[string]interface{}{}
	totalAlive := 0

	for _, b := range lb.backends {
		if b.IsAlive() {
			totalAlive++
		}
		backendStats = append(backendStats, map[string]interface{}{
			"address":        b.Address,
			"weight":         b.Weight,
			"alive":          b.IsAlive(),
			"connections":    atomic.LoadInt64(&b.Connections),
			"total_requests": atomic.LoadInt64(&b.TotalRequests),
			"total_errors":   atomic.LoadInt64(&b.TotalErrors),
			"last_check":     b.LastCheck,
		})
	}

	return map[string]interface{}{
		"strategy":       lb.strategy,
		"total_backends": len(lb.backends),
		"alive_backends": totalAlive,
		"backends":       backendStats,
	}
}

// Server handles admin and proxy requests
type Server struct {
	lb *LoadBalancer
}

func NewServer(lb *LoadBalancer) *Server {
	return &Server{lb: lb}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")

	// Admin API
	if strings.HasPrefix(path, "/admin") {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Content-Type", "application/json")

		if r.Method == "OPTIONS" {
			return
		}

		switch {
		case path == "/admin/stats":
			json.NewEncoder(w).Encode(s.lb.GetStats())
		case path == "/admin/backends" && r.Method == "POST":
			s.handleAddBackend(w, r)
		case path == "/admin/backends" && r.Method == "DELETE":
			s.handleRemoveBackend(w, r)
		case path == "/admin":
			s.handleDashboard(w, r)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
		return
	}

	// Proxy all other requests
	s.lb.Serve(w, r)
}

func (s *Server) handleAddBackend(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Address string `json:"address"`
		Weight  int    `json:"weight"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if input.Weight <= 0 {
		input.Weight = 1
	}

	if err := s.lb.AddBackend(input.Address, input.Weight); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Backend added"})
}

func (s *Server) handleRemoveBackend(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Address string `json:"address"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if s.lb.RemoveBackend(input.Address) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Backend removed"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Backend not found"})
	}
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Load Balancer</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#3498db}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#3498db;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.danger{background:#e74c3c}
.stats{display:grid;grid-template-columns:repeat(3,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#3498db}
table{width:100%%;border-collapse:collapse}th,td{padding:10px;text-align:left;border-bottom:1px solid #0f3460}
.alive{color:#27ae60}.dead{color:#e74c3c}
</style>
</head>
<body>
<h1>⚖️ Go Load Balancer</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Add Backend</h3>
<input id="address" placeholder="http://localhost:8081" value="http://localhost:8081">
<input id="weight" type="number" placeholder="Weight" value="1">
<button onclick="addBackend()">Add</button>
</div>
<div class="card">
<h3>📋 Backends</h3>
<table id="backends"><tr><th>Address</th><th>Status</th><th>Connections</th><th>Requests</th><th>Errors</th><th>Actions</th></tr></table>
</div>
<script>
async function loadStats(){
    const data=await(await fetch('/admin/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+data.strategy+'</h3>Strategy</div>'+
        '<div class="stat"><h3>'+data.total_backends+'</h3>Total</div>'+
        '<div class="stat"><h3>'+data.alive_backends+'</h3>Alive</div>';
    document.getElementById('backends').innerHTML='<tr><th>Address</th><th>Status</th><th>Conns</th><th>Requests</th><th>Errors</th><th>Actions</th></tr>'+
        (data.backends||[]).map(b=>'<tr><td>'+b.address+'</td><td class="'+(b.alive?'alive':'dead')+'">'+(b.alive?'UP':'DOWN')+'</td><td>'+b.connections+'</td><td>'+b.total_requests+'</td><td>'+b.total_errors+'</td><td><button class="danger" onclick="removeBackend(\''+b.address+'\')">Remove</button></td></tr>').join('');
}
async function addBackend(){
    await fetch('/admin/backends',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        address:document.getElementById('address').value,
        weight:parseInt(document.getElementById('weight').value)
    })});loadStats();
}
async function removeBackend(addr){
    await fetch('/admin/backends',{method:'DELETE',headers:{'Content-Type':'application/json'},body:JSON.stringify({address:addr})});
    loadStats();
}
loadStats();setInterval(loadStats,3000);
</script>
</body>
</html>`)
}

func main() {
	lb := NewLoadBalancer(StrategyRoundRobin)

	// Add demo backends (these won't be alive since they don't exist)
	lb.AddBackend("http://localhost:8081", 1)
	lb.AddBackend("http://localhost:8082", 1)
	lb.AddBackend("http://localhost:8083", 2)

	server := NewServer(lb)

	addr := ":8080"
	fmt.Println("⚖️ Go Load Balancer")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Printf("📊 Strategy: %s\n", lb.strategy)
	fmt.Println()
	fmt.Println("📚 Admin Endpoints:")
	fmt.Println("   GET    /admin       - Dashboard")
	fmt.Println("   GET    /admin/stats - Statistics")
	fmt.Println("   POST   /admin/backends - Add backend")
	fmt.Println("   DELETE /admin/backends - Remove backend")
	fmt.Println()
	fmt.Println("🔄 All other requests are proxied to backends")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
