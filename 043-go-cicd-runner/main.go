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

// PipelineStatus represents pipeline status
type PipelineStatus string

const (
	StatusPending  PipelineStatus = "pending"
	StatusRunning  PipelineStatus = "running"
	StatusSuccess  PipelineStatus = "success"
	StatusFailed   PipelineStatus = "failed"
	StatusCanceled PipelineStatus = "canceled"
)

// Step represents a pipeline step
type Step struct {
	Name      string         `json:"name"`
	Image     string         `json:"image"`
	Commands  []string       `json:"commands"`
	Env       map[string]string `json:"env,omitempty"`
	Status    PipelineStatus `json:"status"`
	StartedAt time.Time      `json:"started_at,omitempty"`
	EndedAt   time.Time      `json:"ended_at,omitempty"`
	Duration  time.Duration  `json:"duration,omitempty"`
	Logs      []string       `json:"logs,omitempty"`
}

// Pipeline represents a CI/CD pipeline
type Pipeline struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Repo        string         `json:"repo"`
	Branch      string         `json:"branch"`
	Commit      string         `json:"commit"`
	Steps       []*Step        `json:"steps"`
	Status      PipelineStatus `json:"status"`
	Trigger     string         `json:"trigger"` // push, pull_request, manual
	CreatedAt   time.Time      `json:"created_at"`
	StartedAt   time.Time      `json:"started_at,omitempty"`
	EndedAt     time.Time      `json:"ended_at,omitempty"`
	Duration    time.Duration  `json:"duration,omitempty"`
}

// PipelineConfig represents pipeline configuration
type PipelineConfig struct {
	Name   string            `json:"name"`
	Repo   string            `json:"repo"`
	Steps  []Step            `json:"steps"`
	Env    map[string]string `json:"env,omitempty"`
}

// CICDRunner manages CI/CD pipelines
type CICDRunner struct {
	pipelines    map[string]*Pipeline
	configs      map[string]*PipelineConfig
	runQueue     chan *Pipeline
	mu           sync.RWMutex
	pipelineID   int
	totalRuns    int64
	successRuns  int64
	failedRuns   int64
}

// NewCICDRunner creates a new CI/CD runner
func NewCICDRunner() *CICDRunner {
	runner := &CICDRunner{
		pipelines: make(map[string]*Pipeline),
		configs:   make(map[string]*PipelineConfig),
		runQueue:  make(chan *Pipeline, 100),
	}

	// Start worker pool
	for i := 0; i < 3; i++ {
		go runner.worker()
	}

	return runner
}

// RegisterConfig registers a pipeline configuration
func (r *CICDRunner) RegisterConfig(config *PipelineConfig) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.configs[config.Name] = config
}

// TriggerPipeline triggers a new pipeline run
func (r *CICDRunner) TriggerPipeline(configName, branch, commit, trigger string) (*Pipeline, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	config, ok := r.configs[configName]
	if !ok {
		return nil, fmt.Errorf("config not found: %s", configName)
	}

	r.pipelineID++
	pipeline := &Pipeline{
		ID:        fmt.Sprintf("run_%d", r.pipelineID),
		Name:      config.Name,
		Repo:      config.Repo,
		Branch:    branch,
		Commit:    commit,
		Steps:     make([]*Step, len(config.Steps)),
		Status:    StatusPending,
		Trigger:   trigger,
		CreatedAt: time.Now(),
	}

	// Copy steps
	for i, step := range config.Steps {
		pipeline.Steps[i] = &Step{
			Name:     step.Name,
			Image:    step.Image,
			Commands: step.Commands,
			Env:      step.Env,
			Status:   StatusPending,
			Logs:     []string{},
		}
	}

	r.pipelines[pipeline.ID] = pipeline
	r.totalRuns++

	// Queue for execution
	go func() { r.runQueue <- pipeline }()

	return pipeline, nil
}

// worker processes pipelines from the queue
func (r *CICDRunner) worker() {
	for pipeline := range r.runQueue {
		r.executePipeline(pipeline)
	}
}

