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

// StageType represents ETL stage types
type StageType string

const (
	StageExtract   StageType = "extract"
	StageTransform StageType = "transform"
	StageLoad      StageType = "load"
)

// DataSource represents a data source
type DataSource struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	Type     string                 `json:"type"` // csv, json, database, api
	Config   map[string]interface{} `json:"config"`
	Schema   []string               `json:"schema"`
	RowCount int                    `json:"row_count"`
}

// DataDestination represents a data destination
type DataDestination struct {
	ID      string                 `json:"id"`
	Name    string                 `json:"name"`
	Type    string                 `json:"type"` // database, file, warehouse
	Config  map[string]interface{} `json:"config"`
	Loaded  int                    `json:"loaded"`
}

// ETLJob represents an ETL job
type ETLJob struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	SourceID      string    `json:"source_id"`
	DestinationID string    `json:"destination_id"`
	Transforms    []string  `json:"transforms"` // transform operations
	Status        string    `json:"status"`     // pending, running, completed, failed
	Progress      int       `json:"progress"`   // 0-100
	RowsExtracted int       `json:"rows_extracted"`
	RowsTransformed int     `json:"rows_transformed"`
	RowsLoaded    int       `json:"rows_loaded"`
	StartedAt     time.Time `json:"started_at,omitempty"`
	CompletedAt   time.Time `json:"completed_at,omitempty"`
	Errors        []string  `json:"errors,omitempty"`
	Schedule      string    `json:"schedule,omitempty"` // cron expression
}

// DataRow represents a row of data
type DataRow map[string]interface{}

// ETLEngine manages ETL jobs
type ETLEngine struct {
	sources      map[string]*DataSource
	destinations map[string]*DataDestination
	jobs         map[string]*ETLJob
	data         map[string][]DataRow // sourceID -> rows
	mu           sync.RWMutex
	sourceID     int
	destID       int
	jobID        int
}

// NewETLEngine creates a new ETL engine
func NewETLEngine() *ETLEngine {
	return &ETLEngine{
		sources:      make(map[string]*DataSource),
		destinations: make(map[string]*DataDestination),
		jobs:         make(map[string]*ETLJob),
		data:         make(map[string][]DataRow),
	}
}

// CreateSource creates a data source
func (e *ETLEngine) CreateSource(name, sourceType string, config map[string]interface{}) *DataSource {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.sourceID++

	source := &DataSource{
		ID:     fmt.Sprintf("src_%d", e.sourceID),
		Name:   name,
		Type:   sourceType,
		Config: config,
		Schema: []string{},
	}

	e.sources[source.ID] = source
	e.data[source.ID] = []DataRow{}

	return source
}

// IngestData ingests data into a source
func (e *ETLEngine) IngestData(sourceID string, rows []DataRow) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	source, ok := e.sources[sourceID]
	if !ok {
		return fmt.Errorf("source not found")
	}

	e.data[sourceID] = append(e.data[sourceID], rows...)
	source.RowCount = len(e.data[sourceID])

	// Infer schema from first row
	if len(rows) > 0 && len(source.Schema) == 0 {
		for key := range rows[0] {
			source.Schema = append(source.Schema, key)
		}
	}

	return nil
}

// CreateDestination creates a data destination
func (e *ETLEngine) CreateDestination(name, destType string, config map[string]interface{}) *DataDestination {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.destID++

	dest := &DataDestination{
		ID:     fmt.Sprintf("dest_%d", e.destID),
		Name:   name,
		Type:   destType,
		Config: config,
	}

	e.destinations[dest.ID] = dest
	return dest
}

// CreateJob creates an ETL job
func (e *ETLEngine) CreateJob(name, sourceID, destID string, transforms []string) *ETLJob {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.jobID++

	job := &ETLJob{
		ID:            fmt.Sprintf("job_%d", e.jobID),
		Name:          name,
		SourceID:      sourceID,
		DestinationID: destID,
		Transforms:    transforms,
		Status:        "pending",
		Progress:      0,
	}

	e.jobs[job.ID] = job
	return job
}

// RunJob executes an ETL job
func (e *ETLEngine) RunJob(jobID string) error {
	e.mu.Lock()
	job, ok := e.jobs[jobID]
	if !ok {
		e.mu.Unlock()
		return fmt.Errorf("job not found")
	}

	source, ok := e.sources[job.SourceID]
	if !ok {
		e.mu.Unlock()
		return fmt.Errorf("source not found")
	}

	dest, ok := e.destinations[job.DestinationID]
	if !ok {
		e.mu.Unlock()
		return fmt.Errorf("destination not found")
	}

	data := e.data[job.SourceID]

	job.Status = "running"
	job.StartedAt = time.Now()
	job.Progress = 0
	e.mu.Unlock()

	go e.executeJob(job, source, dest, data)
	return nil
}

