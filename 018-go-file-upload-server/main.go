package main

import (
	"crypto/sha256"
	"encoding/hex"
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

const (
	MaxFileSize = 50 * 1024 * 1024 // 50MB
	UploadDir   = "./uploads"
)

// FileInfo represents uploaded file metadata
type FileInfo struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Size        int64     `json:"size"`
	ContentType string    `json:"content_type"`
	Hash        string    `json:"hash"`
	URL         string    `json:"url"`
	UploadedAt  time.Time `json:"uploaded_at"`
}

// FileStore manages uploaded files
type FileStore struct {
	files  map[string]*FileInfo
	nextID int
	mu     sync.RWMutex
}

// NewFileStore creates a new file store
func NewFileStore() *FileStore {
	os.MkdirAll(UploadDir, 0755)
	return &FileStore{
		files:  make(map[string]*FileInfo),
		nextID: 1,
	}
}

// Add adds a new file
func (fs *FileStore) Add(info *FileInfo) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	fs.files[info.ID] = info
}

// Get retrieves file info
func (fs *FileStore) Get(id string) *FileInfo {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	return fs.files[id]
}

// List returns all files
func (fs *FileStore) List() []*FileInfo {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	
	files := make([]*FileInfo, 0, len(fs.files))
	for _, f := range fs.files {
		files = append(files, f)
	}
	return files
}

// Delete removes a file
func (fs *FileStore) Delete(id string) bool {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	
	if info, ok := fs.files[id]; ok {
		os.Remove(filepath.Join(UploadDir, info.ID+"_"+info.Name))
		delete(fs.files, id)
		return true
	}
	return false
}

