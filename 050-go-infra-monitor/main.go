package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ResourceType represents infrastructure resource types
type ResourceType string

const (
	TypeServer     ResourceType = "server"
	TypeDatabase   ResourceType = "database"
	TypeCache      ResourceType = "cache"
	TypeLoadBalancer ResourceType = "load_balancer"
	TypeStorage    ResourceType = "storage"
)

// ResourceStatus represents resource health status
type ResourceStatus string

const (
	StatusOnline   ResourceStatus = "online"
	StatusOffline  ResourceStatus = "offline"
	StatusDegraded ResourceStatus = "degraded"
	StatusUnknown  ResourceStatus = "unknown"
)

// InfraResource represents an infrastructure resource
type InfraResource struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Type        ResourceType           `json:"type"`
	Status      ResourceStatus         `json:"status"`
	Region      string                 `json:"region"`
	Provider    string                 `json:"provider"`
	Metrics     *ResourceMetrics       `json:"metrics"`
	Tags        map[string]string      `json:"tags,omitempty"`
	LastCheck   time.Time              `json:"last_check"`
	CreatedAt   time.Time              `json:"created_at"`
}

// ResourceMetrics contains resource metrics
type ResourceMetrics struct {
	CPU           float64 `json:"cpu_percent"`
	Memory        float64 `json:"memory_percent"`
	Disk          float64 `json:"disk_percent"`
	Network       float64 `json:"network_mbps"`
	Connections   int     `json:"connections"`
	ResponseTime  float64 `json:"response_time_ms"`
	RequestRate   float64 `json:"requests_per_sec"`
	ErrorRate     float64 `json:"error_rate_percent"`
}

// Alert represents an infrastructure alert
type Alert struct {
	ID         string    `json:"id"`
	ResourceID string    `json:"resource_id"`
	Severity   string    `json:"severity"` // info, warning, critical
	Message    string    `json:"message"`
	Status     string    `json:"status"` // active, acknowledged, resolved
	CreatedAt  time.Time `json:"created_at"`
	ResolvedAt time.Time `json:"resolved_at,omitempty"`
}

// InfraMonitor monitors infrastructure resources
type InfraMonitor struct {
	resources  map[string]*InfraResource
	alerts     map[string]*Alert
	mu         sync.RWMutex
	resourceID int
	alertID    int
}

// NewInfraMonitor creates a new infrastructure monitor
func NewInfraMonitor() *InfraMonitor {
	im := &InfraMonitor{
		resources: make(map[string]*InfraResource),
		alerts:    make(map[string]*Alert),
	}

	// Start metrics simulation
	go im.simulateMetrics()

	return im
}

// RegisterResource registers a new resource
func (im *InfraMonitor) RegisterResource(name string, resType ResourceType, region, provider string, tags map[string]string) *InfraResource {
	im.mu.Lock()
	defer im.mu.Unlock()

	im.resourceID++
	res := &InfraResource{
		ID:        fmt.Sprintf("res_%d", im.resourceID),
		Name:      name,
		Type:      resType,
		Status:    StatusOnline,
		Region:    region,
		Provider:  provider,
		Metrics:   &ResourceMetrics{},
		Tags:      tags,
		LastCheck: time.Now(),
		CreatedAt: time.Now(),
	}

	im.resources[res.ID] = res
	return res
}

// UpdateMetrics updates resource metrics
func (im *InfraMonitor) UpdateMetrics(id string, metrics *ResourceMetrics) error {
	im.mu.Lock()
	defer im.mu.Unlock()

	res, ok := im.resources[id]
	if !ok {
		return fmt.Errorf("resource not found: %s", id)
	}

	res.Metrics = metrics
	res.LastCheck = time.Now()

	// Update status based on metrics
	if metrics.CPU > 90 || metrics.Memory > 90 || metrics.ErrorRate > 5 {
		res.Status = StatusDegraded
		im.createAlert(res.ID, "critical", fmt.Sprintf("Resource %s is degraded", res.Name))
	} else if metrics.CPU > 70 || metrics.Memory > 70 {
		res.Status = StatusDegraded
		im.createAlert(res.ID, "warning", fmt.Sprintf("Resource %s high utilization", res.Name))
	} else {
		res.Status = StatusOnline
	}

	return nil
}

