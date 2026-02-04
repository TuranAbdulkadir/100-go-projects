package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// MetricType represents the type of metric
type MetricType string

const (
	TypeCounter   MetricType = "counter"
	TypeGauge     MetricType = "gauge"
	TypeHistogram MetricType = "histogram"
	TypeSummary   MetricType = "summary"
)

// Metric represents a single metric
type Metric struct {
	Name      string            `json:"name"`
	Type      MetricType        `json:"type"`
	Help      string            `json:"help"`
	Labels    map[string]string `json:"labels,omitempty"`
	Value     float64           `json:"value"`
	Timestamp time.Time         `json:"timestamp"`
}

// MetricSeries represents a time series for a metric
type MetricSeries struct {
	Name   string            `json:"name"`
	Type   MetricType        `json:"type"`
	Labels map[string]string `json:"labels"`
	Points []DataPoint       `json:"points"`
}

// DataPoint represents a single data point
type DataPoint struct {
	Value     float64   `json:"value"`
	Timestamp time.Time `json:"timestamp"`
}

// Alert represents an alert rule
type Alert struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Expression string    `json:"expression"` // metric > threshold
	Threshold  float64   `json:"threshold"`
	Metric     string    `json:"metric"`
	Status     string    `json:"status"` // inactive, pending, firing
	FiredAt    time.Time `json:"fired_at,omitempty"`
}

// MetricsCollector collects and stores metrics
type MetricsCollector struct {
	metrics    map[string]*MetricSeries // key: metric_name{labels}
	alerts     map[string]*Alert
	retention  time.Duration
	mu         sync.RWMutex
	alertID    int
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector(retention time.Duration) *MetricsCollector {
	mc := &MetricsCollector{
		metrics:   make(map[string]*MetricSeries),
		alerts:    make(map[string]*Alert),
		retention: retention,
	}

	// Start cleanup goroutine
	go mc.cleanup()

	// Start demo metrics generator
	go mc.generateDemoMetrics()

	return mc
}

// Push pushes a metric to the collector
func (mc *MetricsCollector) Push(metric *Metric) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	key := mc.metricKey(metric.Name, metric.Labels)

	series, ok := mc.metrics[key]
	if !ok {
		series = &MetricSeries{
			Name:   metric.Name,
			Type:   metric.Type,
			Labels: metric.Labels,
			Points: []DataPoint{},
		}
		mc.metrics[key] = series
	}

	series.Points = append(series.Points, DataPoint{
		Value:     metric.Value,
		Timestamp: metric.Timestamp,
	})

	// Check alerts
	go mc.checkAlerts(metric)
}

// metricKey generates a unique key for a metric with labels
func (mc *MetricsCollector) metricKey(name string, labels map[string]string) string {
	if len(labels) == 0 {
		return name
	}

	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(labels))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, labels[k]))
	}

	return fmt.Sprintf("%s{%s}", name, strings.Join(parts, ","))
}

// Query queries metrics
func (mc *MetricsCollector) Query(name string, start, end time.Time) []*MetricSeries {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	result := []*MetricSeries{}

	for key, series := range mc.metrics {
		if strings.HasPrefix(key, name) {
			filtered := &MetricSeries{
				Name:   series.Name,
				Type:   series.Type,
				Labels: series.Labels,
				Points: []DataPoint{},
			}

			for _, p := range series.Points {
				if (start.IsZero() || !p.Timestamp.Before(start)) &&
					(end.IsZero() || !p.Timestamp.After(end)) {
					filtered.Points = append(filtered.Points, p)
				}
			}

			if len(filtered.Points) > 0 {
				result = append(result, filtered)
			}
		}
	}

	return result
}

// GetLatest returns the latest value for each metric
func (mc *MetricsCollector) GetLatest() []Metric {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	result := []Metric{}

	for _, series := range mc.metrics {
		if len(series.Points) > 0 {
			latest := series.Points[len(series.Points)-1]
			result = append(result, Metric{
				Name:      series.Name,
				Type:      series.Type,
				Labels:    series.Labels,
				Value:     latest.Value,
				Timestamp: latest.Timestamp,
			})
		}
	}

	return result
}

