package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// AnomalyType represents types of anomalies
type AnomalyType string

const (
	AnomalySpike     AnomalyType = "spike"
	AnomalyDrop      AnomalyType = "drop"
	AnomalyTrend     AnomalyType = "trend"
	AnomalyOutlier   AnomalyType = "outlier"
	AnomalyPattern   AnomalyType = "pattern"
)

// SeverityLevel represents anomaly severity
type SeverityLevel string

const (
	SeverityLow      SeverityLevel = "low"
	SeverityMedium   SeverityLevel = "medium"
	SeverityHigh     SeverityLevel = "high"
	SeverityCritical SeverityLevel = "critical"
)

// DataPoint represents a time series point
type DataPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Label     string    `json:"label,omitempty"`
}

// Anomaly represents a detected anomaly
type Anomaly struct {
	ID          string        `json:"id"`
	Type        AnomalyType   `json:"type"`
	Severity    SeverityLevel `json:"severity"`
	Value       float64       `json:"value"`
	Expected    float64       `json:"expected"`
	Deviation   float64       `json:"deviation"`
	Timestamp   time.Time     `json:"timestamp"`
	Description string        `json:"description"`
	MetricName  string        `json:"metric_name"`
}

// Metric represents a monitored metric
type Metric struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	DataPoints []*DataPoint `json:"data_points,omitempty"`
	Mean       float64      `json:"mean"`
	StdDev     float64      `json:"std_dev"`
	Min        float64      `json:"min"`
	Max        float64      `json:"max"`
	Threshold  float64      `json:"threshold"` // Z-score threshold
}

// AnomalyDetector detects anomalies
type AnomalyDetector struct {
	metrics     map[string]*Metric
	anomalies   []*Anomaly
	mu          sync.RWMutex
	metricID    int
	anomalyID   int
	running     bool
}

// NewAnomalyDetector creates a new detector
func NewAnomalyDetector() *AnomalyDetector {
	ad := &AnomalyDetector{
		metrics:   make(map[string]*Metric),
		anomalies: []*Anomaly{},
	}

	// Initialize with sample metrics
	ad.initSampleMetrics()

	// Start data generator
	go ad.generateData()

	return ad
}

// initSampleMetrics creates sample metrics
func (ad *AnomalyDetector) initSampleMetrics() {
	metrics := []string{"cpu_usage", "memory_usage", "response_time", "error_rate"}
	baselines := []float64{50, 60, 100, 1}

	for i, name := range metrics {
		ad.metricID++
		ad.metrics[fmt.Sprintf("metric_%d", ad.metricID)] = &Metric{
			ID:        fmt.Sprintf("metric_%d", ad.metricID),
			Name:      name,
			Mean:      baselines[i],
			StdDev:    baselines[i] * 0.1,
			Threshold: 3.0, // 3 sigma
		}
	}
}

// generateData simulates metric data
func (ad *AnomalyDetector) generateData() {
	ad.running = true
	ticker := time.NewTicker(1 * time.Second)

	for range ticker.C {
		if !ad.running {
			return
		}

		ad.mu.Lock()

		for _, metric := range ad.metrics {
			// Generate normal value with occasional anomalies
			value := metric.Mean + rand.NormFloat64()*metric.StdDev

			// Inject anomalies occasionally (5% chance)
			isAnomaly := false
			var anomalyType AnomalyType

			if rand.Float64() < 0.05 {
				isAnomaly = true
				if rand.Float64() < 0.5 {
					value = metric.Mean + metric.StdDev*4*(rand.Float64()+0.5) // Spike
					anomalyType = AnomalySpike
				} else {
					value = metric.Mean - metric.StdDev*4*(rand.Float64()+0.5) // Drop
					anomalyType = AnomalyDrop
				}
			}

			// Ensure non-negative for certain metrics
			if strings.Contains(metric.Name, "usage") || strings.Contains(metric.Name, "rate") {
				if value < 0 {
					value = 0
				}
				if value > 100 && strings.Contains(metric.Name, "usage") {
					value = 100
				}
			}

			// Add data point
			dp := &DataPoint{
				Timestamp: time.Now(),
				Value:     value,
			}
			metric.DataPoints = append(metric.DataPoints, dp)

			// Keep only last 100 points
			if len(metric.DataPoints) > 100 {
				metric.DataPoints = metric.DataPoints[len(metric.DataPoints)-100:]
			}

			// Update statistics
			ad.updateStatistics(metric)

			// Detect anomaly
			if isAnomaly {
				ad.recordAnomaly(metric, value, anomalyType)
			} else {
				// Also check using statistical methods
				ad.detectAnomaly(metric, dp)
			}
		}

		ad.mu.Unlock()
	}
}