// GetStats returns storage statistics
func (fs *FileStore) GetStats() map[string]interface{} {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	
	var totalSize int64
	for _, f := range fs.files {
		totalSize += f.Size
	}
	
	return map[string]interface{}{
		"total_files": len(fs.files),
		"total_size":  totalSize,
		"size_human":  formatBytes(totalSize),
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
	store *FileStore
}

func NewServer(store *FileStore) *Server {
	return &Server{store: store}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	
	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/upload" && r.Method == "POST":
		s.handleUpload(w, r)
	case path == "/api/files" && r.Method == "GET":
		s.handleList(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case strings.HasPrefix(path, "/api/files/") && r.Method == "DELETE":
		s.handleDelete(w, r)
	case strings.HasPrefix(path, "/files/"):
		s.handleDownload(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Parse multipart form
	r.Body = http.MaxBytesReader(w, r.Body, MaxFileSize)
	if err := r.ParseMultipartForm(MaxFileSize); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "File too large (max 50MB)"})
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "No file provided"})
		return
	}
	defer file.Close()

	// Validate file type (optional whitelist)
	contentType := header.Header.Get("Content-Type")
	
	// Generate unique ID
	id := fmt.Sprintf("%d_%x", time.Now().UnixNano(), time.Now().UnixNano()%10000)
	
	// Create destination file
	safeName := filepath.Base(header.Filename)
	destPath := filepath.Join(UploadDir, id+"_"+safeName)
	
	dst, err := os.Create(destPath)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save file"})
		return
	}
	defer dst.Close()

	// Copy file and calculate hash
	hasher := sha256.New()
	tee := io.TeeReader(file, hasher)
	size, err := io.Copy(dst, tee)
	if err != nil {
		os.Remove(destPath)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save file"})
		return
	}

	hash := hex.EncodeToString(hasher.Sum(nil))

	// Create file info
	info := &FileInfo{
		ID:          id,
		Name:        safeName,
		Size:        size,
		ContentType: contentType,
		Hash:        hash,
		URL:         fmt.Sprintf("/files/%s/%s", id, safeName),
		UploadedAt:  time.Now(),
	}

	s.store.Add(info)

	log.Printf("📤 Uploaded: %s (%s)", safeName, formatBytes(size))

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(info)
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.store.List())
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.store.GetStats())
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := strings.TrimPrefix(r.URL.Path, "/api/files/")
	
	if s.store.Delete(id) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "File not found"})
	}
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/files/"), "/")
	if len(parts) < 2 {
		http.NotFound(w, r)
		return
	}
	
	id := parts[0]
	info := s.store.Get(id)
	if info == nil {
		http.NotFound(w, r)
		return
	}

	filePath := filepath.Join(UploadDir, id+"_"+info.Name)
	
	// Set headers
	w.Header().Set("Content-Type", info.ContentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, info.Name))
	
	http.ServeFile(w, r, filePath)
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Go File Upload Server</title>
    <style>
        * { box-sizing: border-box; }
        body { font-family: Arial, sans-serif; max-width: 900px; margin: 50px auto; padding: 20px; background: #f5f5f5; }
        h1 { color: #2c3e50; }
        .upload-area { border: 3px dashed #3498db; padding: 40px; text-align: center; background: white; border-radius: 10px; margin: 20px 0; cursor: pointer; transition: all 0.3s; }
        .upload-area:hover { background: #ecf0f1; border-color: #2980b9; }
        .upload-area.dragover { background: #d5f5e3; border-color: #27ae60; }
        button { background: #3498db; color: white; padding: 12px 25px; border: none; border-radius: 5px; cursor: pointer; }
        button:hover { background: #2980b9; }
        .files { margin-top: 20px; }
        .file { background: white; padding: 15px; margin: 10px 0; border-radius: 8px; display: flex; justify-content: space-between; align-items: center; box-shadow: 0 2px 5px rgba(0,0,0,0.1); }
        .file-info { flex: 1; }
        .file-name { font-weight: bold; color: #2c3e50; }
        .file-meta { font-size: 12px; color: #7f8c8d; margin-top: 5px; }
        .file-actions button { margin-left: 10px; padding: 8px 15px; font-size: 12px; }
        .delete-btn { background: #e74c3c; }
        .stats { background: #3498db; color: white; padding: 15px; border-radius: 8px; margin-bottom: 20px; }
        #progress { display: none; margin-top: 10px; }
        progress { width: 100%; height: 20px; }
    </style>
</head>
<body>
    <h1>📁 Go File Upload Server</h1>
    
    <div class="stats" id="stats">Loading stats...</div>
    
    <div class="upload-area" id="dropzone" onclick="document.getElementById('fileInput').click()">
        <h3>📤 Drag & Drop files here or click to upload</h3>
        <p>Max file size: 50MB</p>
        <input type="file" id="fileInput" multiple style="display:none" onchange="uploadFiles(this.files)">
        <div id="progress">
            <progress id="progressBar" value="0" max="100"></progress>
            <span id="progressText"></span>
        </div>
    </div>
    
    <h2>📂 Uploaded Files</h2>
    <div class="files" id="files">Loading...</div>
    
    <script>
    const dropzone = document.getElementById('dropzone');
    
    dropzone.ondragover = (e) => { e.preventDefault(); dropzone.classList.add('dragover'); };
    dropzone.ondragleave = () => { dropzone.classList.remove('dragover'); };
    dropzone.ondrop = (e) => {
        e.preventDefault();
        dropzone.classList.remove('dragover');
        uploadFiles(e.dataTransfer.files);
    };
    
    async function uploadFiles(files) {
        for (const file of files) {
            const formData = new FormData();
            formData.append('file', file);
            
            document.getElementById('progress').style.display = 'block';
            document.getElementById('progressText').textContent = 'Uploading ' + file.name + '...';
            
            try {
                await fetch('/api/upload', { method: 'POST', body: formData });
                loadFiles();
            } catch(e) {
                alert('Upload failed: ' + e.message);
            }
        }
        document.getElementById('progress').style.display = 'none';
        loadStats();
    }
    
    async function loadFiles() {
        const files = await (await fetch('/api/files')).json();
        document.getElementById('files').innerHTML = files.length ? files.map(f => 
            '<div class="file">' +
            '<div class="file-info">' +
            '<div class="file-name">' + f.name + '</div>' +
            '<div class="file-meta">Size: ' + formatBytes(f.size) + ' | Type: ' + f.content_type + '</div>' +
            '</div>' +
            '<div class="file-actions">' +
            '<button onclick="location.href=\'' + f.url + '\'">Download</button>' +
            '<button class="delete-btn" onclick="deleteFile(\'' + f.id + '\')">Delete</button>' +
            '</div></div>'
        ).join('') : '<p>No files uploaded yet.</p>';
    }
    
    async function deleteFile(id) {
        if (confirm('Delete this file?')) {
            await fetch('/api/files/' + id, { method: 'DELETE' });
            loadFiles();
            loadStats();
        }
    }
    
    async function loadStats() {
        const stats = await (await fetch('/api/stats')).json();
        document.getElementById('stats').innerHTML = 
            '📊 Total Files: ' + stats.total_files + ' | Total Size: ' + stats.size_human;
    }
    
    function formatBytes(bytes) {
        if (bytes < 1024) return bytes + ' B';
        if (bytes < 1024*1024) return (bytes/1024).toFixed(1) + ' KB';
        return (bytes/1024/1024).toFixed(1) + ' MB';
    }
    
    loadFiles();
    loadStats();
    </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func main() {
	store := NewFileStore()
	server := NewServer(store)

	addr := ":8080"
	fmt.Println("📁 Go File Upload Server")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Printf("📂 Upload directory: %s\n", UploadDir)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/upload     - Upload file")
	fmt.Println("   GET  /api/files      - List files")
	fmt.Println("   GET  /api/stats      - Storage stats")
	fmt.Println("   DELETE /api/files/:id - Delete file")
	fmt.Println("   GET  /files/:id/:name - Download file")
	fmt.Println()
	fmt.Println("🖥️  Web UI: http://localhost:8080")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