// CreateAlert creates an alert rule
func (mc *MetricsCollector) CreateAlert(name, metric string, threshold float64) *Alert {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.alertID++
	alert := &Alert{
		ID:         fmt.Sprintf("alert_%d", mc.alertID),
		Name:       name,
		Metric:     metric,
		Expression: fmt.Sprintf("%s > %.2f", metric, threshold),
		Threshold:  threshold,
		Status:     "inactive",
	}

	mc.alerts[alert.ID] = alert
	return alert
}

// checkAlerts checks if any alerts should fire
func (mc *MetricsCollector) checkAlerts(metric *Metric) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	for _, alert := range mc.alerts {
		if alert.Metric == metric.Name {
			if metric.Value > alert.Threshold {
				if alert.Status != "firing" {
					alert.Status = "firing"
					alert.FiredAt = time.Now()
				}
			} else {
				alert.Status = "inactive"
			}
		}
	}
}

// GetAlerts returns all alerts
func (mc *MetricsCollector) GetAlerts() []*Alert {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	result := make([]*Alert, 0, len(mc.alerts))
	for _, a := range mc.alerts {
		result = append(result, a)
	}
	return result
}

// cleanup removes old data points
func (mc *MetricsCollector) cleanup() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		mc.mu.Lock()
		cutoff := time.Now().Add(-mc.retention)

		for _, series := range mc.metrics {
			filtered := []DataPoint{}
			for _, p := range series.Points {
				if p.Timestamp.After(cutoff) {
					filtered = append(filtered, p)
				}
			}
			series.Points = filtered
		}
		mc.mu.Unlock()
	}
}

// generateDemoMetrics generates demo metrics
func (mc *MetricsCollector) generateDemoMetrics() {
	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		// CPU usage
		mc.Push(&Metric{
			Name:      "cpu_usage",
			Type:      TypeGauge,
			Labels:    map[string]string{"host": "server1"},
			Value:     30 + rand.Float64()*50,
			Timestamp: time.Now(),
		})

		// Memory usage
		mc.Push(&Metric{
			Name:      "memory_usage",
			Type:      TypeGauge,
			Labels:    map[string]string{"host": "server1"},
			Value:     40 + rand.Float64()*40,
			Timestamp: time.Now(),
		})

		// Request count
		mc.Push(&Metric{
			Name:      "http_requests_total",
			Type:      TypeCounter,
			Labels:    map[string]string{"method": "GET", "status": "200"},
			Value:     float64(100 + rand.Intn(50)),
			Timestamp: time.Now(),
		})

		// Request latency
		mc.Push(&Metric{
			Name:      "http_request_duration_ms",
			Type:      TypeHistogram,
			Labels:    map[string]string{"path": "/api"},
			Value:     10 + rand.Float64()*100,
			Timestamp: time.Now(),
		})
	}
}

// GetStats returns collector statistics
func (mc *MetricsCollector) GetStats() map[string]interface{} {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	totalPoints := 0
	for _, series := range mc.metrics {
		totalPoints += len(series.Points)
	}

	firingAlerts := 0
	for _, a := range mc.alerts {
		if a.Status == "firing" {
			firingAlerts++
		}
	}

	return map[string]interface{}{
		"total_series":   len(mc.metrics),
		"total_points":   totalPoints,
		"total_alerts":   len(mc.alerts),
		"firing_alerts":  firingAlerts,
		"retention":      mc.retention.String(),
	}
}

// Server handles HTTP requests
type Server struct {
	collector *MetricsCollector
}

