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

// ResourceKind represents a Kubernetes resource type
type ResourceKind string

const (
	KindDeployment ResourceKind = "Deployment"
	KindService    ResourceKind = "Service"
	KindConfigMap  ResourceKind = "ConfigMap"
	KindSecret     ResourceKind = "Secret"
	KindPod        ResourceKind = "Pod"
)

// Resource represents a Kubernetes resource
type Resource struct {
	APIVersion string                 `json:"apiVersion"`
	Kind       ResourceKind           `json:"kind"`
	Metadata   Metadata               `json:"metadata"`
	Spec       map[string]interface{} `json:"spec,omitempty"`
	Status     map[string]interface{} `json:"status,omitempty"`
	Data       map[string]string      `json:"data,omitempty"` // For ConfigMap/Secret
}

// Metadata holds resource metadata
type Metadata struct {
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	UID         string            `json:"uid"`
	CreatedAt   time.Time         `json:"creationTimestamp"`
}

// CustomResource represents a custom resource definition
type CustomResource struct {
	Group    string `json:"group"`
	Version  string `json:"version"`
	Kind     string `json:"kind"`
	Plural   string `json:"plural"`
	Scope    string `json:"scope"` // Namespaced or Cluster
}

// ReconcileResult represents the result of a reconciliation
type ReconcileResult struct {
	Requeue      bool          `json:"requeue"`
	RequeueAfter time.Duration `json:"requeue_after"`
}

// Operator manages custom resources
type Operator struct {
	resources       map[string]map[string]*Resource // kind -> name -> resource
	crds            map[string]*CustomResource
	reconcileQueue  chan *Resource
	mu              sync.RWMutex
	reconcileCount  int64
	errorCount      int64
}

// NewOperator creates a new operator
func NewOperator() *Operator {
	op := &Operator{
		resources:      make(map[string]map[string]*Resource),
		crds:           make(map[string]*CustomResource),
		reconcileQueue: make(chan *Resource, 100),
	}

	// Initialize resource maps for built-in kinds
	for _, kind := range []ResourceKind{KindDeployment, KindService, KindConfigMap, KindSecret, KindPod} {
		op.resources[string(kind)] = make(map[string]*Resource)
	}

	// Start reconcile loop
	go op.reconcileLoop()

	return op
}

// RegisterCRD registers a custom resource definition
func (op *Operator) RegisterCRD(crd *CustomResource) {
	op.mu.Lock()
	defer op.mu.Unlock()

	op.crds[crd.Kind] = crd
	op.resources[crd.Kind] = make(map[string]*Resource)
}

// CreateResource creates a new resource
func (op *Operator) CreateResource(res *Resource) error {
	op.mu.Lock()
	defer op.mu.Unlock()

	kind := string(res.Kind)
	if _, ok := op.resources[kind]; !ok {
		return fmt.Errorf("unknown resource kind: %s", kind)
	}

	if res.Metadata.Namespace == "" {
		res.Metadata.Namespace = "default"
	}
	res.Metadata.UID = fmt.Sprintf("uid-%d", time.Now().UnixNano())
	res.Metadata.CreatedAt = time.Now()

	// Initialize status
	res.Status = map[string]interface{}{
		"phase": "Pending",
	}

	key := res.Metadata.Namespace + "/" + res.Metadata.Name
	op.resources[kind][key] = res

	// Queue for reconciliation
	go func() { op.reconcileQueue <- res }()

	return nil
}

// GetResource gets a resource
func (op *Operator) GetResource(kind, namespace, name string) (*Resource, bool) {
	op.mu.RLock()
	defer op.mu.RUnlock()

	resources, ok := op.resources[kind]
	if !ok {
		return nil, false
	}

	key := namespace + "/" + name
	res, ok := resources[key]
	return res, ok
}

// ListResources lists resources of a kind
func (op *Operator) ListResources(kind, namespace string) []*Resource {
	op.mu.RLock()
	defer op.mu.RUnlock()

	resources, ok := op.resources[kind]
	if !ok {
		return nil
	}

	result := []*Resource{}
	for key, res := range resources {
		if namespace == "" || strings.HasPrefix(key, namespace+"/") {
			result = append(result, res)
		}
	}
	return result
}

