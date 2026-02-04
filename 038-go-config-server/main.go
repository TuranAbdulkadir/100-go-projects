package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ConfigFormat represents config file format
type ConfigFormat string

const (
	FormatJSON ConfigFormat = "json"
	FormatYAML ConfigFormat = "yaml"
)

// ConfigValue represents a configuration value
type ConfigValue struct {
	Key        string      `json:"key"`
	Value      interface{} `json:"value"`
	Version    int         `json:"version"`
	UpdatedAt  time.Time   `json:"updated_at"`
	CreatedAt  time.Time   `json:"created_at"`
	Labels     map[string]string `json:"labels,omitempty"`
}

// Application represents an application's configuration
type Application struct {
	Name        string                   `json:"name"`
	Environment string                   `json:"environment"`
	Configs     map[string]*ConfigValue  `json:"configs"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

// ConfigServer manages centralized configuration
type ConfigServer struct {
	apps        map[string]*Application // key: "app:env"
	watchers    map[string][]chan *ConfigValue
	storagePath string
	mu          sync.RWMutex
}

// NewConfigServer creates a new config server
func NewConfigServer(storagePath string) *ConfigServer {
	cs := &ConfigServer{
		apps:        make(map[string]*Application),
		watchers:    make(map[string][]chan *ConfigValue),
		storagePath: storagePath,
	}

	// Load existing configurations
	cs.loadFromDisk()

	return cs
}

// getAppKey generates a unique key for app + environment
func getAppKey(appName, env string) string {
	return fmt.Sprintf("%s:%s", appName, env)
}

// CreateApplication creates a new application
func (cs *ConfigServer) CreateApplication(name, env string) *Application {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	key := getAppKey(name, env)
	if app, ok := cs.apps[key]; ok {
		return app
	}

	app := &Application{
		Name:        name,
		Environment: env,
		Configs:     make(map[string]*ConfigValue),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	cs.apps[key] = app
	cs.saveToDisk()
	return app
}

// SetConfig sets a configuration value
func (cs *ConfigServer) SetConfig(appName, env, key string, value interface{}, labels map[string]string) *ConfigValue {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	appKey := getAppKey(appName, env)
	app, ok := cs.apps[appKey]
	if !ok {
		app = &Application{
			Name:        appName,
			Environment: env,
			Configs:     make(map[string]*ConfigValue),
			CreatedAt:   time.Now(),
		}
		cs.apps[appKey] = app
	}

	config := app.Configs[key]
	if config == nil {
		config = &ConfigValue{
			Key:       key,
			Version:   0,
			CreatedAt: time.Now(),
		}
	}

	config.Value = value
	config.Version++
	config.UpdatedAt = time.Now()
	config.Labels = labels

	app.Configs[key] = config
	app.UpdatedAt = time.Now()

	// Notify watchers
	go cs.notifyWatchers(appKey, config)

	cs.saveToDisk()
	return config
}

// GetConfig gets a configuration value
func (cs *ConfigServer) GetConfig(appName, env, key string) *ConfigValue {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	app := cs.apps[getAppKey(appName, env)]
	if app == nil {
		return nil
	}

	return app.Configs[key]
}

// GetAllConfigs gets all configs for an application
func (cs *ConfigServer) GetAllConfigs(appName, env string) map[string]*ConfigValue {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	app := cs.apps[getAppKey(appName, env)]
	if app == nil {
		return nil
	}

	return app.Configs
}

// DeleteConfig deletes a configuration
func (cs *ConfigServer) DeleteConfig(appName, env, key string) bool {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	app := cs.apps[getAppKey(appName, env)]
	if app == nil {
		return false
	}

	if _, ok := app.Configs[key]; !ok {
		return false
	}

	delete(app.Configs, key)
	app.UpdatedAt = time.Now()
	cs.saveToDisk()
	return true
}

// Watch watches for configuration changes
func (cs *ConfigServer) Watch(appName, env string, ch chan *ConfigValue) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	key := getAppKey(appName, env)
	cs.watchers[key] = append(cs.watchers[key], ch)
}

func (cs *ConfigServer) notifyWatchers(appKey string, config *ConfigValue) {
	cs.mu.RLock()
	watchers := cs.watchers[appKey]
	cs.mu.RUnlock()

	for _, ch := range watchers {
		select {
		case ch <- config:
		default:
		}
	}
}

// GetApplications returns all applications
func (cs *ConfigServer) GetApplications() []*Application {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	result := make([]*Application, 0, len(cs.apps))
	for _, app := range cs.apps {
		result = append(result, app)
	}
	return result
}

// saveToDisk persists configuration to disk
func (cs *ConfigServer) saveToDisk() {
	if cs.storagePath == "" {
		return
	}

	data, _ := json.MarshalIndent(cs.apps, "", "  ")
	os.MkdirAll(filepath.Dir(cs.storagePath), 0755)
	os.WriteFile(cs.storagePath, data, 0644)
}

// loadFromDisk loads configuration from disk
func (cs *ConfigServer) loadFromDisk() {
	if cs.storagePath == "" {
		return
	}

	data, err := os.ReadFile(cs.storagePath)
	if err != nil {
		return
	}

	json.Unmarshal(data, &cs.apps)
}

// GetStats returns server statistics
func (cs *ConfigServer) GetStats() map[string]interface{} {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	totalConfigs := 0
	for _, app := range cs.apps {
		totalConfigs += len(app.Configs)
	}

	return map[string]interface{}{
		"total_applications": len(cs.apps),
		"total_configs":      totalConfigs,
		"total_watchers":     len(cs.watchers),
	}
}

// Server handles HTTP requests
type Server struct {
	configServer *ConfigServer
}

func NewServer(cs *ConfigServer) *Server {
	return &Server{configServer: cs}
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
	case path == "/api/apps" && r.Method == "GET":
		s.handleListApps(w, r)
	case path == "/api/apps" && r.Method == "POST":
		s.handleCreateApp(w, r)
	case path == "/api/config" && r.Method == "PUT":
		s.handleSetConfig(w, r)
	case path == "/api/config" && r.Method == "GET":
		s.handleGetConfig(w, r)
	case path == "/api/config" && r.Method == "DELETE":
		s.handleDeleteConfig(w, r)
	case path == "/api/configs" && r.Method == "GET":
		s.handleGetAllConfigs(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListApps(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.configServer.GetApplications())
}

func (s *Server) handleCreateApp(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name        string `json:"name"`
		Environment string `json:"environment"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	app := s.configServer.CreateApplication(input.Name, input.Environment)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(app)
}

