package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// BackupConfig represents backup configuration
type BackupConfig struct {
	SourceDir   string   `json:"source_dir"`
	BackupDir   string   `json:"backup_dir"`
	Prefix      string   `json:"prefix"`
	MaxBackups  int      `json:"max_backups"`
	Compression bool     `json:"compression"`
	Excludes    []string `json:"excludes"`
}

// Backup represents a backup instance
type Backup struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	Size        int64     `json:"size"`
	FileCount   int       `json:"file_count"`
	CreatedAt   time.Time `json:"created_at"`
	Duration    int64     `json:"duration_ms"`
	Status      string    `json:"status"` // pending, running, completed, failed
	Error       string    `json:"error,omitempty"`
}

// BackupManager manages database backups
type BackupManager struct {
	Config  BackupConfig
	Backups []*Backup
	mu      sync.RWMutex
}

// NewBackupManager creates a new backup manager
func NewBackupManager(config BackupConfig) *BackupManager {
	os.MkdirAll(config.BackupDir, 0755)
	
	bm := &BackupManager{
		Config:  config,
		Backups: []*Backup{},
	}
	
	// Load existing backups
	bm.loadExistingBackups()
	
	return bm
}

// loadExistingBackups loads backup metadata from directory
func (bm *BackupManager) loadExistingBackups() {
	files, _ := filepath.Glob(filepath.Join(bm.Config.BackupDir, "*.zip"))
	
	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			continue
		}
		
		backup := &Backup{
			ID:        filepath.Base(file),
			Name:      filepath.Base(file),
			Path:      file,
			Size:      info.Size(),
			CreatedAt: info.ModTime(),
			Status:    "completed",
		}
		
		bm.Backups = append(bm.Backups, backup)
	}
}

// CreateBackup creates a new backup
func (bm *BackupManager) CreateBackup(name string) (*Backup, error) {
	bm.mu.Lock()
	
	if name == "" {
		name = time.Now().Format("2006-01-02_15-04-05")
	}
	
	id := fmt.Sprintf("%s_%s", bm.Config.Prefix, name)
	backupPath := filepath.Join(bm.Config.BackupDir, id+".zip")
	
	backup := &Backup{
		ID:        id,
		Name:      name,
		Path:      backupPath,
		CreatedAt: time.Now(),
		Status:    "running",
	}
	
	bm.Backups = append(bm.Backups, backup)
	bm.mu.Unlock()
	
	// Run backup
	start := time.Now()
	fileCount, err := bm.createZipBackup(backup)
	backup.Duration = time.Since(start).Milliseconds()
	
	if err != nil {
		backup.Status = "failed"
		backup.Error = err.Error()
		return backup, err
	}
	
	backup.FileCount = fileCount
	backup.Status = "completed"
	
	// Get file size
	if info, err := os.Stat(backupPath); err == nil {
		backup.Size = info.Size()
	}
	
	// Cleanup old backups
	bm.cleanupOldBackups()
	
	return backup, nil
}

// createZipBackup creates a zip backup
func (bm *BackupManager) createZipBackup(backup *Backup) (int, error) {
	zipFile, err := os.Create(backup.Path)
	if err != nil {
		return 0, err
	}
	defer zipFile.Close()
	
	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()
	
	fileCount := 0
	
	err = filepath.Walk(bm.Config.SourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		// Check excludes
		for _, exclude := range bm.Config.Excludes {
			if matched, _ := filepath.Match(exclude, info.Name()); matched {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		
		if info.IsDir() {
			return nil
		}
		
		// Get relative path
		relPath, _ := filepath.Rel(bm.Config.SourceDir, path)
		
		// Create zip entry
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = relPath
		
		if bm.Config.Compression {
			header.Method = zip.Deflate
		}
		
		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}
		
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		
		_, err = io.Copy(writer, file)
		fileCount++
		
		return err
	})
	
	return fileCount, err
}