// updateStatistics updates metric statistics
func (ad *AnomalyDetector) updateStatistics(metric *Metric) {
	if len(metric.DataPoints) == 0 {
		return
	}

	// Calculate mean
	sum := 0.0
	min := metric.DataPoints[0].Value
	max := metric.DataPoints[0].Value

	for _, dp := range metric.DataPoints {
		sum += dp.Value
		if dp.Value < min {
			min = dp.Value
		}
		if dp.Value > max {
			max = dp.Value
		}
	}

	mean := sum / float64(len(metric.DataPoints))

	// Calculate standard deviation
	variance := 0.0
	for _, dp := range metric.DataPoints {
		diff := dp.Value - mean
		variance += diff * diff
	}
	variance /= float64(len(metric.DataPoints))
	stdDev := math.Sqrt(variance)

	// Update with exponential moving average
	alpha := 0.1
	metric.Mean = alpha*mean + (1-alpha)*metric.Mean
	metric.StdDev = alpha*stdDev + (1-alpha)*metric.StdDev
	metric.Min = min
	metric.Max = max
}

// detectAnomaly detects anomalies using Z-score
func (ad *AnomalyDetector) detectAnomaly(metric *Metric, dp *DataPoint) {
	if metric.StdDev == 0 {
		return
	}

	zScore := math.Abs(dp.Value-metric.Mean) / metric.StdDev

	if zScore > metric.Threshold {
		var anomalyType AnomalyType
		if dp.Value > metric.Mean {
			anomalyType = AnomalySpike
		} else {
			anomalyType = AnomalyDrop
		}
		ad.recordAnomaly(metric, dp.Value, anomalyType)
	}
}

// recordAnomaly records a detected anomaly
func (ad *AnomalyDetector) recordAnomaly(metric *Metric, value float64, aType AnomalyType) {
	ad.anomalyID++

	deviation := 0.0
	if metric.StdDev > 0 {
		deviation = math.Abs(value-metric.Mean) / metric.StdDev
	}

	severity := SeverityLow
	if deviation > 5 {
		severity = SeverityCritical
	} else if deviation > 4 {
		severity = SeverityHigh
	} else if deviation > 3 {
		severity = SeverityMedium
	}

	anomaly := &Anomaly{
		ID:          fmt.Sprintf("anomaly_%d", ad.anomalyID),
		Type:        aType,
		Severity:    severity,
		Value:       value,
		Expected:    metric.Mean,
		Deviation:   deviation,
		Timestamp:   time.Now(),
		MetricName:  metric.Name,
		Description: fmt.Sprintf("%s detected in %s: %.2f (expected: %.2f, %.1fσ)", aType, metric.Name, value, metric.Mean, deviation),
	}

	ad.anomalies = append(ad.anomalies, anomaly)

	// Keep only last 100 anomalies
	if len(ad.anomalies) > 100 {
		ad.anomalies = ad.anomalies[len(ad.anomalies)-100:]
	}
}

// CreateMetric creates a custom metric
func (ad *AnomalyDetector) CreateMetric(name string, threshold float64) *Metric {
	ad.mu.Lock()
	defer ad.mu.Unlock()

	ad.metricID++

	metric := &Metric{
		ID:        fmt.Sprintf("metric_%d", ad.metricID),
		Name:      name,
		Mean:      50,
		StdDev:    5,
		Threshold: threshold,
	}

	ad.metrics[metric.ID] = metric
	return metric
}

// AddDataPoint adds a data point to a metric
func (ad *AnomalyDetector) AddDataPoint(metricID string, value float64) error {
	ad.mu.Lock()
	defer ad.mu.Unlock()

	metric, ok := ad.metrics[metricID]
	if !ok {
		return fmt.Errorf("metric not found")
	}

	dp := &DataPoint{
		Timestamp: time.Now(),
		Value:     value,
	}

	metric.DataPoints = append(metric.DataPoints, dp)
	ad.updateStatistics(metric)
	ad.detectAnomaly(metric, dp)

	return nil
}

// GetAnomalies returns recent anomalies
func (ad *AnomalyDetector) GetAnomalies(limit int) []*Anomaly {
	ad.mu.RLock()
	defer ad.mu.RUnlock()

	if limit > len(ad.anomalies) {
		limit = len(ad.anomalies)
	}

	// Return most recent
	result := make([]*Anomaly, limit)
	for i := 0; i < limit; i++ {
		result[i] = ad.anomalies[len(ad.anomalies)-1-i]
	}

	return result
}

