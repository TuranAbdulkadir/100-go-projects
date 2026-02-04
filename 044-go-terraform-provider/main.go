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

// ResourceType represents Terraform resource type
type ResourceType string

const (
	TypeInstance     ResourceType = "instance"
	TypeVPC          ResourceType = "vpc"
	TypeSubnet       ResourceType = "subnet"
	TypeSecurityGroup ResourceType = "security_group"
	TypeS3Bucket     ResourceType = "s3_bucket"
	TypeDatabase     ResourceType = "database"
	TypeLoadBalancer ResourceType = "load_balancer"
)

// ResourceState represents resource state
type ResourceState string

const (
	StatePlanned   ResourceState = "planned"
	StateCreating  ResourceState = "creating"
	StateCreated   ResourceState = "created"
	StateUpdating  ResourceState = "updating"
	StateDestroying ResourceState = "destroying"
	StateDestroyed ResourceState = "destroyed"
	StateFailed    ResourceState = "failed"
)

// Resource represents a managed resource
type Resource struct {
	ID         string                 `json:"id"`
	Type       ResourceType           `json:"type"`
	Name       string                 `json:"name"`
	Provider   string                 `json:"provider"`
	Attributes map[string]interface{} `json:"attributes"`
	State      ResourceState          `json:"state"`
	Dependencies []string             `json:"dependencies,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
}

// Plan represents an execution plan
type Plan struct {
	ID         string      `json:"id"`
	Resources  []*Resource `json:"resources"`
	ToCreate   int         `json:"to_create"`
	ToUpdate   int         `json:"to_update"`
	ToDestroy  int         `json:"to_destroy"`
	CreatedAt  time.Time   `json:"created_at"`
}

// State represents the current infrastructure state
type State struct {
	Version   int                  `json:"version"`
	Resources map[string]*Resource `json:"resources"`
	Outputs   map[string]interface{} `json:"outputs"`
	UpdatedAt time.Time            `json:"updated_at"`
}

// TerraformProvider manages infrastructure resources
type TerraformProvider struct {
	state        *State
	plans        map[string]*Plan
	mu           sync.RWMutex
	resourceID   int
	planID       int
	applyCount   int64
	destroyCount int64
}

// NewTerraformProvider creates a new terraform provider
func NewTerraformProvider() *TerraformProvider {
	return &TerraformProvider{
		state: &State{
			Version:   1,
			Resources: make(map[string]*Resource),
			Outputs:   make(map[string]interface{}),
			UpdatedAt: time.Now(),
		},
		plans: make(map[string]*Plan),
	}
}

// CreatePlan creates an execution plan
func (tp *TerraformProvider) CreatePlan(resources []*Resource) *Plan {
	tp.mu.Lock()
	defer tp.mu.Unlock()

	tp.planID++
	plan := &Plan{
		ID:        fmt.Sprintf("plan_%d", tp.planID),
		Resources: resources,
		CreatedAt: time.Now(),
	}

	// Calculate changes
	for _, res := range resources {
		key := fmt.Sprintf("%s.%s", res.Type, res.Name)
		if existing, ok := tp.state.Resources[key]; ok {
			if !equalAttributes(existing.Attributes, res.Attributes) {
				plan.ToUpdate++
			}
		} else {
			plan.ToCreate++
		}
		res.State = StatePlanned
	}

	tp.plans[plan.ID] = plan
	return plan
}

// equalAttributes compares two attribute maps
func equalAttributes(a, b map[string]interface{}) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// Apply applies a plan
func (tp *TerraformProvider) Apply(planID string) error {
	tp.mu.Lock()
	plan, ok := tp.plans[planID]
	if !ok {
		tp.mu.Unlock()
		return fmt.Errorf("plan not found: %s", planID)
	}
	tp.mu.Unlock()

	for _, res := range plan.Resources {
		// Simulate resource creation/update
		res.State = StateCreating
		time.Sleep(100 * time.Millisecond)

		tp.mu.Lock()
		tp.resourceID++
		res.ID = fmt.Sprintf("%s-%08x", res.Type, tp.resourceID)
		res.State = StateCreated
		res.CreatedAt = time.Now()
		res.UpdatedAt = time.Now()

		key := fmt.Sprintf("%s.%s", res.Type, res.Name)
		tp.state.Resources[key] = res
		tp.state.UpdatedAt = time.Now()
		tp.applyCount++
		tp.mu.Unlock()
	}

	return nil
}

// Destroy destroys a resource
func (tp *TerraformProvider) Destroy(resourceType, name string) error {
	tp.mu.Lock()
	defer tp.mu.Unlock()

	key := fmt.Sprintf("%s.%s", resourceType, name)
	res, ok := tp.state.Resources[key]
	if !ok {
		return fmt.Errorf("resource not found: %s", key)
	}

	res.State = StateDestroying
	// Simulate destruction
	time.Sleep(50 * time.Millisecond)

	delete(tp.state.Resources, key)
	tp.destroyCount++
	tp.state.UpdatedAt = time.Now()

	return nil
}

// GetState returns current state
func (tp *TerraformProvider) GetState() *State {
	tp.mu.RLock()
	defer tp.mu.RUnlock()
	return tp.state
}

// GetResource returns a specific resource
func (tp *TerraformProvider) GetResource(resourceType, name string) (*Resource, bool) {
	tp.mu.RLock()
	defer tp.mu.RUnlock()

	key := fmt.Sprintf("%s.%s", resourceType, name)
	res, ok := tp.state.Resources[key]
	return res, ok
}

// SetOutput sets an output value
func (tp *TerraformProvider) SetOutput(name string, value interface{}) {
	tp.mu.Lock()
	defer tp.mu.Unlock()
	tp.state.Outputs[name] = value
}

// GetStats returns provider statistics
func (tp *TerraformProvider) GetStats() map[string]interface{} {
	tp.mu.RLock()
	defer tp.mu.RUnlock()

	resourceByType := make(map[string]int)
	for _, res := range tp.state.Resources {
		resourceByType[string(res.Type)]++
	}

	return map[string]interface{}{
		"total_resources":  len(tp.state.Resources),
		"total_plans":      len(tp.plans),
		"apply_count":      tp.applyCount,
		"destroy_count":    tp.destroyCount,
		"state_version":    tp.state.Version,
		"resources_by_type": resourceByType,
	}
}

// Server handles HTTP requests
type Server struct {
	provider *TerraformProvider
}

func NewServer(provider *TerraformProvider) *Server {
	return &Server{provider: provider}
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
	case path == "/api/plan" && r.Method == "POST":
		s.handlePlan(w, r)
	case path == "/api/apply" && r.Method == "POST":
		s.handleApply(w, r)
	case path == "/api/state" && r.Method == "GET":
		s.handleGetState(w, r)
	case strings.HasPrefix(path, "/api/resources/") && r.Method == "DELETE":
		s.handleDestroy(w, r)
	case path == "/api/output" && r.Method == "POST":
		s.handleSetOutput(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handlePlan(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Resources []*Resource `json:"resources"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	plan := s.provider.CreatePlan(input.Resources)
	json.NewEncoder(w).Encode(plan)
}

