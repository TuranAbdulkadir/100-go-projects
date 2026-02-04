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

// DeploymentStatus represents deployment status
type DeploymentStatus string

const (
	StatusPending    DeploymentStatus = "pending"
	StatusDeploying  DeploymentStatus = "deploying"
	StatusHealthy    DeploymentStatus = "healthy"
	StatusDegraded   DeploymentStatus = "degraded"
	StatusFailed     DeploymentStatus = "failed"
	StatusRollingBack DeploymentStatus = "rolling_back"
)

// Environment represents a deployment environment
type Environment struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"` // dev, staging, production
	Description string            `json:"description"`
	Variables   map[string]string `json:"variables"`
	CreatedAt   time.Time         `json:"created_at"`
}

// Release represents a deployable release
type Release struct {
	ID         string    `json:"id"`
	Version    string    `json:"version"`
	Image      string    `json:"image"`
	Changelog  string    `json:"changelog"`
	CreatedAt  time.Time `json:"created_at"`
	CreatedBy  string    `json:"created_by"`
}

// Deployment represents a deployment instance
type Deployment struct {
	ID           string           `json:"id"`
	Release      *Release         `json:"release"`
	Environment  *Environment     `json:"environment"`
	Status       DeploymentStatus `json:"status"`
	Replicas     int              `json:"replicas"`
	ReadyReplicas int             `json:"ready_replicas"`
	StartedAt    time.Time        `json:"started_at"`
	FinishedAt   time.Time        `json:"finished_at,omitempty"`
	Duration     time.Duration    `json:"duration,omitempty"`
	Rollback     bool             `json:"rollback"`
	Logs         []string         `json:"logs"`
}

// DeploymentManager manages deployments
type DeploymentManager struct {
	environments  map[string]*Environment
	releases      map[string]*Release
	deployments   map[string]*Deployment
	current       map[string]*Deployment // envID -> current deployment
	history       map[string][]*Deployment // envID -> deployment history
	mu            sync.RWMutex
	envID         int
	releaseID     int
	deploymentID  int
}

// NewDeploymentManager creates a new deployment manager
func NewDeploymentManager() *DeploymentManager {
	return &DeploymentManager{
		environments: make(map[string]*Environment),
		releases:     make(map[string]*Release),
		deployments:  make(map[string]*Deployment),
		current:      make(map[string]*Deployment),
		history:      make(map[string][]*Deployment),
	}
}

// CreateEnvironment creates a new environment
func (dm *DeploymentManager) CreateEnvironment(name, description string, variables map[string]string) *Environment {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	dm.envID++
	env := &Environment{
		ID:          fmt.Sprintf("env_%d", dm.envID),
		Name:        name,
		Description: description,
		Variables:   variables,
		CreatedAt:   time.Now(),
	}

	dm.environments[env.ID] = env
	dm.history[env.ID] = []*Deployment{}
	return env
}

// CreateRelease creates a new release
func (dm *DeploymentManager) CreateRelease(version, image, changelog, createdBy string) *Release {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	dm.releaseID++
	release := &Release{
		ID:        fmt.Sprintf("rel_%d", dm.releaseID),
		Version:   version,
		Image:     image,
		Changelog: changelog,
		CreatedAt: time.Now(),
		CreatedBy: createdBy,
	}

	dm.releases[release.ID] = release
	return release
}

// Deploy deploys a release to an environment
func (dm *DeploymentManager) Deploy(releaseID, envID string, replicas int) (*Deployment, error) {
	dm.mu.Lock()

	release, ok := dm.releases[releaseID]
	if !ok {
		dm.mu.Unlock()
		return nil, fmt.Errorf("release not found: %s", releaseID)
	}

	env, ok := dm.environments[envID]
	if !ok {
		dm.mu.Unlock()
		return nil, fmt.Errorf("environment not found: %s", envID)
	}

	dm.deploymentID++
	deployment := &Deployment{
		ID:          fmt.Sprintf("dep_%d", dm.deploymentID),
		Release:     release,
		Environment: env,
		Status:      StatusPending,
		Replicas:    replicas,
		StartedAt:   time.Now(),
		Logs:        []string{},
	}

	dm.deployments[deployment.ID] = deployment
	dm.mu.Unlock()

	// Start deployment process
	go dm.runDeployment(deployment)

	return deployment, nil
}

