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

// ServiceInstance represents a registered service instance
type ServiceInstance struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Host        string            `json:"host"`
	Port        int               `json:"port"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Status      string            `json:"status"` // UP, DOWN, OUT_OF_SERVICE
	RegisteredAt time.Time        `json:"registered_at"`
	LastHeartbeat time.Time       `json:"last_heartbeat"`
	HealthCheck  string           `json:"health_check,omitempty"` // URL for health checks
}

// ServiceRegistry manages service registration and discovery
type ServiceRegistry struct {
	services   map[string][]*ServiceInstance // service name -> instances
	mu         sync.RWMutex
	heartbeatTTL time.Duration
}

// NewServiceRegistry creates a new service registry
func NewServiceRegistry() *ServiceRegistry {
	sr := &ServiceRegistry{
		services:     make(map[string][]*ServiceInstance),
		heartbeatTTL: 30 * time.Second,
	}

	// Start health check goroutine
	go sr.healthCheckLoop()

	return sr
}

// Register registers a new service instance
func (sr *ServiceRegistry) Register(instance *ServiceInstance) {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	if instance.ID == "" {
		instance.ID = fmt.Sprintf("%s-%s-%d", instance.Name, instance.Host, instance.Port)
	}
	instance.RegisteredAt = time.Now()
	instance.LastHeartbeat = time.Now()
	instance.Status = "UP"

	// Check if already exists, update if so
	instances := sr.services[instance.Name]
	for i, inst := range instances {
		if inst.ID == instance.ID {
			instances[i] = instance
			return
		}
	}

	sr.services[instance.Name] = append(instances, instance)
}

// Deregister removes a service instance
func (sr *ServiceRegistry) Deregister(serviceName, instanceID string) bool {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	instances := sr.services[serviceName]
	for i, inst := range instances {
		if inst.ID == instanceID {
			sr.services[serviceName] = append(instances[:i], instances[i+1:]...)
			return true
		}
	}
	return false
}

// Heartbeat updates the last heartbeat time
func (sr *ServiceRegistry) Heartbeat(serviceName, instanceID string) bool {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	instances := sr.services[serviceName]
	for _, inst := range instances {
		if inst.ID == instanceID {
			inst.LastHeartbeat = time.Now()
			inst.Status = "UP"
			return true
		}
	}
	return false
}

// Discover returns healthy instances of a service
func (sr *ServiceRegistry) Discover(serviceName string) []*ServiceInstance {
	sr.mu.RLock()
	defer sr.mu.RUnlock()

	var healthy []*ServiceInstance
	for _, inst := range sr.services[serviceName] {
		if inst.Status == "UP" {
			healthy = append(healthy, inst)
		}
	}
	return healthy
}

// GetAll returns all registered services
func (sr *ServiceRegistry) GetAll() map[string][]*ServiceInstance {
	sr.mu.RLock()
	defer sr.mu.RUnlock()

	result := make(map[string][]*ServiceInstance)
	for name, instances := range sr.services {
		result[name] = instances
	}
	return result
}

// GetStats returns registry statistics
func (sr *ServiceRegistry) GetStats() map[string]interface{} {
	sr.mu.RLock()
	defer sr.mu.RUnlock()

	totalInstances := 0
	healthyInstances := 0
	serviceCount := len(sr.services)

	for _, instances := range sr.services {
		totalInstances += len(instances)
		for _, inst := range instances {
			if inst.Status == "UP" {
				healthyInstances++
			}
		}
	}

	return map[string]interface{}{
		"services":          serviceCount,
		"total_instances":   totalInstances,
		"healthy_instances": healthyInstances,
		"heartbeat_ttl_sec": sr.heartbeatTTL.Seconds(),
	}
}

// healthCheckLoop periodically checks for expired instances
func (sr *ServiceRegistry) healthCheckLoop() {
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		sr.mu.Lock()
		now := time.Now()
		for _, instances := range sr.services {
			for _, inst := range instances {
				if now.Sub(inst.LastHeartbeat) > sr.heartbeatTTL {
					inst.Status = "DOWN"
				}
			}
		}
		sr.mu.Unlock()
	}
}

// Server handles HTTP requests
type Server struct {
	registry *ServiceRegistry
}

func NewServer(registry *ServiceRegistry) *Server {
	return &Server{registry: registry}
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
	case path == "/api/register" && r.Method == "POST":
		s.handleRegister(w, r)
	case path == "/api/deregister" && r.Method == "DELETE":
		s.handleDeregister(w, r)
	case path == "/api/heartbeat" && r.Method == "PUT":
		s.handleHeartbeat(w, r)
	case strings.HasPrefix(path, "/api/discover/") && r.Method == "GET":
		s.handleDiscover(w, r)
	case path == "/api/services" && r.Method == "GET":
		s.handleGetAll(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var instance ServiceInstance
	if err := json.NewDecoder(r.Body).Decode(&instance); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	s.registry.Register(&instance)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Registered",
		"id":      instance.ID,
	})
}

func (s *Server) handleDeregister(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
		ID   string `json:"id"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if s.registry.Deregister(input.Name, input.ID) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Deregistered"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Instance not found"})
	}
}