// createAlert creates a new alert (must be called with lock held)
func (im *InfraMonitor) createAlert(resourceID, severity, message string) {
	im.alertID++
	alert := &Alert{
		ID:         fmt.Sprintf("alert_%d", im.alertID),
		ResourceID: resourceID,
		Severity:   severity,
		Message:    message,
		Status:     "active",
		CreatedAt:  time.Now(),
	}
	im.alerts[alert.ID] = alert
}

// AcknowledgeAlert acknowledges an alert
func (im *InfraMonitor) AcknowledgeAlert(id string) error {
	im.mu.Lock()
	defer im.mu.Unlock()

	alert, ok := im.alerts[id]
	if !ok {
		return fmt.Errorf("alert not found: %s", id)
	}

	alert.Status = "acknowledged"
	return nil
}

// ResolveAlert resolves an alert
func (im *InfraMonitor) ResolveAlert(id string) error {
	im.mu.Lock()
	defer im.mu.Unlock()

	alert, ok := im.alerts[id]
	if !ok {
		return fmt.Errorf("alert not found: %s", id)
	}

	alert.Status = "resolved"
	alert.ResolvedAt = time.Now()
	return nil
}

// GetResources returns all resources
func (im *InfraMonitor) GetResources() []*InfraResource {
	im.mu.RLock()
	defer im.mu.RUnlock()

	result := make([]*InfraResource, 0, len(im.resources))
	for _, r := range im.resources {
		result = append(result, r)
	}
	return result
}

// GetAlerts returns all alerts
func (im *InfraMonitor) GetAlerts(status string) []*Alert {
	im.mu.RLock()
	defer im.mu.RUnlock()

	result := []*Alert{}
	for _, a := range im.alerts {
		if status == "" || a.Status == status {
			result = append(result, a)
		}
	}
	return result
}

// GetStats returns monitor statistics
func (im *InfraMonitor) GetStats() map[string]interface{} {
	im.mu.RLock()
	defer im.mu.RUnlock()

	online := 0
	degraded := 0
	offline := 0

	for _, r := range im.resources {
		switch r.Status {
		case StatusOnline:
			online++
		case StatusDegraded:
			degraded++
		case StatusOffline:
			offline++
		}
	}

	activeAlerts := 0
	criticalAlerts := 0
	for _, a := range im.alerts {
		if a.Status == "active" {
			activeAlerts++
			if a.Severity == "critical" {
				criticalAlerts++
			}
		}
	}

	return map[string]interface{}{
		"total_resources": len(im.resources),
		"online":          online,
		"degraded":        degraded,
		"offline":         offline,
		"total_alerts":    len(im.alerts),
		"active_alerts":   activeAlerts,
		"critical_alerts": criticalAlerts,
	}
}

// simulateMetrics generates simulated metrics
func (im *InfraMonitor) simulateMetrics() {
	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		im.mu.Lock()
		for _, res := range im.resources {
			res.Metrics = &ResourceMetrics{
				CPU:          30 + rand.Float64()*50,
				Memory:       40 + rand.Float64()*40,
				Disk:         20 + rand.Float64()*60,
				Network:      10 + rand.Float64()*100,
				Connections:  50 + rand.Intn(200),
				ResponseTime: 5 + rand.Float64()*50,
				RequestRate:  100 + rand.Float64()*500,
				ErrorRate:    rand.Float64() * 3,
			}
			res.LastCheck = time.Now()

			// Occasionally simulate issues
			if rand.Float64() < 0.1 {
				res.Metrics.CPU = 85 + rand.Float64()*15
				res.Status = StatusDegraded
			} else {
				res.Status = StatusOnline
			}
		}
		im.mu.Unlock()
	}
}

// Server handles HTTP requests
type Server struct {
	monitor *InfraMonitor
}