func (s *Server) handleSetConfig(w http.ResponseWriter, r *http.Request) {
	var input struct {
		App    string                 `json:"app"`
		Env    string                 `json:"env"`
		Key    string                 `json:"key"`
		Value  interface{}            `json:"value"`
		Labels map[string]string      `json:"labels"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	config := s.configServer.SetConfig(input.App, input.Env, input.Key, input.Value, input.Labels)
	json.NewEncoder(w).Encode(config)
}

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	app := r.URL.Query().Get("app")
	env := r.URL.Query().Get("env")
	key := r.URL.Query().Get("key")

	config := s.configServer.GetConfig(app, env, key)
	if config == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
		return
	}

	json.NewEncoder(w).Encode(config)
}

func (s *Server) handleGetAllConfigs(w http.ResponseWriter, r *http.Request) {
	app := r.URL.Query().Get("app")
	env := r.URL.Query().Get("env")

	configs := s.configServer.GetAllConfigs(app, env)
	json.NewEncoder(w).Encode(configs)
}

func (s *Server) handleDeleteConfig(w http.ResponseWriter, r *http.Request) {
	app := r.URL.Query().Get("app")
	env := r.URL.Query().Get("env")
	key := r.URL.Query().Get("key")

	if s.configServer.DeleteConfig(app, env, key) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.configServer.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Config Server</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#e67e22}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#e67e22;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(3,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#e67e22}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460}
.app{background:#0f3460;padding:15px;border-radius:8px;margin:10px 0}
</style>
</head>
<body>
<h1>⚙️ Go Config Server</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Set Configuration</h3>
<input id="app" placeholder="App name" value="my-service">
<select id="env"><option value="dev">dev</option><option value="staging">staging</option><option value="prod">prod</option></select>
<input id="key" placeholder="Key" value="database.host">
<input id="value" placeholder="Value" value="localhost:5432">
<button onclick="setConfig()">Set</button>
</div>
<div class="card">
<h3>📋 Applications</h3>
<div id="apps"></div>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_applications+'</h3>Apps</div>'+
        '<div class="stat"><h3>'+stats.total_configs+'</h3>Configs</div>'+
        '<div class="stat"><h3>'+stats.total_watchers+'</h3>Watchers</div>';
    const apps=await(await fetch('/api/apps')).json();
    let html='';
    (apps||[]).forEach(a=>{
        html+='<div class="app"><strong>'+a.name+'</strong> ('+a.environment+')<br>';
        for(let k in a.configs||{}){html+='<span style="background:#16213e;padding:3px 8px;margin:3px;border-radius:4px;display:inline-block">'+k+': '+JSON.stringify(a.configs[k].value)+'</span>';}
        html+='</div>';
    });
    document.getElementById('apps').innerHTML=html||'<p>No applications</p>';
}
async function setConfig(){
    let val=document.getElementById('value').value;try{val=JSON.parse(val)}catch{}
    await fetch('/api/config',{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        app:document.getElementById('app').value,
        env:document.getElementById('env').value,
        key:document.getElementById('key').value,
        value:val
    })});loadData();
}
loadData();setInterval(loadData,3000);
</script>
</body>
</html>`)
}

func main() {
	configServer := NewConfigServer("./config_storage.json")

	// Add demo configurations
	configServer.SetConfig("user-service", "dev", "database.host", "localhost:5432", nil)
	configServer.SetConfig("user-service", "dev", "database.pool_size", 10, nil)
	configServer.SetConfig("user-service", "prod", "database.host", "db.prod.example.com:5432", nil)
	configServer.SetConfig("order-service", "dev", "api.timeout", "30s", nil)

	server := NewServer(configServer)

	addr := ":8080"
	fmt.Println("⚙️ Go Config Server")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/apps     - List applications")
	fmt.Println("   POST /api/apps     - Create application")
	fmt.Println("   PUT  /api/config   - Set config")
	fmt.Println("   GET  /api/config   - Get config")
	fmt.Println("   GET  /api/configs  - Get all configs")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