// cleanupOldBackups removes old backups beyond MaxBackups
func (bm *BackupManager) cleanupOldBackups() {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	
	if bm.Config.MaxBackups <= 0 || len(bm.Backups) <= bm.Config.MaxBackups {
		return
	}
	
	// Remove oldest backups
	for len(bm.Backups) > bm.Config.MaxBackups {
		oldest := bm.Backups[0]
		os.Remove(oldest.Path)
		bm.Backups = bm.Backups[1:]
	}
}

// RestoreBackup restores a backup
func (bm *BackupManager) RestoreBackup(id, destDir string) error {
	bm.mu.RLock()
	var backup *Backup
	for _, b := range bm.Backups {
		if b.ID == id || b.ID+".zip" == id {
			backup = b
			break
		}
	}
	bm.mu.RUnlock()
	
	if backup == nil {
		return fmt.Errorf("backup not found")
	}
	
	return bm.unzipBackup(backup.Path, destDir)
}

// unzipBackup extracts a zip backup
func (bm *BackupManager) unzipBackup(src, dest string) error {
	reader, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer reader.Close()
	
	os.MkdirAll(dest, 0755)
	
	for _, file := range reader.File {
		path := filepath.Join(dest, file.Name)
		
		// Security: prevent path traversal
		if !strings.HasPrefix(path, filepath.Clean(dest)+string(os.PathSeparator)) {
			continue
		}
		
		if file.FileInfo().IsDir() {
			os.MkdirAll(path, file.Mode())
			continue
		}
		
		os.MkdirAll(filepath.Dir(path), 0755)
		
		destFile, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
		if err != nil {
			return err
		}
		
		srcFile, err := file.Open()
		if err != nil {
			destFile.Close()
			return err
		}
		
		io.Copy(destFile, srcFile)
		destFile.Close()
		srcFile.Close()
	}
	
	return nil
}

// DeleteBackup deletes a backup
func (bm *BackupManager) DeleteBackup(id string) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	
	for i, b := range bm.Backups {
		if b.ID == id || b.ID+".zip" == id {
			os.Remove(b.Path)
			bm.Backups = append(bm.Backups[:i], bm.Backups[i+1:]...)
			return nil
		}
	}
	
	return fmt.Errorf("backup not found")
}