// executeJob runs the ETL pipeline
func (e *ETLEngine) executeJob(job *ETLJob, source *DataSource, dest *DataDestination, data []DataRow) {
	totalRows := len(data)

	// EXTRACT
	e.mu.Lock()
	job.Progress = 10
	job.RowsExtracted = totalRows
	e.mu.Unlock()
	time.Sleep(500 * time.Millisecond)

	// TRANSFORM
	transformedData := make([]DataRow, 0, len(data))
	for i, row := range data {
		transformed := make(DataRow)
		for k, v := range row {
			transformed[k] = v
		}

		// Apply transforms
		for _, transform := range job.Transforms {
			transformed = e.applyTransform(transformed, transform)
		}

		transformedData = append(transformedData, transformed)

		if i%100 == 0 {
			e.mu.Lock()
			job.Progress = 10 + (i*50)/totalRows
			job.RowsTransformed = i + 1
			e.mu.Unlock()
		}
	}

	e.mu.Lock()
	job.Progress = 60
	job.RowsTransformed = len(transformedData)
	e.mu.Unlock()
	time.Sleep(300 * time.Millisecond)

	// LOAD
	for i := range transformedData {
		if i%100 == 0 {
			e.mu.Lock()
			job.Progress = 60 + (i*40)/len(transformedData)
			job.RowsLoaded = i + 1
			e.mu.Unlock()
			time.Sleep(10 * time.Millisecond)
		}
	}

	e.mu.Lock()
	job.Progress = 100
	job.RowsLoaded = len(transformedData)
	job.Status = "completed"
	job.CompletedAt = time.Now()
	dest.Loaded += len(transformedData)
	e.mu.Unlock()
}

// applyTransform applies a single transform
func (e *ETLEngine) applyTransform(row DataRow, transform string) DataRow {
	parts := strings.Split(transform, ":")
	if len(parts) < 2 {
		return row
	}

	op := parts[0]
	field := parts[1]

	switch op {
	case "uppercase":
		if val, ok := row[field].(string); ok {
			row[field] = strings.ToUpper(val)
		}
	case "lowercase":
		if val, ok := row[field].(string); ok {
			row[field] = strings.ToLower(val)
		}
	case "trim":
		if val, ok := row[field].(string); ok {
			row[field] = strings.TrimSpace(val)
		}
	case "multiply":
		if len(parts) >= 3 {
			if val, ok := row[field].(float64); ok {
				var factor float64
				fmt.Sscanf(parts[2], "%f", &factor)
				row[field] = val * factor
			}
		}
	case "rename":
		if len(parts) >= 3 {
			row[parts[2]] = row[field]
			delete(row, field)
		}
	}

	return row
}

// GetStats returns ETL statistics
func (e *ETLEngine) GetStats() map[string]interface{} {
	e.mu.RLock()
	defer e.mu.RUnlock()

	running := 0
	completed := 0
	totalRows := 0

	for _, j := range e.jobs {
		if j.Status == "running" {
			running++
		} else if j.Status == "completed" {
			completed++
		}
		totalRows += j.RowsLoaded
	}

	return map[string]interface{}{
		"sources":      len(e.sources),
		"destinations": len(e.destinations),
		"jobs":         len(e.jobs),
		"running":      running,
		"completed":    completed,
		"total_rows":   totalRows,
	}
}

// GetAll returns all data
func (e *ETLEngine) GetAll() map[string]interface{} {
	e.mu.RLock()
	defer e.mu.RUnlock()

	sources := make([]*DataSource, 0)
	for _, s := range e.sources {
		sources = append(sources, s)
	}

	destinations := make([]*DataDestination, 0)
	for _, d := range e.destinations {
		destinations = append(destinations, d)
	}

	jobs := make([]*ETLJob, 0)
	for _, j := range e.jobs {
		jobs = append(jobs, j)
	}

	return map[string]interface{}{
		"sources":      sources,
		"destinations": destinations,
		"jobs":         jobs,
	}
}

// Server handles HTTP requests
type Server struct {
	engine *ETLEngine
}

