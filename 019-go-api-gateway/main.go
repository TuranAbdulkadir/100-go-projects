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
	"time"
)

// Service represents a backend service
type Service struct {
	Name      string            `json:"name"`
	Target    string            `json:"target"`
	Prefix    string            `json:"prefix"`
	Headers   map[string]string `json:"headers,omitempty"`
	Healthy   bool              `json:"healthy"`
	LastCheck time.Time         `json:"last_check"`
}

// RequestLog represents a logged request
type RequestLog struct {
	Timestamp time.Time `json:"timestamp"`
	Method    string    `json:"method"`
	Path      string    `json:"path"`
	Service   string    `json:"service"`
	Status    int       `json:"status"`
	Duration  int64     `json:"duration_ms"`
	ClientIP  string    `json:"client_ip"`
}

// Gateway is the API gateway
type Gateway struct {
	Services map[string]*Service
	Proxies  map[string]*httputil.ReverseProxy
	Logs     []RequestLog
	mu       sync.RWMutex
}

// NewGateway creates a new gateway
func NewGateway() *Gateway {
	gw := &Gateway{
		Services: make(map[string]*Service),
		Proxies:  make(map[string]*httputil.ReverseProxy),
		Logs:     []RequestLog{},
	}

	// Start health checker
	go gw.healthChecker()

	return gw
}

// RegisterService registers a backend service
func (gw *Gateway) RegisterService(name, target, prefix string) error {
	targetURL, err := url.Parse(target)
	if err != nil {
		return err
	}

	gw.mu.Lock()
	defer gw.mu.Unlock()

	service := &Service{
		Name:      name,
		Target:    target,
		Prefix:    prefix,
		Healthy:   true,
		LastCheck: time.Now(),
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// Modify director to strip prefix
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.URL.Path = strings.TrimPrefix(req.URL.Path, prefix)
		if req.URL.Path == "" {
			req.URL.Path = "/"
		}
		req.Host = targetURL.Host
	}

	// Handle errors
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		gw.mu.Lock()
		if s, ok := gw.Services[name]; ok {
			s.Healthy = false
		}
		gw.mu.Unlock()

		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{
			"error":   "Service unavailable",
			"service": name,
		})
	}

	gw.Services[name] = service
	gw.Proxies[name] = proxy

	log.Printf("✅ Registered service: %s -> %s (prefix: %s)", name, target, prefix)

	return nil
}

// UnregisterService removes a service
func (gw *Gateway) UnregisterService(name string) {
	gw.mu.Lock()
	defer gw.mu.Unlock()
	delete(gw.Services, name)
	delete(gw.Proxies, name)
}

// findService finds the service for a path
func (gw *Gateway) findService(path string) (string, *httputil.ReverseProxy) {
	gw.mu.RLock()
	defer gw.mu.RUnlock()

	for name, service := range gw.Services {
		if strings.HasPrefix(path, service.Prefix) {
			if service.Healthy {
				return name, gw.Proxies[name]
			}
		}
	}
	return "", nil
}

// healthChecker periodically checks service health
func (gw *Gateway) healthChecker() {
	ticker := time.NewTicker(30 * time.Second)
	for range ticker.C {
		gw.mu.Lock()
		for _, service := range gw.Services {
			client := &http.Client{Timeout: 5 * time.Second}
			resp, err := client.Get(service.Target)
			service.Healthy = err == nil && resp.StatusCode < 500
			service.LastCheck = time.Now()
			if resp != nil {
				resp.Body.Close()
			}
		}
		gw.mu.Unlock()
	}
}

// logRequest logs a request
func (gw *Gateway) logRequest(log RequestLog) {
	gw.mu.Lock()
	defer gw.mu.Unlock()

	gw.Logs = append(gw.Logs, log)
	if len(gw.Logs) > 1000 {
		gw.Logs = gw.Logs[len(gw.Logs)-1000:]
	}
}