// GetStats returns backup statistics
func (bm *BackupManager) GetStats() map[string]interface{} {
	bm.mu.RLock()
	defer bm.mu.RUnlock()
	
	var totalSize int64
	for _, b := range bm.Backups {
		totalSize += b.Size
	}
	
	return map[string]interface{}{
		"total_backups": len(bm.Backups),
		"total_size":    totalSize,
		"size_human":    formatBytes(totalSize),
		"config":        bm.Config,
	}
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// Server handles HTTP requests
type Server struct {
	bm *BackupManager
}

func NewServer(bm *BackupManager) *Server {
	return &Server{bm: bm}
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
	case path == "/api/backups" && r.Method == "GET":
		s.handleList(w, r)
	case path == "/api/backups" && r.Method == "POST":
		s.handleCreate(w, r)
	case strings.HasPrefix(path, "/api/backups/") && r.Method == "DELETE":
		s.handleDelete(w, r)
	case path == "/api/restore" && r.Method == "POST":
		s.handleRestore(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case strings.HasPrefix(path, "/api/download/"):
		s.handleDownload(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	s.bm.mu.RLock()
	defer s.bm.mu.RUnlock()
	json.NewEncoder(w).Encode(s.bm.Backups)
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	
	backup, err := s.bm.CreateBackup(input.Name)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(backup)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/backups/")
	
	if err := s.bm.DeleteBackup(id); err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
}

func (s *Server) handleRestore(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID      string `json:"id"`
		DestDir string `json:"dest_dir"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}
	
	if input.DestDir == "" {
		input.DestDir = "./restored_" + time.Now().Format("20060102_150405")
	}
	
	if err := s.bm.RestoreBackup(input.ID, input.DestDir); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":  "Restored",
		"dest_dir": input.DestDir,
	})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.bm.GetStats())
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/download/")
	
	s.bm.mu.RLock()
	var backup *Backup
	for _, b := range s.bm.Backups {
		if b.ID == id || b.ID+".zip" == id {
			backup = b
			break
		}
	}
	s.bm.mu.RUnlock()
	
	if backup == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Backup not found"})
		return
	}
	
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.zip"`, backup.ID))
	http.ServeFile(w, r, backup.Path)
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Database Backup</title>
<style>
body{font-family:Arial;max-width:900px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#27ae60}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px;width:200px}
button{padding:10px 20px;background:#27ae60;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.danger{background:#e74c3c}
table{width:100%%;border-collapse:collapse}th,td{padding:10px;text-align:left;border-bottom:1px solid #0f3460}
.stats{display:grid;grid-template-columns:repeat(3,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#27ae60}
</style>
</head>
<body>
<h1>💾 Go Database Backup</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Create Backup</h3>
<input id="name" placeholder="Backup name (optional)">
<button onclick="createBackup()">Create Backup</button>
</div>
<div class="card">
<h3>📋 Backups</h3>
<table id="backups"><tr><th>Name</th><th>Size</th><th>Files</th><th>Created</th><th>Actions</th></tr></table>
</div>
<script>
async function loadBackups(){
    const backups=await(await fetch('/api/backups')).json();
    document.getElementById('backups').innerHTML='<tr><th>Name</th><th>Size</th><th>Files</th><th>Created</th><th>Actions</th></tr>'+
        (backups||[]).map(b=>'<tr><td>'+b.name+'</td><td>'+formatBytes(b.size)+'</td><td>'+b.file_count+'</td><td>'+new Date(b.created_at).toLocaleString()+'</td><td><button onclick="downloadBackup(\''+b.id+'\')">Download</button><button class="danger" onclick="deleteBackup(\''+b.id+'\')">Delete</button></td></tr>').join('');
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_backups+'</h3>Backups</div>'+
        '<div class="stat"><h3>'+stats.size_human+'</h3>Total Size</div>'+
        '<div class="stat"><h3>'+stats.config.max_backups+'</h3>Max Backups</div>';
}
async function createBackup(){
    await fetch('/api/backups',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:document.getElementById('name').value})});
    loadBackups();
}
function downloadBackup(id){window.location='/api/download/'+id;}
async function deleteBackup(id){
    if(confirm('Delete?')){await fetch('/api/backups/'+id,{method:'DELETE'});loadBackups();}
}
function formatBytes(b){if(b<1024)return b+' B';if(b<1024*1024)return(b/1024).toFixed(1)+' KB';return(b/1024/1024).toFixed(1)+' MB';}
loadBackups();
</script>
</body>
</html>`)
}

func main() {
	// Create a demo source directory
	sourceDir := "./demo_data"
	os.MkdirAll(sourceDir, 0755)
	
	// Create some demo files
	os.WriteFile(filepath.Join(sourceDir, "users.json"), []byte(`[{"id":1,"name":"John"},{"id":2,"name":"Jane"}]`), 0644)
	os.WriteFile(filepath.Join(sourceDir, "config.json"), []byte(`{"version":"1.0","database":"postgres"}`), 0644)
	os.WriteFile(filepath.Join(sourceDir, "data.sql"), []byte(`INSERT INTO users VALUES (1, 'John');`), 0644)
	
	config := BackupConfig{
		SourceDir:   sourceDir,
		BackupDir:   "./backups",
		Prefix:      "backup",
		MaxBackups:  10,
		Compression: true,
		Excludes:    []string{"*.tmp", "*.log"},
	}
	
	bm := NewBackupManager(config)
	server := NewServer(bm)
	
	addr := ":8080"
	fmt.Println("💾 Go Database Backup")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Printf("📁 Source: %s\n", sourceDir)
	fmt.Printf("💾 Backups: %s\n", config.BackupDir)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET    /api/backups   - List backups")
	fmt.Println("   POST   /api/backups   - Create backup")
	fmt.Println("   DELETE /api/backups/:id - Delete")
	fmt.Println("   POST   /api/restore   - Restore backup")
	fmt.Println("   GET    /api/download/:id - Download")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")
	
	log.Fatal(http.ListenAndServe(addr, server))
}