func NewServer(engine *ETLEngine) *Server {
	return &Server{engine: engine}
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
	case path == "/api/sources" && r.Method == "POST":
		s.handleCreateSource(w, r)
	case path == "/api/sources/ingest" && r.Method == "POST":
		s.handleIngest(w, r)
	case path == "/api/destinations" && r.Method == "POST":
		s.handleCreateDestination(w, r)
	case path == "/api/jobs" && r.Method == "POST":
		s.handleCreateJob(w, r)
	case path == "/api/jobs/run" && r.Method == "POST":
		s.handleRunJob(w, r)
	case path == "/api/all" && r.Method == "GET":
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

func (s *Server) handleCreateSource(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name   string                 `json:"name"`
		Type   string                 `json:"type"`
		Config map[string]interface{} `json:"config"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.engine.CreateSource(input.Name, input.Type, input.Config))
}

func (s *Server) handleIngest(w http.ResponseWriter, r *http.Request) {
	var input struct {
		SourceID string    `json:"source_id"`
		Rows     []DataRow `json:"rows"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if err := s.engine.IngestData(input.SourceID, input.Rows); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Data ingested"})
}

func (s *Server) handleCreateDestination(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name   string                 `json:"name"`
		Type   string                 `json:"type"`
		Config map[string]interface{} `json:"config"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.engine.CreateDestination(input.Name, input.Type, input.Config))
}

func (s *Server) handleCreateJob(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name          string   `json:"name"`
		SourceID      string   `json:"source_id"`
		DestinationID string   `json:"destination_id"`
		Transforms    []string `json:"transforms"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.engine.CreateJob(input.Name, input.SourceID, input.DestinationID, input.Transforms))
}

func (s *Server) handleRunJob(w http.ResponseWriter, r *http.Request) {
	var input struct {
		JobID string `json:"job_id"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if err := s.engine.RunJob(input.JobID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Job started"})
}

func (s *Server) handleGetAll(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.engine.GetAll())
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.engine.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go ETL Engine</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#9c27b0}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#9c27b0;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#9c27b0}
.job{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0}
.progress{height:10px;background:#16213e;border-radius:5px;margin-top:5px}
.progress-bar{height:100%%;background:#9c27b0;border-radius:5px;transition:width 0.3s}
</style>
</head>
<body>
<h1>🔄 Go ETL Engine</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>📦 Demo Pipeline</h3>
<button onclick="runDemo()">Run Demo ETL</button>
</div>
<div class="card">
<h3>📋 Jobs</h3>
<div id="jobs"></div>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.sources+'</h3>Sources</div>'+
        '<div class="stat"><h3>'+stats.destinations+'</h3>Destinations</div>'+
        '<div class="stat"><h3>'+stats.running+'</h3>Running</div>'+
        '<div class="stat"><h3>'+stats.total_rows+'</h3>Rows</div>';
    const all=await(await fetch('/api/all')).json();
    document.getElementById('jobs').innerHTML=(all.jobs||[]).map(j=>
        '<div class="job"><strong>'+j.name+'</strong> - '+j.status+' ('+j.rows_loaded+' rows)<div class="progress"><div class="progress-bar" style="width:'+j.progress+'%%"></div></div></div>'
    ).join('')||'<p>No jobs</p>';
}
async function runDemo(){
    const src=await(await fetch('/api/sources',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:'Sales Data',type:'csv'})})).json();
    const rows=[{product:'Widget',price:29.99,qty:100},{product:'Gadget',price:49.99,qty:50},{product:'Gizmo',price:19.99,qty:200}];
    await fetch('/api/sources/ingest',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({source_id:src.id,rows})});
    const dest=await(await fetch('/api/destinations',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:'Warehouse',type:'database'})})).json();
    const job=await(await fetch('/api/jobs',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:'Sales ETL',source_id:src.id,destination_id:dest.id,transforms:['uppercase:product','multiply:price:1.1']})})).json();
    await fetch('/api/jobs/run',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({job_id:job.id})});
    loadData();
}
loadData();setInterval(loadData,1000);
</script>
</body>
</html>`)
}

func main() {
	engine := NewETLEngine()
	server := NewServer(engine)

	addr := ":8080"
	fmt.Println("🔄 Go ETL Engine")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/sources        - Create source")
	fmt.Println("   POST /api/sources/ingest - Ingest data")
	fmt.Println("   POST /api/destinations   - Create destination")
	fmt.Println("   POST /api/jobs           - Create job")
	fmt.Println("   POST /api/jobs/run       - Run job")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