func NewServer(collector *MetricsCollector) *Server {
	return &Server{collector: collector}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/push" && r.Method == "POST":
		s.handlePush(w, r)
	case path == "/api/query" && r.Method == "GET":
		s.handleQuery(w, r)
	case path == "/api/latest" && r.Method == "GET":
		s.handleLatest(w, r)
	case path == "/api/alerts" && r.Method == "GET":
		s.handleListAlerts(w, r)
	case path == "/api/alerts" && r.Method == "POST":
		s.handleCreateAlert(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handlePush(w http.ResponseWriter, r *http.Request) {
	var metric Metric
	if err := json.NewDecoder(r.Body).Decode(&metric); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if metric.Timestamp.IsZero() {
		metric.Timestamp = time.Now()
	}

	s.collector.Push(&metric)
	json.NewEncoder(w).Encode(map[string]string{"message": "OK"})
}

func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	result := s.collector.Query(name, time.Time{}, time.Time{})
	json.NewEncoder(w).Encode(result)
}

func (s *Server) handleLatest(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.collector.GetLatest())
}

func (s *Server) handleListAlerts(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.collector.GetAlerts())
}

func (s *Server) handleCreateAlert(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name      string  `json:"name"`
		Metric    string  `json:"metric"`
		Threshold float64 `json:"threshold"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	alert := s.collector.CreateAlert(input.Name, input.Metric, input.Threshold)
	json.NewEncoder(w).Encode(alert)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.collector.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Metrics Collector</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#ff6f61}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#ff6f61;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#ff6f61}
table{width:100%%;border-collapse:collapse;font-size:13px}th,td{padding:6px;text-align:left;border-bottom:1px solid #0f3460}
.firing{color:#e74c3c}.inactive{color:#27ae60}
</style>
</head>
<body>
<h1>📊 Go Metrics Collector</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Create Alert</h3>
<input id="alertName" placeholder="Alert name" value="High CPU">
<input id="alertMetric" placeholder="Metric" value="cpu_usage">
<input id="threshold" type="number" placeholder="Threshold" value="80">
<button onclick="createAlert()">Create</button>
</div>
<div class="card">
<h3>📈 Latest Metrics</h3>
<table id="metrics"><tr><th>Name</th><th>Labels</th><th>Value</th><th>Time</th></tr></table>
</div>
<div class="card">
<h3>🔔 Alerts</h3>
<table id="alerts"><tr><th>Name</th><th>Expression</th><th>Status</th></tr></table>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_series+'</h3>Series</div>'+
        '<div class="stat"><h3>'+stats.total_points+'</h3>Points</div>'+
        '<div class="stat"><h3>'+stats.total_alerts+'</h3>Alerts</div>'+
        '<div class="stat"><h3>'+stats.firing_alerts+'</h3>Firing</div>';
    const metrics=await(await fetch('/api/latest')).json();
    document.getElementById('metrics').innerHTML='<tr><th>Name</th><th>Labels</th><th>Value</th><th>Time</th></tr>'+
        (metrics||[]).map(m=>'<tr><td>'+m.name+'</td><td>'+JSON.stringify(m.labels||{})+'</td><td>'+m.value.toFixed(2)+'</td><td>'+new Date(m.timestamp).toLocaleTimeString()+'</td></tr>').join('');
    const alerts=await(await fetch('/api/alerts')).json();
    document.getElementById('alerts').innerHTML='<tr><th>Name</th><th>Expression</th><th>Status</th></tr>'+
        (alerts||[]).map(a=>'<tr><td>'+a.name+'</td><td>'+a.expression+'</td><td class="'+a.status+'">'+a.status+'</td></tr>').join('');
}
async function createAlert(){
    await fetch('/api/alerts',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('alertName').value,
        metric:document.getElementById('alertMetric').value,
        threshold:parseFloat(document.getElementById('threshold').value)})});loadData();
}
loadData();setInterval(loadData,5000);
</script>
</body>
</html>`)
}

func main() {
	collector := NewMetricsCollector(time.Hour)

	// Create demo alerts
	collector.CreateAlert("High CPU", "cpu_usage", 70)
	collector.CreateAlert("High Memory", "memory_usage", 80)

	server := NewServer(collector)

	addr := ":8080"
	fmt.Println("📊 Go Metrics Collector")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/push   - Push metric")
	fmt.Println("   GET  /api/query  - Query metrics")
	fmt.Println("   GET  /api/latest - Latest values")
	fmt.Println("   GET  /api/alerts - List alerts")
	fmt.Println("   POST /api/alerts - Create alert")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
