package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Migration represents a database migration
type Migration struct {
	Version     int       `json:"version"`
	Name        string    `json:"name"`
	UpSQL       string    `json:"up_sql"`
	DownSQL     string    `json:"down_sql"`
	AppliedAt   time.Time `json:"applied_at,omitempty"`
	Status      string    `json:"status"` // pending, applied, failed
}

// MigrationManager manages database migrations
type MigrationManager struct {
	Migrations     []*Migration
	MigrationsDir  string
	AppliedVersion int
}

// NewMigrationManager creates a new migration manager
func NewMigrationManager(dir string) *MigrationManager {
	os.MkdirAll(dir, 0755)
	mm := &MigrationManager{
		Migrations:    []*Migration{},
		MigrationsDir: dir,
	}
	mm.loadMigrations()
	return mm
}

// Create creates a new migration file
func (mm *MigrationManager) Create(name string) (*Migration, error) {
	// Get next version
	version := 1
	if len(mm.Migrations) > 0 {
		version = mm.Migrations[len(mm.Migrations)-1].Version + 1
	}

	migration := &Migration{
		Version: version,
		Name:    name,
		UpSQL:   fmt.Sprintf("-- Migration: %s\n-- TODO: Add your UP migration SQL here\n\n", name),
		DownSQL: fmt.Sprintf("-- Rollback: %s\n-- TODO: Add your DOWN migration SQL here\n\n", name),
		Status:  "pending",
	}

	// Save to file
	if err := mm.saveMigration(migration); err != nil {
		return nil, err
	}

	mm.Migrations = append(mm.Migrations, migration)
	return migration, nil
}

// saveMigration saves a migration to file
func (mm *MigrationManager) saveMigration(m *Migration) error {
	filename := fmt.Sprintf("%04d_%s.json", m.Version, sanitizeName(m.Name))
	path := filepath.Join(mm.MigrationsDir, filename)

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// loadMigrations loads all migrations from directory
func (mm *MigrationManager) loadMigrations() {
	files, _ := filepath.Glob(filepath.Join(mm.MigrationsDir, "*.json"))
	sort.Strings(files)

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		var m Migration
		if err := json.Unmarshal(data, &m); err != nil {
			continue
		}

		mm.Migrations = append(mm.Migrations, &m)

		if m.Status == "applied" && m.Version > mm.AppliedVersion {
			mm.AppliedVersion = m.Version
		}
	}
}

// Migrate applies all pending migrations
func (mm *MigrationManager) Migrate() ([]*Migration, error) {
	var applied []*Migration

	for _, m := range mm.Migrations {
		if m.Status == "pending" {
			// In real implementation, execute SQL here
			// db.Exec(m.UpSQL)

			m.Status = "applied"
			m.AppliedAt = time.Now()
			mm.saveMigration(m)
			mm.AppliedVersion = m.Version
			applied = append(applied, m)
		}
	}

	return applied, nil
}

// MigrateUp applies a specific number of migrations
func (mm *MigrationManager) MigrateUp(steps int) ([]*Migration, error) {
	var applied []*Migration
	count := 0

	for _, m := range mm.Migrations {
		if m.Status == "pending" && count < steps {
			m.Status = "applied"
			m.AppliedAt = time.Now()
			mm.saveMigration(m)
			mm.AppliedVersion = m.Version
			applied = append(applied, m)
			count++
		}
	}

	return applied, nil
}

// Rollback rolls back the last migration
func (mm *MigrationManager) Rollback(steps int) ([]*Migration, error) {
	var rolledBack []*Migration

	// Get applied migrations in reverse order
	var applied []*Migration
	for _, m := range mm.Migrations {
		if m.Status == "applied" {
			applied = append(applied, m)
		}
	}

	// Reverse
	for i := len(applied)/2 - 1; i >= 0; i-- {
		opp := len(applied) - 1 - i
		applied[i], applied[opp] = applied[opp], applied[i]
	}

	count := 0
	for _, m := range applied {
		if count >= steps {
			break
		}

		// In real implementation, execute SQL here
		// db.Exec(m.DownSQL)

		m.Status = "pending"
		m.AppliedAt = time.Time{}
		mm.saveMigration(m)
		rolledBack = append(rolledBack, m)
		count++

		// Update applied version
		mm.AppliedVersion = 0
		for _, mig := range mm.Migrations {
			if mig.Status == "applied" && mig.Version > mm.AppliedVersion {
				mm.AppliedVersion = mig.Version
			}
		}
	}

	return rolledBack, nil
}

// Status returns the current migration status
func (mm *MigrationManager) Status() map[string]interface{} {
	pending := 0
	applied := 0

	for _, m := range mm.Migrations {
		if m.Status == "pending" {
			pending++
		} else if m.Status == "applied" {
			applied++
		}
	}

	return map[string]interface{}{
		"current_version":   mm.AppliedVersion,
		"total_migrations":  len(mm.Migrations),
		"applied":           applied,
		"pending":           pending,
		"migrations":        mm.Migrations,
	}
}

// Reset rolls back all migrations
func (mm *MigrationManager) Reset() ([]*Migration, error) {
	return mm.Rollback(len(mm.Migrations))
}

// Fresh resets and re-runs all migrations
func (mm *MigrationManager) Fresh() ([]*Migration, error) {
	mm.Reset()
	return mm.Migrate()
}

func sanitizeName(name string) string {
	reg := regexp.MustCompile("[^a-zA-Z0-9]+")
	return strings.ToLower(reg.ReplaceAllString(name, "_"))
}

// Server handles HTTP requests
type Server struct {
	mm *MigrationManager
}

