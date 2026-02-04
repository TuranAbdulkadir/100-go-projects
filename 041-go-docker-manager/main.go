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

// ContainerState represents the state of a container
type ContainerState string

const (
	StateRunning  ContainerState = "running"
	StateStopped  ContainerState = "stopped"
	StatePaused   ContainerState = "paused"
	StateCreated  ContainerState = "created"
	StateExited   ContainerState = "exited"
)

// Container represents a Docker container
type Container struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Image       string            `json:"image"`
	State       ContainerState    `json:"state"`
	Ports       map[int]int       `json:"ports"` // container:host
	Env         map[string]string `json:"env"`
	Volumes     []string          `json:"volumes"`
	Network     string            `json:"network"`
	CPU         float64           `json:"cpu_percent"`
	Memory      int64             `json:"memory_mb"`
	CreatedAt   time.Time         `json:"created_at"`
	StartedAt   time.Time         `json:"started_at,omitempty"`
	Logs        []string          `json:"-"`
}

// Image represents a Docker image
type Image struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Tag       string    `json:"tag"`
	Size      int64     `json:"size_mb"`
	CreatedAt time.Time `json:"created_at"`
}

// Network represents a Docker network
type Network struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Driver    string    `json:"driver"`
	Subnet    string    `json:"subnet"`
	Gateway   string    `json:"gateway"`
	CreatedAt time.Time `json:"created_at"`
}

// Volume represents a Docker volume
type Volume struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Driver    string    `json:"driver"`
	MountPath string    `json:"mount_path"`
	CreatedAt time.Time `json:"created_at"`
}

// DockerManager manages containers, images, networks, and volumes
type DockerManager struct {
	containers map[string]*Container
	images     map[string]*Image
	networks   map[string]*Network
	volumes    map[string]*Volume
	mu         sync.RWMutex
	idCounter  int
}

// NewDockerManager creates a new docker manager
func NewDockerManager() *DockerManager {
	return &DockerManager{
		containers: make(map[string]*Container),
		images:     make(map[string]*Image),
		networks:   make(map[string]*Network),
		volumes:    make(map[string]*Volume),
	}
}

// generateID generates a unique ID
func (dm *DockerManager) generateID(prefix string) string {
	dm.idCounter++
	return fmt.Sprintf("%s%08x", prefix, dm.idCounter)
}

// CreateContainer creates a new container
func (dm *DockerManager) CreateContainer(name, image string, ports map[int]int, env map[string]string) *Container {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	container := &Container{
		ID:        dm.generateID("c"),
		Name:      name,
		Image:     image,
		State:     StateCreated,
		Ports:     ports,
		Env:       env,
		Volumes:   []string{},
		Network:   "bridge",
		CreatedAt: time.Now(),
		Logs:      []string{},
	}

	dm.containers[container.ID] = container
	container.Logs = append(container.Logs, fmt.Sprintf("[%s] Container created", time.Now().Format(time.RFC3339)))
	return container
}

// StartContainer starts a container
func (dm *DockerManager) StartContainer(id string) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	container, ok := dm.containers[id]
	if !ok {
		return fmt.Errorf("container not found: %s", id)
	}

	if container.State == StateRunning {
		return fmt.Errorf("container already running")
	}

	container.State = StateRunning
	container.StartedAt = time.Now()
	container.CPU = 0.5
	container.Memory = 128
	container.Logs = append(container.Logs, fmt.Sprintf("[%s] Container started", time.Now().Format(time.RFC3339)))
	return nil
}

// StopContainer stops a container
func (dm *DockerManager) StopContainer(id string) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	container, ok := dm.containers[id]
	if !ok {
		return fmt.Errorf("container not found: %s", id)
	}

	container.State = StateStopped
	container.CPU = 0
	container.Memory = 0
	container.Logs = append(container.Logs, fmt.Sprintf("[%s] Container stopped", time.Now().Format(time.RFC3339)))
	return nil
}

// RemoveContainer removes a container
func (dm *DockerManager) RemoveContainer(id string) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	container, ok := dm.containers[id]
	if !ok {
		return fmt.Errorf("container not found: %s", id)
	}

	if container.State == StateRunning {
		return fmt.Errorf("cannot remove running container")
	}

	delete(dm.containers, id)
	return nil
}