func NewServer(monitor *InfraMonitor) *Server {
	return &Server{monitor: monitor}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/resources" && r.Method == "GET":
		s.handleListResources(w, r)
	case path == "/api/resources" && r.Method == "POST":
		s.handleRegisterResource(w, r)
	case path == "/api/alerts" && r.Method == "GET":
		s.handleListAlerts(w, r)
	case strings.HasPrefix(path, "/api/alerts/") && r.Method == "PUT":
		s.handleUpdateAlert(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListResources(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.monitor.GetResources())
}

func (s *Server) handleRegisterResource(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string            `json:"name"`
		Type     ResourceType      `json:"type"`
		Region   string            `json:"region"`
		Provider string            `json:"provider"`
		Tags     map[string]string `json:"tags"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	res := s.monitor.RegisterResource(input.Name, input.Type, input.Region, input.Provider, input.Tags)
	json.NewEncoder(w).Encode(res)
}

func (s *Server) handleListAlerts(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	json.NewEncoder(w).Encode(s.monitor.GetAlerts(status))
}

func (s *Server) handleUpdateAlert(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/alerts/")
	id = strings.TrimSuffix(id, "/acknowledge")
	id = strings.TrimSuffix(id, "/resolve")

	var err error
	if strings.Contains(r.URL.Path, "/acknowledge") {
		err = s.monitor.AcknowledgeAlert(id)
	} else if strings.Contains(r.URL.Path, "/resolve") {
		err = s.monitor.ResolveAlert(id)
	}

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "OK"})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.monitor.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Infra Monitor</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#4caf50}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#4caf50}
.resource{background:#0f3460;padding:15px;border-radius:8px;margin:10px 0;display:flex;justify-content:space-between;align-items:center}
.online{border-left:4px solid #4caf50}.degraded{border-left:4px solid #ff9800}.offline{border-left:4px solid #f44336}
.metrics{font-size:12px;color:#95a5a6}
.alert{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0}
.critical{border-left:4px solid #f44336}.warning{border-left:4px solid #ff9800}.info{border-left:4px solid #2196f3}
</style>
</head>
<body>
<h1>🖥️ Go Infra Monitor</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>📊 Resources</h3>
<div id="resources"></div>
</div>
<div class="card">
<h3>🔔 Active Alerts</h3>
<div id="alerts"></div>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_resources+'</h3>Resources</div>'+
        '<div class="stat"><h3>'+stats.online+'</h3>Online</div>'+
        '<div class="stat"><h3>'+stats.degraded+'</h3>Degraded</div>'+
        '<div class="stat"><h3>'+stats.active_alerts+'</h3>Alerts</div>';
    const resources=await(await fetch('/api/resources')).json();
    document.getElementById('resources').innerHTML=(resources||[]).map(r=>
        '<div class="resource '+r.status+'"><div><strong>'+r.name+'</strong> ('+r.type+') <span class="metrics">CPU:'+r.metrics.cpu_percent.toFixed(1)+'%% | Mem:'+r.metrics.memory_percent.toFixed(1)+'%% | '+r.region+'</span></div><div>'+r.status+'</div></div>'
    ).join('')||'<p>No resources</p>';
    const alerts=await(await fetch('/api/alerts?status=active')).json();
    document.getElementById('alerts').innerHTML=(alerts||[]).map(a=>
        '<div class="alert '+a.severity+'">'+a.message+' <small style="float:right">'+new Date(a.created_at).toLocaleTimeString()+'</small></div>'
    ).join('')||'<p>No active alerts</p>';
}
loadData();setInterval(loadData,5000);
</script>
</body>
</html>`)
}

func main() {
	monitor := NewInfraMonitor()

	// Register demo resources
	monitor.RegisterResource("web-server-1", TypeServer, "us-east-1", "aws", map[string]string{"env": "prod"})
	monitor.RegisterResource("web-server-2", TypeServer, "us-east-1", "aws", map[string]string{"env": "prod"})
	monitor.RegisterResource("api-server-1", TypeServer, "us-west-2", "aws", map[string]string{"env": "prod"})
	monitor.RegisterResource("postgres-primary", TypeDatabase, "us-east-1", "aws", map[string]string{"role": "primary"})
	monitor.RegisterResource("redis-cluster", TypeCache, "us-east-1", "aws", nil)
	monitor.RegisterResource("main-lb", TypeLoadBalancer, "us-east-1", "aws", nil)

	server := NewServer(monitor)

	addr := ":8080"
	fmt.Println("🖥️ Go Infra Monitor")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/resources - List resources")
	fmt.Println("   POST /api/resources - Register resource")
	fmt.Println("   GET  /api/alerts    - List alerts")
	fmt.Println("   PUT  /api/alerts/:id/acknowledge")
	fmt.Println("   PUT  /api/alerts/:id/resolve")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