// executePipeline runs all steps in a pipeline
func (r *CICDRunner) executePipeline(pipeline *Pipeline) {
	pipeline.Status = StatusRunning
	pipeline.StartedAt = time.Now()

	allSuccess := true

	for _, step := range pipeline.Steps {
		step.Status = StatusRunning
		step.StartedAt = time.Now()
		step.Logs = append(step.Logs, fmt.Sprintf("=== Starting step: %s ===", step.Name))
		step.Logs = append(step.Logs, fmt.Sprintf("Image: %s", step.Image))

		// Simulate command execution
		success := r.executeStep(step)

		step.EndedAt = time.Now()
		step.Duration = step.EndedAt.Sub(step.StartedAt)

		if success {
			step.Status = StatusSuccess
			step.Logs = append(step.Logs, "=== Step completed successfully ===")
		} else {
			step.Status = StatusFailed
			step.Logs = append(step.Logs, "=== Step failed ===")
			allSuccess = false
			break // Stop on first failure
		}
	}

	pipeline.EndedAt = time.Now()
	pipeline.Duration = pipeline.EndedAt.Sub(pipeline.StartedAt)

	r.mu.Lock()
	if allSuccess {
		pipeline.Status = StatusSuccess
		r.successRuns++
	} else {
		pipeline.Status = StatusFailed
		r.failedRuns++
	}
	r.mu.Unlock()
}

// executeStep simulates step execution
func (r *CICDRunner) executeStep(step *Step) bool {
	for _, cmd := range step.Commands {
		step.Logs = append(step.Logs, fmt.Sprintf("$ %s", cmd))
		// Simulate command execution
		time.Sleep(100 * time.Millisecond)
		step.Logs = append(step.Logs, fmt.Sprintf("  [OK] Command completed"))
	}
	return true // Always success for simulation
}

// CancelPipeline cancels a running pipeline
func (r *CICDRunner) CancelPipeline(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	pipeline, ok := r.pipelines[id]
	if !ok {
		return fmt.Errorf("pipeline not found: %s", id)
	}

	if pipeline.Status == StatusRunning || pipeline.Status == StatusPending {
		pipeline.Status = StatusCanceled
		pipeline.EndedAt = time.Now()
	}

	return nil
}

// GetPipeline returns a pipeline by ID
func (r *CICDRunner) GetPipeline(id string) *Pipeline {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.pipelines[id]
}

// GetPipelines returns all pipelines
func (r *CICDRunner) GetPipelines() []*Pipeline {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*Pipeline, 0, len(r.pipelines))
	for _, p := range r.pipelines {
		result = append(result, p)
	}
	return result
}

// GetStats returns runner statistics
func (r *CICDRunner) GetStats() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	running := 0
	pending := 0
	for _, p := range r.pipelines {
		switch p.Status {
		case StatusRunning:
			running++
		case StatusPending:
			pending++
		}
	}

	successRate := float64(0)
	if r.totalRuns > 0 {
		successRate = float64(r.successRuns) / float64(r.totalRuns) * 100
	}

	return map[string]interface{}{
		"total_runs":    r.totalRuns,
		"success_runs":  r.successRuns,
		"failed_runs":   r.failedRuns,
		"running":       running,
		"pending":       pending,
		"configs":       len(r.configs),
		"success_rate":  fmt.Sprintf("%.1f%%", successRate),
	}
}

// Server handles HTTP requests
type Server struct {
	runner *CICDRunner
}

func NewServer(runner *CICDRunner) *Server {
	return &Server{runner: runner}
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
	case path == "/api/pipelines" && r.Method == "GET":
		s.handleList(w, r)
	case path == "/api/pipelines" && r.Method == "POST":
		s.handleTrigger(w, r)
	case strings.HasPrefix(path, "/api/pipelines/") && r.Method == "GET":
		s.handleGet(w, r)
	case strings.HasSuffix(path, "/cancel") && r.Method == "POST":
		s.handleCancel(w, r)
	case path == "/api/configs" && r.Method == "POST":
		s.handleRegisterConfig(w, r)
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
	json.NewEncoder(w).Encode(s.runner.GetPipelines())
}