// GetStats returns gateway statistics
func (gw *Gateway) GetStats() map[string]interface{} {
	gw.mu.RLock()
	defer gw.mu.RUnlock()

	serviceStats := make(map[string]interface{})
	for name, service := range gw.Services {
		var requestCount int
		var totalDuration int64
		for _, log := range gw.Logs {
			if log.Service == name {
				requestCount++
				totalDuration += log.Duration
			}
		}
		avgDuration := int64(0)
		if requestCount > 0 {
			avgDuration = totalDuration / int64(requestCount)
		}
		serviceStats[name] = map[string]interface{}{
			"healthy":      service.Healthy,
			"requests":     requestCount,
			"avg_duration": avgDuration,
		}
	}

	return map[string]interface{}{
		"total_services": len(gw.Services),
		"total_requests": len(gw.Logs),
		"services":       serviceStats,
	}
}

func (gw *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if r.Method == "OPTIONS" {
		return
	}

	path := r.URL.Path

	// Admin endpoints
	switch {
	case path == "/gateway/services" && r.Method == "GET":
		gw.handleListServices(w, r)
		return
	case path == "/gateway/services" && r.Method == "POST":
		gw.handleRegisterService(w, r)
		return
	case strings.HasPrefix(path, "/gateway/services/") && r.Method == "DELETE":
		gw.handleUnregisterService(w, r)
		return
	case path == "/gateway/stats":
		gw.handleStats(w, r)
		return
	case path == "/gateway/logs":
		gw.handleLogs(w, r)
		return
	case path == "/gateway" || path == "/":
		gw.handleDashboard(w, r)
		return
	}

	// Find matching service
	start := time.Now()
	serviceName, proxy := gw.findService(path)

	if proxy == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "No service found for path",
			"path":  path,
		})
		return
	}

	// Create response recorder
	recorder := &responseRecorder{ResponseWriter: w, statusCode: 200}

	// Proxy the request
	proxy.ServeHTTP(recorder, r)

	// Log request
	gw.logRequest(RequestLog{
		Timestamp: time.Now(),
		Method:    r.Method,
		Path:      path,
		Service:   serviceName,
		Status:    recorder.statusCode,
		Duration:  time.Since(start).Milliseconds(),
		ClientIP:  getClientIP(r),
	})
}

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *responseRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func (gw *Gateway) handleListServices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	gw.mu.RLock()
	services := make([]*Service, 0, len(gw.Services))
	for _, s := range gw.Services {
		services = append(services, s)
	}
	gw.mu.RUnlock()
	json.NewEncoder(w).Encode(services)
}