// GetMetrics returns all metrics
func (ad *AnomalyDetector) GetMetrics() []*Metric {
	ad.mu.RLock()
	defer ad.mu.RUnlock()

	result := make([]*Metric, 0, len(ad.metrics))
	for _, m := range ad.metrics {
		// Don't include all data points in list
		metricCopy := *m
		if len(metricCopy.DataPoints) > 10 {
			metricCopy.DataPoints = metricCopy.DataPoints[len(metricCopy.DataPoints)-10:]
		}
		result = append(result, &metricCopy)
	}

	// Sort by name
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	return result
}

// GetStats returns detector statistics
func (ad *AnomalyDetector) GetStats() map[string]interface{} {
	ad.mu.RLock()
	defer ad.mu.RUnlock()

	severityCounts := make(map[SeverityLevel]int)
	for _, a := range ad.anomalies {
		severityCounts[a.Severity]++
	}

	return map[string]interface{}{
		"total_metrics":   len(ad.metrics),
		"total_anomalies": len(ad.anomalies),
		"by_severity":     severityCounts,
	}
}

// Server handles HTTP requests
type Server struct {
	detector *AnomalyDetector
}

func NewServer(detector *AnomalyDetector) *Server {
	return &Server{detector: detector}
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
	case path == "/api/metrics" && r.Method == "GET":
		s.handleGetMetrics(w, r)
	case path == "/api/metrics" && r.Method == "POST":
		s.handleCreateMetric(w, r)
	case path == "/api/data" && r.Method == "POST":
		s.handleAddData(w, r)
	case path == "/api/anomalies" && r.Method == "GET":
		s.handleGetAnomalies(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleGetMetrics(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.detector.GetMetrics())
}

func (s *Server) handleCreateMetric(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name      string  `json:"name"`
		Threshold float64 `json:"threshold"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.Threshold == 0 {
		input.Threshold = 3.0
	}

	json.NewEncoder(w).Encode(s.detector.CreateMetric(input.Name, input.Threshold))
}

func (s *Server) handleAddData(w http.ResponseWriter, r *http.Request) {
	var input struct {
		MetricID string  `json:"metric_id"`
		Value    float64 `json:"value"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if err := s.detector.AddDataPoint(input.MetricID, input.Value); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Data added"})
}

func (s *Server) handleGetAnomalies(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.detector.GetAnomalies(50))
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.detector.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Anomaly Detector</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#ff5722}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#ff5722}
.metric{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0}
.anomaly{padding:10px;border-radius:5px;margin:5px 0}
.critical{background:#e74c3c}.high{background:#e67e22}.medium{background:#f39c12}.low{background:#27ae60}
.bar{height:8px;background:#16213e;border-radius:4px;overflow:hidden}
.bar-fill{height:100%%;background:#ff5722;transition:width 0.3s}
</style>
</head>
<body>
<h1>🔍 Go Anomaly Detector</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>📊 Metrics</h3>
<div id="metrics"></div>
</div>
<div class="card">
<h3>⚠️ Recent Anomalies</h3>
<div id="anomalies"></div>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    const sev=stats.by_severity||{};
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_metrics+'</h3>Metrics</div>'+
        '<div class="stat"><h3>'+stats.total_anomalies+'</h3>Anomalies</div>'+
        '<div class="stat"><h3>'+(sev.critical||0)+'</h3>Critical</div>'+
        '<div class="stat"><h3>'+(sev.high||0)+'</h3>High</div>';
    const metrics=await(await fetch('/api/metrics')).json();
    document.getElementById('metrics').innerHTML=(metrics||[]).map(m=>
        '<div class="metric"><strong>'+m.name+'</strong> μ='+m.mean.toFixed(1)+' σ='+m.std_dev.toFixed(2)+
        '<div class="bar"><div class="bar-fill" style="width:'+(m.data_points&&m.data_points.length>0?(m.data_points[m.data_points.length-1].value/m.max*100):0)+'%%"></div></div></div>'
    ).join('');
    const anomalies=await(await fetch('/api/anomalies')).json();
    document.getElementById('anomalies').innerHTML=(anomalies||[]).slice(0,10).map(a=>
        '<div class="anomaly '+a.severity+'"><strong>'+a.metric_name+'</strong>: '+a.type+' ('+a.value.toFixed(2)+' vs '+a.expected.toFixed(2)+') <small>'+a.severity+'</small></div>'
    ).join('')||'<p>No anomalies detected</p>';
}
loadData();setInterval(loadData,2000);
</script>
</body>
</html>`)
}

func main() {
	detector := NewAnomalyDetector()
	server := NewServer(detector)

	addr := ":8080"
	fmt.Println("🔍 Go Anomaly Detector")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET/POST /api/metrics  - List/Create")
	fmt.Println("   POST /api/data         - Add data point")
	fmt.Println("   GET  /api/anomalies    - List anomalies")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