// DeleteResource deletes a resource
func (op *Operator) DeleteResource(kind, namespace, name string) bool {
	op.mu.Lock()
	defer op.mu.Unlock()

	resources, ok := op.resources[kind]
	if !ok {
		return false
	}

	key := namespace + "/" + name
	if _, ok := resources[key]; ok {
		delete(resources, key)
		return true
	}
	return false
}

// UpdateStatus updates resource status
func (op *Operator) UpdateStatus(kind, namespace, name string, status map[string]interface{}) error {
	op.mu.Lock()
	defer op.mu.Unlock()

	resources, ok := op.resources[kind]
	if !ok {
		return fmt.Errorf("unknown kind: %s", kind)
	}

	key := namespace + "/" + name
	res, ok := resources[key]
	if !ok {
		return fmt.Errorf("resource not found: %s", key)
	}

	for k, v := range status {
		res.Status[k] = v
	}
	return nil
}

// reconcileLoop processes the reconcile queue
func (op *Operator) reconcileLoop() {
	for res := range op.reconcileQueue {
		result := op.reconcile(res)
		op.reconcileCount++

		if result.Requeue {
			time.AfterFunc(result.RequeueAfter, func() {
				op.reconcileQueue <- res
			})
		}
	}
}

// reconcile handles resource reconciliation
func (op *Operator) reconcile(res *Resource) ReconcileResult {
	// Simulate reconciliation logic
	time.Sleep(100 * time.Millisecond)

	switch res.Kind {
	case KindDeployment:
		return op.reconcileDeployment(res)
	case KindService:
		return op.reconcileService(res)
	default:
		// Custom resource reconciliation
		return op.reconcileCustom(res)
	}
}

func (op *Operator) reconcileDeployment(res *Resource) ReconcileResult {
	replicas := 1
	if spec := res.Spec; spec != nil {
		if r, ok := spec["replicas"].(float64); ok {
			replicas = int(r)
		}
	}

	op.UpdateStatus(string(res.Kind), res.Metadata.Namespace, res.Metadata.Name, map[string]interface{}{
		"phase":            "Running",
		"replicas":         replicas,
		"availableReplicas": replicas,
		"readyReplicas":    replicas,
	})

	return ReconcileResult{Requeue: false}
}

func (op *Operator) reconcileService(res *Resource) ReconcileResult {
	op.UpdateStatus(string(res.Kind), res.Metadata.Namespace, res.Metadata.Name, map[string]interface{}{
		"phase":     "Active",
		"clusterIP": "10.0.0.100",
	})

	return ReconcileResult{Requeue: false}
}

func (op *Operator) reconcileCustom(res *Resource) ReconcileResult {
	op.UpdateStatus(string(res.Kind), res.Metadata.Namespace, res.Metadata.Name, map[string]interface{}{
		"phase":       "Ready",
		"observedGen": 1,
	})

	return ReconcileResult{Requeue: false}
}

// GetStats returns operator statistics
func (op *Operator) GetStats() map[string]interface{} {
	op.mu.RLock()
	defer op.mu.RUnlock()

	resourceCounts := map[string]int{}
	total := 0
	for kind, resources := range op.resources {
		resourceCounts[kind] = len(resources)
		total += len(resources)
	}

	return map[string]interface{}{
		"total_resources":   total,
		"crds":              len(op.crds),
		"reconcile_count":   op.reconcileCount,
		"error_count":       op.errorCount,
		"queue_size":        len(op.reconcileQueue),
		"resource_counts":   resourceCounts,
	}
}

// Server handles HTTP requests
type Server struct {
	operator *Operator
}