// GetLogs returns container logs
func (dm *DockerManager) GetLogs(id string) ([]string, error) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	container, ok := dm.containers[id]
	if !ok {
		return nil, fmt.Errorf("container not found: %s", id)
	}

	return container.Logs, nil
}

// PullImage pulls an image
func (dm *DockerManager) PullImage(name, tag string) *Image {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	image := &Image{
		ID:        dm.generateID("img"),
		Name:      name,
		Tag:       tag,
		Size:      100 + int64(dm.idCounter*10),
		CreatedAt: time.Now(),
	}

	dm.images[image.ID] = image
	return image
}

// CreateNetwork creates a network
func (dm *DockerManager) CreateNetwork(name, driver, subnet string) *Network {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	network := &Network{
		ID:        dm.generateID("net"),
		Name:      name,
		Driver:    driver,
		Subnet:    subnet,
		Gateway:   strings.TrimSuffix(subnet, "0/24") + "1",
		CreatedAt: time.Now(),
	}

	dm.networks[network.ID] = network
	return network
}

// CreateVolume creates a volume
func (dm *DockerManager) CreateVolume(name, driver string) *Volume {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	volume := &Volume{
		ID:        dm.generateID("vol"),
		Name:      name,
		Driver:    driver,
		MountPath: "/var/lib/docker/volumes/" + name,
		CreatedAt: time.Now(),
	}

	dm.volumes[volume.ID] = volume
	return volume
}

// GetContainers returns all containers
func (dm *DockerManager) GetContainers() []*Container {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	result := make([]*Container, 0, len(dm.containers))
	for _, c := range dm.containers {
		result = append(result, c)
	}
	return result
}

// GetImages returns all images
func (dm *DockerManager) GetImages() []*Image {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	result := make([]*Image, 0, len(dm.images))
	for _, i := range dm.images {
		result = append(result, i)
	}
	return result
}

// GetStats returns manager statistics
func (dm *DockerManager) GetStats() map[string]interface{} {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	running := 0
	stopped := 0
	for _, c := range dm.containers {
		if c.State == StateRunning {
			running++
		} else {
			stopped++
		}
	}

	return map[string]interface{}{
		"containers_total":   len(dm.containers),
		"containers_running": running,
		"containers_stopped": stopped,
		"images":             len(dm.images),
		"networks":           len(dm.networks),
		"volumes":            len(dm.volumes),
	}
}

// Server handles HTTP requests
type Server struct {
	docker *DockerManager
}