func (s *Server) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
		ID   string `json:"id"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if s.registry.Heartbeat(input.Name, input.ID) {
		json.NewEncoder(w).Encode(map[string]string{"message": "OK"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Instance not found"})
	}
}

func (s *Server) handleDiscover(w http.ResponseWriter, r *http.Request) {
	serviceName := strings.TrimPrefix(r.URL.Path, "/api/discover/")
	instances := s.registry.Discover(serviceName)
	json.NewEncoder(w).Encode(instances)
}

func (s *Server) handleGetAll(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.registry.GetAll())
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.registry.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Service Discovery</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#9b59b6}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#9b59b6;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(3,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#9b59b6}
.service{background:#0f3460;padding:15px;border-radius:8px;margin:10px 0}
.instance{display:inline-block;padding:8px 12px;margin:5px;border-radius:5px;font-size:12px}
.UP{background:#27ae60}.DOWN{background:#e74c3c}.OUT_OF_SERVICE{background:#f39c12}
</style>
</head>
<body>
<h1>🔍 Go Service Discovery</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Register Service</h3>
<input id="name" placeholder="Service name" value="user-service">
<input id="host" placeholder="Host" value="localhost">
<input id="port" type="number" placeholder="Port" value="8081">
<button onclick="registerService()">Register</button>
</div>
<div class="card">
<h3>📋 Services</h3>
<div id="services"></div>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.services+'</h3>Services</div>'+
        '<div class="stat"><h3>'+stats.total_instances+'</h3>Instances</div>'+
        '<div class="stat"><h3>'+stats.healthy_instances+'</h3>Healthy</div>';
    const services=await(await fetch('/api/services')).json();
    let html='';
    for(let name in services){
        html+='<div class="service"><strong>'+name+'</strong><br>';
        (services[name]||[]).forEach(inst=>{
            html+='<span class="instance '+inst.status+'">'+inst.host+':'+inst.port+' ('+inst.status+')</span>';
        });
        html+='</div>';
    }
    document.getElementById('services').innerHTML=html||'<p>No services registered</p>';
}
async function registerService(){
    await fetch('/api/register',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('name').value,
        host:document.getElementById('host').value,
        port:parseInt(document.getElementById('port').value)
    })});loadData();
}
loadData();setInterval(loadData,5000);
</script>
</body>
</html>`)
}

func main() {
	registry := NewServiceRegistry()

	// Register some demo services
	registry.Register(&ServiceInstance{Name: "user-service", Host: "192.168.1.10", Port: 8081})
	registry.Register(&ServiceInstance{Name: "user-service", Host: "192.168.1.11", Port: 8081})
	registry.Register(&ServiceInstance{Name: "order-service", Host: "192.168.1.20", Port: 8082})
	registry.Register(&ServiceInstance{Name: "payment-service", Host: "192.168.1.30", Port: 8083})

	server := NewServer(registry)

	addr := ":8080"
	fmt.Println("🔍 Go Service Discovery")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST   /api/register      - Register instance")
	fmt.Println("   DELETE /api/deregister    - Deregister")
	fmt.Println("   PUT    /api/heartbeat     - Send heartbeat")
	fmt.Println("   GET    /api/discover/:svc - Discover healthy")
	fmt.Println("   GET    /api/services      - List all")
	fmt.Println("   GET    /api/stats         - Statistics")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