func (s *Server) handleApply(w http.ResponseWriter, r *http.Request) {
	var input struct {
		PlanID string `json:"plan_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if err := s.provider.Apply(input.PlanID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Applied"})
}

func (s *Server) handleGetState(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.provider.GetState())
}

func (s *Server) handleDestroy(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/resources/"), "/")
	if len(parts) < 2 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := s.provider.Destroy(parts[0], parts[1]); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Destroyed"})
}

func (s *Server) handleSetOutput(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name  string      `json:"name"`
		Value interface{} `json:"value"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	s.provider.SetOutput(input.Name, input.Value)
	json.NewEncoder(w).Encode(map[string]string{"message": "Set"})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.provider.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Terraform Provider</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#7b42bc}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#7b42bc;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.danger{background:#e74c3c}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#7b42bc}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460}
.created{color:#27ae60}
</style>
</head>
<body>
<h1>🏗️ Go Terraform Provider</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Create Resource</h3>
<select id="type"><option value="instance">Instance</option><option value="vpc">VPC</option><option value="s3_bucket">S3 Bucket</option><option value="database">Database</option></select>
<input id="name" placeholder="Name" value="my-resource">
<input id="size" placeholder="Size/Type" value="t3.medium">
<button onclick="createResource()">Plan & Apply</button>
</div>
<div class="card">
<h3>📋 Resources</h3>
<table id="resources"><tr><th>Type</th><th>Name</th><th>ID</th><th>State</th><th>Actions</th></tr></table>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_resources+'</h3>Resources</div>'+
        '<div class="stat"><h3>'+stats.total_plans+'</h3>Plans</div>'+
        '<div class="stat"><h3>'+stats.apply_count+'</h3>Applied</div>'+
        '<div class="stat"><h3>'+stats.destroy_count+'</h3>Destroyed</div>';
    const state=await(await fetch('/api/state')).json();
    let html='<tr><th>Type</th><th>Name</th><th>ID</th><th>State</th><th>Actions</th></tr>';
    for(let key in state.resources||{}){const r=state.resources[key];
        html+='<tr><td>'+r.type+'</td><td>'+r.name+'</td><td>'+r.id+'</td><td class="created">'+r.state+'</td><td><button class="danger" onclick="destroyResource(\''+r.type+'\',\''+r.name+'\')">Destroy</button></td></tr>';}
    document.getElementById('resources').innerHTML=html;
}
async function createResource(){
    const plan=await(await fetch('/api/plan',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        resources:[{type:document.getElementById('type').value,name:document.getElementById('name').value,provider:'aws',
            attributes:{size:document.getElementById('size').value}}]})})).json();
    await fetch('/api/apply',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({plan_id:plan.id})});loadData();
}
async function destroyResource(type,name){await fetch('/api/resources/'+type+'/'+name,{method:'DELETE'});loadData();}
loadData();setInterval(loadData,3000);
</script>
</body>
</html>`)
}

func main() {
	provider := NewTerraformProvider()

	// Create demo resources
	plan := provider.CreatePlan([]*Resource{
		{Type: TypeVPC, Name: "main", Provider: "aws", Attributes: map[string]interface{}{"cidr": "10.0.0.0/16"}},
		{Type: TypeInstance, Name: "web-1", Provider: "aws", Attributes: map[string]interface{}{"type": "t3.medium", "ami": "ami-12345"}},
		{Type: TypeS3Bucket, Name: "data-bucket", Provider: "aws", Attributes: map[string]interface{}{"acl": "private"}},
	})
	provider.Apply(plan.ID)

	// Set outputs
	provider.SetOutput("vpc_id", "vpc-12345678")
	provider.SetOutput("instance_ip", "10.0.1.50")

	server := NewServer(provider)

	addr := ":8080"
	fmt.Println("🏗️ Go Terraform Provider")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/plan   - Create plan")
	fmt.Println("   POST /api/apply  - Apply plan")
	fmt.Println("   GET  /api/state  - Get state")
	fmt.Println("   DELETE /api/resources/:type/:name - Destroy")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