func NewServer(operator *Operator) *Server {
	return &Server{operator: operator}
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
	case path == "/api/resources" && r.Method == "POST":
		s.handleCreate(w, r)
	case path == "/api/resources" && r.Method == "GET":
		s.handleList(w, r)
	case strings.HasPrefix(path, "/api/resources/") && r.Method == "GET":
		s.handleGet(w, r)
	case strings.HasPrefix(path, "/api/resources/") && r.Method == "DELETE":
		s.handleDelete(w, r)
	case path == "/api/crds" && r.Method == "POST":
		s.handleRegisterCRD(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var res Resource
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if err := s.operator.CreateResource(&res); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	namespace := r.URL.Query().Get("namespace")
	json.NewEncoder(w).Encode(s.operator.ListResources(kind, namespace))
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/resources/"), "/")
	if len(parts) < 3 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	res, ok := s.operator.GetResource(parts[0], parts[1], parts[2])
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
		return
	}
	json.NewEncoder(w).Encode(res)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/resources/"), "/")
	if len(parts) < 3 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if s.operator.DeleteResource(parts[0], parts[1], parts[2]) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleRegisterCRD(w http.ResponseWriter, r *http.Request) {
	var crd CustomResource
	if err := json.NewDecoder(r.Body).Decode(&crd); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	s.operator.RegisterCRD(&crd)
	json.NewEncoder(w).Encode(map[string]string{"message": "Registered"})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.operator.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go K8s Operator</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#326ce5}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select,textarea{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#326ce5;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#326ce5}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460}
</style>
</head>
<body>
<h1>☸️ Go K8s Operator</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Create Resource</h3>
<select id="kind"><option value="Deployment">Deployment</option><option value="Service">Service</option><option value="ConfigMap">ConfigMap</option></select>
<input id="name" placeholder="Name" value="my-app">
<input id="namespace" placeholder="Namespace" value="default">
<button onclick="createResource()">Create</button>
</div>
<div class="card">
<h3>📋 Resources</h3>
<table id="resources"><tr><th>Kind</th><th>Namespace</th><th>Name</th><th>Status</th></tr></table>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_resources+'</h3>Resources</div>'+
        '<div class="stat"><h3>'+stats.crds+'</h3>CRDs</div>'+
        '<div class="stat"><h3>'+stats.reconcile_count+'</h3>Reconciles</div>'+
        '<div class="stat"><h3>'+stats.queue_size+'</h3>Queue</div>';
    let html='<tr><th>Kind</th><th>Namespace</th><th>Name</th><th>Status</th></tr>';
    for(let kind of ['Deployment','Service','ConfigMap','Secret']){
        const res=await(await fetch('/api/resources?kind='+kind)).json();
        (res||[]).forEach(r=>{html+='<tr><td>'+r.kind+'</td><td>'+r.metadata.namespace+'</td><td>'+r.metadata.name+'</td><td>'+(r.status?.phase||'Unknown')+'</td></tr>';});
    }
    document.getElementById('resources').innerHTML=html;
}
async function createResource(){
    await fetch('/api/resources',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        apiVersion:'apps/v1',kind:document.getElementById('kind').value,
        metadata:{name:document.getElementById('name').value,namespace:document.getElementById('namespace').value},
        spec:{replicas:1}})});loadData();
}
loadData();setInterval(loadData,3000);
</script>
</body>
</html>`)
}

func main() {
	operator := NewOperator()

	// Register custom CRD
	operator.RegisterCRD(&CustomResource{
		Group:   "example.com",
		Version: "v1",
		Kind:    "MyApp",
		Plural:  "myapps",
		Scope:   "Namespaced",
	})

	// Create demo resources
	operator.CreateResource(&Resource{
		APIVersion: "apps/v1",
		Kind:       KindDeployment,
		Metadata:   Metadata{Name: "web-app", Namespace: "default", Labels: map[string]string{"app": "web"}},
		Spec:       map[string]interface{}{"replicas": float64(3)},
	})

	operator.CreateResource(&Resource{
		APIVersion: "v1",
		Kind:       KindService,
		Metadata:   Metadata{Name: "web-svc", Namespace: "default"},
		Spec:       map[string]interface{}{"type": "ClusterIP", "port": float64(80)},
	})

	server := NewServer(operator)

	addr := ":8080"
	fmt.Println("☸️ Go K8s Operator")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/resources - Create resource")
	fmt.Println("   GET  /api/resources - List resources")
	fmt.Println("   GET  /api/resources/:kind/:ns/:name - Get")
	fmt.Println("   DELETE /api/resources/:kind/:ns/:name - Delete")
	fmt.Println("   POST /api/crds - Register CRD")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