func (gw *Gateway) handleRegisterService(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var input struct {
		Name   string `json:"name"`
		Target string `json:"target"`
		Prefix string `json:"prefix"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if err := gw.RegisterService(input.Name, input.Target, input.Prefix); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Service registered"})
}

func (gw *Gateway) handleUnregisterService(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	name := strings.TrimPrefix(r.URL.Path, "/gateway/services/")
	gw.UnregisterService(name)
	json.NewEncoder(w).Encode(map[string]string{"message": "Service unregistered"})
}

func (gw *Gateway) handleStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(gw.GetStats())
}

func (gw *Gateway) handleLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	gw.mu.RLock()
	logs := gw.Logs
	gw.mu.RUnlock()
	json.NewEncoder(w).Encode(logs)
}

func (gw *Gateway) handleDashboard(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Go API Gateway</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 1200px; margin: 50px auto; padding: 20px; background: #1a1a2e; color: #eee; }
        h1 { color: #e94560; }
        .card { background: #16213e; padding: 20px; border-radius: 10px; margin: 15px 0; }
        input { padding: 10px; margin: 5px; background: #0f3460; border: none; color: white; border-radius: 5px; }
        button { padding: 10px 20px; background: #e94560; color: white; border: none; border-radius: 5px; cursor: pointer; margin: 5px; }
        table { width: 100%; border-collapse: collapse; margin-top: 15px; }
        th, td { padding: 12px; text-align: left; border-bottom: 1px solid #0f3460; }
        .healthy { color: #2ecc71; } .unhealthy { color: #e74c3c; }
        .stats { display: flex; gap: 20px; }
        .stat { background: #e94560; padding: 20px; border-radius: 10px; text-align: center; flex: 1; }
        .stat h3 { margin: 0; font-size: 36px; }
    </style>
</head>
<body>
    <h1>🌐 Go API Gateway</h1>
    
    <div class="stats" id="stats"></div>
    
    <div class="card">
        <h2>➕ Register Service</h2>
        <input id="name" placeholder="Service Name">
        <input id="target" placeholder="Target URL (http://...)">
        <input id="prefix" placeholder="Path Prefix (/api/v1)">
        <button onclick="register()">Register</button>
    </div>
    
    <div class="card">
        <h2>📡 Services</h2>
        <table id="services">
            <tr><th>Name</th><th>Target</th><th>Prefix</th><th>Status</th><th>Actions</th></tr>
        </table>
    </div>
    
    <div class="card">
        <h2>📊 Recent Requests</h2>
        <table id="logs">
            <tr><th>Time</th><th>Method</th><th>Path</th><th>Service</th><th>Status</th><th>Duration</th></tr>
        </table>
    </div>
    
    <script>
    async function register() {
        await fetch('/gateway/services', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({
                name: document.getElementById('name').value,
                target: document.getElementById('target').value,
                prefix: document.getElementById('prefix').value
            })
        });
        refresh();
    }
    
    async function unregister(name) {
        await fetch('/gateway/services/' + name, {method: 'DELETE'});
        refresh();
    }
    
    async function refresh() {
        const services = await (await fetch('/gateway/services')).json();
        document.getElementById('services').innerHTML = 
            '<tr><th>Name</th><th>Target</th><th>Prefix</th><th>Status</th><th>Actions</th></tr>' +
            services.map(s => '<tr><td>' + s.name + '</td><td>' + s.target + '</td><td>' + s.prefix + '</td><td class="' + (s.healthy ? 'healthy' : 'unhealthy') + '">' + (s.healthy ? '✓ Healthy' : '✗ Down') + '</td><td><button onclick="unregister(\'' + s.name + '\')">Remove</button></td></tr>').join('');
        
        const stats = await (await fetch('/gateway/stats')).json();
        document.getElementById('stats').innerHTML = 
            '<div class="stat"><h3>' + stats.total_services + '</h3>Services</div>' +
            '<div class="stat"><h3>' + stats.total_requests + '</h3>Requests</div>';
        
        const logs = await (await fetch('/gateway/logs')).json();
        document.getElementById('logs').innerHTML = 
            '<tr><th>Time</th><th>Method</th><th>Path</th><th>Service</th><th>Status</th><th>Duration</th></tr>' +
            logs.slice(-20).reverse().map(l => '<tr><td>' + new Date(l.timestamp).toLocaleTimeString() + '</td><td>' + l.method + '</td><td>' + l.path + '</td><td>' + l.service + '</td><td>' + l.status + '</td><td>' + l.duration_ms + 'ms</td></tr>').join('');
    }
    
    refresh();
    setInterval(refresh, 5000);
    </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html")
	io.WriteString(w, html)
}

func getClientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return strings.Split(ip, ",")[0]
	}
	return strings.Split(r.RemoteAddr, ":")[0]
}

func main() {
	gateway := NewGateway()

	// Register some example services
	gateway.RegisterService("jsonplaceholder", "https://jsonplaceholder.typicode.com", "/api/posts")
	gateway.RegisterService("httpbin", "https://httpbin.org", "/api/httpbin")

	addr := ":8080"
	fmt.Println("🌐 Go API Gateway")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Gateway running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Admin Endpoints:")
	fmt.Println("   GET  /gateway/services     - List services")
	fmt.Println("   POST /gateway/services     - Register service")
	fmt.Println("   DELETE /gateway/services/:name - Remove")
	fmt.Println("   GET  /gateway/stats        - Statistics")
	fmt.Println("   GET  /gateway/logs         - Request logs")
	fmt.Println()
	fmt.Println("🖥️  Dashboard: http://localhost:8080/gateway")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, gateway))
}