func (s *Server) handleTrigger(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Config  string `json:"config"`
		Branch  string `json:"branch"`
		Commit  string `json:"commit"`
		Trigger string `json:"trigger"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if input.Branch == "" {
		input.Branch = "main"
	}
	if input.Trigger == "" {
		input.Trigger = "manual"
	}

	pipeline, err := s.runner.TriggerPipeline(input.Config, input.Branch, input.Commit, input.Trigger)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(pipeline)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/pipelines/")
	pipeline := s.runner.GetPipeline(id)
	if pipeline == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
		return
	}
	json.NewEncoder(w).Encode(pipeline)
}

func (s *Server) handleCancel(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id := parts[3]
	if err := s.runner.CancelPipeline(id); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Canceled"})
}

func (s *Server) handleRegisterConfig(w http.ResponseWriter, r *http.Request) {
	var config PipelineConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	s.runner.RegisterConfig(&config)
	json.NewEncoder(w).Encode(map[string]string{"message": "Registered"})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.runner.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go CI/CD Runner</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#fc6d26}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#fc6d26;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#fc6d26}
.pipeline{background:#0f3460;padding:15px;border-radius:8px;margin:10px 0}
.success{border-left:4px solid #27ae60}.failed{border-left:4px solid #e74c3c}.running{border-left:4px solid #f39c12}.pending{border-left:4px solid #7f8c8d}
.steps{margin-top:10px}.step{display:inline-block;padding:5px 10px;margin:3px;border-radius:5px;font-size:12px;background:#16213e}
</style>
</head>
<body>
<h1>🚀 Go CI/CD Runner</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>▶️ Trigger Pipeline</h3>
<select id="config"><option value="build-test">build-test</option><option value="deploy">deploy</option></select>
<input id="branch" placeholder="Branch" value="main">
<button onclick="triggerPipeline()">Trigger</button>
</div>
<div class="card">
<h3>📋 Pipelines</h3>
<div id="pipelines"></div>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_runs+'</h3>Total</div>'+
        '<div class="stat"><h3>'+stats.success_runs+'</h3>Success</div>'+
        '<div class="stat"><h3>'+stats.failed_runs+'</h3>Failed</div>'+
        '<div class="stat"><h3>'+stats.success_rate+'</h3>Rate</div>';
    const pipelines=await(await fetch('/api/pipelines')).json();
    document.getElementById('pipelines').innerHTML=(pipelines||[]).slice(-10).reverse().map(p=>
        '<div class="pipeline '+p.status+'"><strong>'+p.id+'</strong> - '+p.name+' ['+p.branch+'] <span style="float:right">'+p.status+'</span><div class="steps">'+
        p.steps.map(s=>'<span class="step" style="border-left:3px solid '+(s.status==='success'?'#27ae60':s.status==='failed'?'#e74c3c':s.status==='running'?'#f39c12':'#7f8c8d')+'">'+s.name+'</span>').join('')+'</div></div>'
    ).join('')||'<p>No pipelines</p>';
}
async function triggerPipeline(){
    await fetch('/api/pipelines',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        config:document.getElementById('config').value,branch:document.getElementById('branch').value})});loadData();
}
loadData();setInterval(loadData,1000);
</script>
</body>
</html>`)
}

func main() {
	runner := NewCICDRunner()

	// Register demo configs
	runner.RegisterConfig(&PipelineConfig{
		Name: "build-test",
		Repo: "github.com/example/app",
		Steps: []Step{
			{Name: "Checkout", Image: "alpine/git", Commands: []string{"git clone $REPO", "cd app"}},
			{Name: "Build", Image: "golang:1.21", Commands: []string{"go build -o app ./...", "go test ./..."}},
			{Name: "Lint", Image: "golangci/golangci-lint", Commands: []string{"golangci-lint run"}},
		},
	})

	runner.RegisterConfig(&PipelineConfig{
		Name: "deploy",
		Repo: "github.com/example/app",
		Steps: []Step{
			{Name: "Build Image", Image: "docker", Commands: []string{"docker build -t app:latest ."}},
			{Name: "Push", Image: "docker", Commands: []string{"docker push registry.io/app:latest"}},
			{Name: "Deploy", Image: "kubectl", Commands: []string{"kubectl apply -f k8s/", "kubectl rollout status deployment/app"}},
		},
	})

	server := NewServer(runner)

	addr := ":8080"
	fmt.Println("🚀 Go CI/CD Runner")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/pipelines     - List pipelines")
	fmt.Println("   POST /api/pipelines     - Trigger pipeline")
	fmt.Println("   GET  /api/pipelines/:id - Get pipeline")
	fmt.Println("   POST /api/pipelines/:id/cancel - Cancel")
	fmt.Println("   POST /api/configs       - Register config")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