func NewServer(docker *DockerManager) *Server {
	return &Server{docker: docker}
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
	case path == "/api/containers" && r.Method == "GET":
		s.handleListContainers(w, r)
	case path == "/api/containers" && r.Method == "POST":
		s.handleCreateContainer(w, r)
	case strings.HasPrefix(path, "/api/containers/") && r.Method == "POST":
		s.handleContainerAction(w, r)
	case strings.HasPrefix(path, "/api/containers/") && r.Method == "DELETE":
		s.handleRemoveContainer(w, r)
	case path == "/api/images" && r.Method == "GET":
		s.handleListImages(w, r)
	case path == "/api/images" && r.Method == "POST":
		s.handlePullImage(w, r)
	case path == "/api/networks" && r.Method == "POST":
		s.handleCreateNetwork(w, r)
	case path == "/api/volumes" && r.Method == "POST":
		s.handleCreateVolume(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListContainers(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.docker.GetContainers())
}

func (s *Server) handleCreateContainer(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name  string            `json:"name"`
		Image string            `json:"image"`
		Ports map[int]int       `json:"ports"`
		Env   map[string]string `json:"env"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	container := s.docker.CreateContainer(input.Name, input.Image, input.Ports, input.Env)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(container)
}

func (s *Server) handleContainerAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id := parts[3]
	action := parts[4]

	var err error
	switch action {
	case "start":
		err = s.docker.StartContainer(id)
	case "stop":
		err = s.docker.StopContainer(id)
	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unknown action"})
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "OK"})
}

func (s *Server) handleRemoveContainer(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/containers/")
	if err := s.docker.RemoveContainer(id); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Removed"})
}

func (s *Server) handleListImages(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.docker.GetImages())
}

func (s *Server) handlePullImage(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
		Tag  string `json:"tag"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	if input.Tag == "" {
		input.Tag = "latest"
	}
	image := s.docker.PullImage(input.Name, input.Tag)
	json.NewEncoder(w).Encode(image)
}

func (s *Server) handleCreateNetwork(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name   string `json:"name"`
		Driver string `json:"driver"`
		Subnet string `json:"subnet"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	if input.Driver == "" {
		input.Driver = "bridge"
	}
	network := s.docker.CreateNetwork(input.Name, input.Driver, input.Subnet)
	json.NewEncoder(w).Encode(network)
}

func (s *Server) handleCreateVolume(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name   string `json:"name"`
		Driver string `json:"driver"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	if input.Driver == "" {
		input.Driver = "local"
	}
	volume := s.docker.CreateVolume(input.Name, input.Driver)
	json.NewEncoder(w).Encode(volume)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.docker.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Docker Manager</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#2196f3}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#2196f3;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.danger{background:#e74c3c}.success{background:#27ae60}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#2196f3}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460}
.running{color:#27ae60}.stopped{color:#e74c3c}
</style>
</head>
<body>
<h1>🐳 Go Docker Manager</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Create Container</h3>
<input id="name" placeholder="Container name" value="my-app">
<input id="image" placeholder="Image" value="nginx:latest">
<button onclick="createContainer()">Create</button>
</div>
<div class="card">
<h3>📦 Containers</h3>
<table id="containers"><tr><th>ID</th><th>Name</th><th>Image</th><th>State</th><th>Actions</th></tr></table>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.containers_total+'</h3>Containers</div>'+
        '<div class="stat"><h3>'+stats.containers_running+'</h3>Running</div>'+
        '<div class="stat"><h3>'+stats.images+'</h3>Images</div>'+
        '<div class="stat"><h3>'+stats.volumes+'</h3>Volumes</div>';
    const containers=await(await fetch('/api/containers')).json();
    document.getElementById('containers').innerHTML='<tr><th>ID</th><th>Name</th><th>Image</th><th>State</th><th>Actions</th></tr>'+
        (containers||[]).map(c=>'<tr><td>'+c.id.slice(0,8)+'</td><td>'+c.name+'</td><td>'+c.image+'</td><td class="'+c.state+'">'+c.state+'</td><td>'+
        (c.state==='running'?'<button class="danger" onclick="stopContainer(\''+c.id+'\')">Stop</button>':'<button class="success" onclick="startContainer(\''+c.id+'\')">Start</button>')+
        '<button class="danger" onclick="removeContainer(\''+c.id+'\')">Remove</button></td></tr>').join('');
}
async function createContainer(){
    await fetch('/api/containers',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('name').value,image:document.getElementById('image').value})});loadData();
}
async function startContainer(id){await fetch('/api/containers/'+id+'/start',{method:'POST'});loadData();}
async function stopContainer(id){await fetch('/api/containers/'+id+'/stop',{method:'POST'});loadData();}
async function removeContainer(id){await fetch('/api/containers/'+id,{method:'DELETE'});loadData();}
loadData();setInterval(loadData,3000);
</script>
</body>
</html>`)
}

func main() {
	docker := NewDockerManager()

	// Add demo images
	docker.PullImage("nginx", "latest")
	docker.PullImage("redis", "7-alpine")
	docker.PullImage("postgres", "15")

	// Add demo containers
	c1 := docker.CreateContainer("web-server", "nginx:latest", map[int]int{80: 8080}, nil)
	docker.StartContainer(c1.ID)
	docker.CreateContainer("cache", "redis:7-alpine", map[int]int{6379: 6379}, nil)
	docker.CreateContainer("database", "postgres:15", map[int]int{5432: 5432}, map[string]string{"POSTGRES_PASSWORD": "secret"})

	// Add demo network
	docker.CreateNetwork("app-network", "bridge", "172.18.0.0/24")

	// Add demo volume
	docker.CreateVolume("db-data", "local")

	server := NewServer(docker)

	addr := ":8080"
	fmt.Println("🐳 Go Docker Manager")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET    /api/containers      - List containers")
	fmt.Println("   POST   /api/containers      - Create")
	fmt.Println("   POST   /api/containers/:id/start - Start")
	fmt.Println("   POST   /api/containers/:id/stop  - Stop")
	fmt.Println("   DELETE /api/containers/:id  - Remove")
	fmt.Println("   POST   /api/images          - Pull image")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