func NewServer(mm *MigrationManager) *Server {
	return &Server{mm: mm}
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
	case path == "/api/status" && r.Method == "GET":
		s.handleStatus(w, r)
	case path == "/api/create" && r.Method == "POST":
		s.handleCreate(w, r)
	case path == "/api/migrate" && r.Method == "POST":
		s.handleMigrate(w, r)
	case path == "/api/rollback" && r.Method == "POST":
		s.handleRollback(w, r)
	case path == "/api/reset" && r.Method == "POST":
		s.handleReset(w, r)
	case path == "/api/fresh" && r.Method == "POST":
		s.handleFresh(w, r)
	case strings.HasPrefix(path, "/api/migrations/"):
		s.handleGetMigration(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.mm.Status())
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	m, err := s.mm.Create(input.Name)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(m)
}

func (s *Server) handleMigrate(w http.ResponseWriter, r *http.Request) {
	steps := 0
	if s := r.URL.Query().Get("steps"); s != "" {
		steps, _ = strconv.Atoi(s)
	}

	var applied []*Migration
	var err error

	if steps > 0 {
		applied, err = s.mm.MigrateUp(steps)
	} else {
		applied, err = s.mm.Migrate()
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": fmt.Sprintf("Applied %d migration(s)", len(applied)),
		"applied": applied,
	})
}

func (s *Server) handleRollback(w http.ResponseWriter, r *http.Request) {
	steps := 1
	if s := r.URL.Query().Get("steps"); s != "" {
		steps, _ = strconv.Atoi(s)
	}

	rolledBack, err := s.mm.Rollback(steps)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":     fmt.Sprintf("Rolled back %d migration(s)", len(rolledBack)),
		"rolled_back": rolledBack,
	})
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	rolledBack, _ := s.mm.Reset()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":     "Database reset",
		"rolled_back": len(rolledBack),
	})
}

func (s *Server) handleFresh(w http.ResponseWriter, r *http.Request) {
	applied, _ := s.mm.Fresh()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Fresh migration complete",
		"applied": len(applied),
	})
}

func (s *Server) handleGetMigration(w http.ResponseWriter, r *http.Request) {
	versionStr := strings.TrimPrefix(r.URL.Path, "/api/migrations/")
	version, _ := strconv.Atoi(versionStr)

	for _, m := range s.mm.Migrations {
		if m.Version == version {
			json.NewEncoder(w).Encode(m)
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "Migration not found"})
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Migration Tool</title>
<style>
body{font-family:Arial;max-width:900px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#f39c12}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px;width:300px}
button{padding:10px 20px;background:#f39c12;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.danger{background:#e74c3c}
table{width:100%%;border-collapse:collapse}th,td{padding:10px;text-align:left;border-bottom:1px solid #0f3460}
.applied{color:#2ecc71}.pending{color:#f39c12}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#f39c12}
</style>
</head>
<body>
<h1>🔄 Go Migration Tool</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Create Migration</h3>
<input id="name" placeholder="Migration name (e.g., create_users_table)">
<button onclick="createMigration()">Create</button>
</div>
<div class="card">
<h3>🎮 Actions</h3>
<button onclick="migrate()">Migrate All</button>
<button onclick="migrateStep()">Migrate Step</button>
<button onclick="rollback()">Rollback</button>
<button class="danger" onclick="reset()">Reset</button>
<button class="danger" onclick="fresh()">Fresh</button>
</div>
<div class="card">
<h3>📋 Migrations</h3>
<table id="migrations"><tr><th>Version</th><th>Name</th><th>Status</th><th>Applied At</th></tr></table>
</div>
<script>
async function loadStatus(){
    const data=await(await fetch('/api/status')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+data.current_version+'</h3>Current</div>'+
        '<div class="stat"><h3>'+data.total_migrations+'</h3>Total</div>'+
        '<div class="stat"><h3>'+data.applied+'</h3>Applied</div>'+
        '<div class="stat"><h3>'+data.pending+'</h3>Pending</div>';
    document.getElementById('migrations').innerHTML='<tr><th>Version</th><th>Name</th><th>Status</th><th>Applied At</th></tr>'+
        (data.migrations||[]).map(m=>'<tr><td>'+m.version+'</td><td>'+m.name+'</td><td class="'+m.status+'">'+m.status+'</td><td>'+(m.applied_at?new Date(m.applied_at).toLocaleString():'-')+'</td></tr>').join('');
}
async function createMigration(){
    await fetch('/api/create',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:document.getElementById('name').value})});
    loadStatus();
}
async function migrate(){await fetch('/api/migrate',{method:'POST'});loadStatus();}
async function migrateStep(){await fetch('/api/migrate?steps=1',{method:'POST'});loadStatus();}
async function rollback(){await fetch('/api/rollback',{method:'POST'});loadStatus();}
async function reset(){if(confirm('Reset all?')){await fetch('/api/reset',{method:'POST'});loadStatus();}}
async function fresh(){if(confirm('Fresh migrate?')){await fetch('/api/fresh',{method:'POST'});loadStatus();}}
loadStatus();
</script>
</body>
</html>`)
}

func main() {
	mm := NewMigrationManager("./migrations")

	// Create some demo migrations if empty
	if len(mm.Migrations) == 0 {
		mm.Create("create_users_table")
		mm.Create("add_email_to_users")
		mm.Create("create_posts_table")
	}

	server := NewServer(mm)

	addr := ":8080"
	fmt.Println("🔄 Go Migration Tool")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Printf("📁 Migrations directory: %s\n", mm.MigrationsDir)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/status   - Migration status")
	fmt.Println("   POST /api/create   - Create migration")
	fmt.Println("   POST /api/migrate  - Run migrations")
	fmt.Println("   POST /api/rollback - Rollback")
	fmt.Println("   POST /api/reset    - Reset all")
	fmt.Println("   POST /api/fresh    - Fresh migrate")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