// runDeployment simulates the deployment process
func (dm *DeploymentManager) runDeployment(dep *Deployment) {
	dm.addLog(dep, "Starting deployment...")
	dm.updateStatus(dep, StatusDeploying)

	// Simulate deployment steps
	steps := []string{
		"Pulling image...",
		"Stopping old containers...",
		"Starting new containers...",
		"Running health checks...",
	}

	for i, step := range steps {
		dm.addLog(dep, step)
		dm.updateReadyReplicas(dep, i)
		time.Sleep(500 * time.Millisecond)
	}

	dm.mu.Lock()
	dep.ReadyReplicas = dep.Replicas
	dep.Status = StatusHealthy
	dep.FinishedAt = time.Now()
	dep.Duration = dep.FinishedAt.Sub(dep.StartedAt)
	dm.current[dep.Environment.ID] = dep
	dm.history[dep.Environment.ID] = append(dm.history[dep.Environment.ID], dep)
	dm.mu.Unlock()

	dm.addLog(dep, "Deployment completed successfully!")
}

// updateStatus updates deployment status
func (dm *DeploymentManager) updateStatus(dep *Deployment, status DeploymentStatus) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dep.Status = status
}

// updateReadyReplicas updates ready replicas count
func (dm *DeploymentManager) updateReadyReplicas(dep *Deployment, count int) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	if count < dep.Replicas {
		dep.ReadyReplicas = count
	}
}

// addLog adds a log entry
func (dm *DeploymentManager) addLog(dep *Deployment, message string) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dep.Logs = append(dep.Logs, fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), message))
}

// Rollback rolls back to previous deployment
func (dm *DeploymentManager) Rollback(envID string) (*Deployment, error) {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	history := dm.history[envID]
	if len(history) < 2 {
		return nil, fmt.Errorf("no previous deployment to rollback to")
	}

	// Get previous deployment
	previous := history[len(history)-2]

	dm.mu.Unlock()
	dep, err := dm.Deploy(previous.Release.ID, envID, previous.Replicas)
	if err != nil {
		return nil, err
	}

	dm.mu.Lock()
	dep.Rollback = true
	dm.mu.Unlock()

	return dep, nil
}

// GetDeployment returns a deployment
func (dm *DeploymentManager) GetDeployment(id string) *Deployment {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.deployments[id]
}

// GetCurrentDeployment returns current deployment for an environment
func (dm *DeploymentManager) GetCurrentDeployment(envID string) *Deployment {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.current[envID]
}

// GetStats returns manager statistics
func (dm *DeploymentManager) GetStats() map[string]interface{} {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	healthy := 0
	deploying := 0
	failed := 0

	for _, dep := range dm.current {
		switch dep.Status {
		case StatusHealthy:
			healthy++
		case StatusDeploying:
			deploying++
		case StatusFailed:
			failed++
		}
	}

	return map[string]interface{}{
		"total_environments": len(dm.environments),
		"total_releases":     len(dm.releases),
		"total_deployments":  len(dm.deployments),
		"healthy":            healthy,
		"deploying":          deploying,
		"failed":             failed,
	}
}

// GetAll returns all data for dashboard
func (dm *DeploymentManager) GetAll() map[string]interface{} {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	envs := make([]*Environment, 0)
	for _, e := range dm.environments {
		envs = append(envs, e)
	}

	rels := make([]*Release, 0)
	for _, r := range dm.releases {
		rels = append(rels, r)
	}

	deps := make([]*Deployment, 0)
	for _, d := range dm.deployments {
		deps = append(deps, d)
	}

	return map[string]interface{}{
		"environments": envs,
		"releases":     rels,
		"deployments":  deps,
	}
}

// Server handles HTTP requests
type Server struct {
	manager *DeploymentManager
}

func NewServer(manager *DeploymentManager) *Server {
	return &Server{manager: manager}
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
	case path == "/api/environments" && r.Method == "POST":
		s.handleCreateEnv(w, r)
	case path == "/api/releases" && r.Method == "POST":
		s.handleCreateRelease(w, r)
	case path == "/api/deploy" && r.Method == "POST":
		s.handleDeploy(w, r)
	case path == "/api/rollback" && r.Method == "POST":
		s.handleRollback(w, r)
	case strings.HasPrefix(path, "/api/deployments/") && r.Method == "GET":
		s.handleGetDeployment(w, r)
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

func (s *Server) handleCreateEnv(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name        string            `json:"name"`
		Description string            `json:"description"`
		Variables   map[string]string `json:"variables"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	env := s.manager.CreateEnvironment(input.Name, input.Description, input.Variables)
	json.NewEncoder(w).Encode(env)
}

func (s *Server) handleCreateRelease(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Version   string `json:"version"`
		Image     string `json:"image"`
		Changelog string `json:"changelog"`
		CreatedBy string `json:"created_by"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	release := s.manager.CreateRelease(input.Version, input.Image, input.Changelog, input.CreatedBy)
	json.NewEncoder(w).Encode(release)
}

func (s *Server) handleDeploy(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ReleaseID  string `json:"release_id"`
		EnvID      string `json:"env_id"`
		Replicas   int    `json:"replicas"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.Replicas == 0 {
		input.Replicas = 3
	}

	dep, err := s.manager.Deploy(input.ReleaseID, input.EnvID, input.Replicas)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(dep)
}

func (s *Server) handleRollback(w http.ResponseWriter, r *http.Request) {
	var input struct {
		EnvID string `json:"env_id"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	dep, err := s.manager.Rollback(input.EnvID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(dep)
}

func (s *Server) handleGetDeployment(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/deployments/")
	dep := s.manager.GetDeployment(id)
	if dep == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
		return
	}
	json.NewEncoder(w).Encode(dep)
}

func (s *Server) handleGetAll(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.manager.GetAll())
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.manager.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Deployment Manager</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#9c27b0}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#9c27b0;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#9c27b0}
.deployment{background:#0f3460;padding:15px;border-radius:8px;margin:10px 0}
.healthy{border-left:4px solid #27ae60}.deploying{border-left:4px solid #f39c12}.failed{border-left:4px solid #e74c3c}
</style>
</head>
<body>
<h1>🚀 Go Deployment Manager</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>📦 Deploy</h3>
<select id="release"></select>
<select id="env"></select>
<input id="replicas" type="number" value="3" placeholder="Replicas" style="width:80px">
<button onclick="deploy()">Deploy</button>
</div>
<div class="card">
<h3>📋 Deployments</h3>
<div id="deployments"></div>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_environments+'</h3>Environments</div>'+
        '<div class="stat"><h3>'+stats.total_releases+'</h3>Releases</div>'+
        '<div class="stat"><h3>'+stats.healthy+'</h3>Healthy</div>'+
        '<div class="stat"><h3>'+stats.deploying+'</h3>Deploying</div>';
    const all=await(await fetch('/api/all')).json();
    document.getElementById('release').innerHTML=(all.releases||[]).map(r=>'<option value="'+r.id+'">'+r.version+'</option>').join('');
    document.getElementById('env').innerHTML=(all.environments||[]).map(e=>'<option value="'+e.id+'">'+e.name+'</option>').join('');
    document.getElementById('deployments').innerHTML=(all.deployments||[]).slice(-10).reverse().map(d=>
        '<div class="deployment '+d.status+'"><strong>'+d.id+'</strong> - '+d.release.version+' → '+d.environment.name+' <span style="float:right">'+d.status+' ('+d.ready_replicas+'/'+d.replicas+')</span></div>'
    ).join('')||'<p>No deployments</p>';
}
async function deploy(){
    await fetch('/api/deploy',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        release_id:document.getElementById('release').value,
        env_id:document.getElementById('env').value,
        replicas:parseInt(document.getElementById('replicas').value)})});loadData();
}
loadData();setInterval(loadData,1000);
</script>
</body>
</html>`)
}

func main() {
	manager := NewDeploymentManager()

	// Create demo environments
	dev := manager.CreateEnvironment("development", "Development environment", map[string]string{"DEBUG": "true"})
	staging := manager.CreateEnvironment("staging", "Staging environment", map[string]string{"DEBUG": "false"})
	manager.CreateEnvironment("production", "Production environment", map[string]string{"DEBUG": "false"})

	// Create demo releases
	r1 := manager.CreateRelease("v1.0.0", "myapp:1.0.0", "Initial release", "dev@company.com")
	manager.CreateRelease("v1.1.0", "myapp:1.1.0", "Bug fixes", "dev@company.com")
	r3 := manager.CreateRelease("v1.2.0", "myapp:1.2.0", "New features", "dev@company.com")

	// Deploy to environments
	manager.Deploy(r1.ID, dev.ID, 2)
	manager.Deploy(r3.ID, staging.ID, 3)

	server := NewServer(manager)

	addr := ":8080"
	fmt.Println("🚀 Go Deployment Manager")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/environments - Create env")
	fmt.Println("   POST /api/releases     - Create release")
	fmt.Println("   POST /api/deploy       - Deploy")
	fmt.Println("   POST /api/rollback     - Rollback")
	fmt.Println("   GET  /api/all          - Get all data")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
