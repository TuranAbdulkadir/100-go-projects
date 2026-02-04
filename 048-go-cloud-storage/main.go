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

// ObjectInfo represents metadata about a stored object
type ObjectInfo struct {
	Key          string    `json:"key"`
	Bucket       string    `json:"bucket"`
	Size         int64     `json:"size"`
	ContentType  string    `json:"content_type"`
	ETag         string    `json:"etag"`
	LastModified time.Time `json:"last_modified"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// Bucket represents a storage bucket
type Bucket struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	ObjectCount int     `json:"object_count"`
	TotalSize  int64    `json:"total_size"`
}

// CloudStorage implements object storage
type CloudStorage struct {
	basePath  string
	buckets   map[string]*Bucket
	objects   map[string]map[string]*ObjectInfo // bucket -> key -> info
	mu        sync.RWMutex
}

// NewCloudStorage creates a new cloud storage instance
func NewCloudStorage(basePath string) *CloudStorage {
	os.MkdirAll(basePath, 0755)
	return &CloudStorage{
		basePath: basePath,
		buckets:  make(map[string]*Bucket),
		objects:  make(map[string]map[string]*ObjectInfo),
	}
}

// CreateBucket creates a new bucket
func (cs *CloudStorage) CreateBucket(name string) (*Bucket, error) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	if _, ok := cs.buckets[name]; ok {
		return nil, fmt.Errorf("bucket already exists: %s", name)
	}

	bucketPath := filepath.Join(cs.basePath, name)
	if err := os.MkdirAll(bucketPath, 0755); err != nil {
		return nil, err
	}

	bucket := &Bucket{
		Name:      name,
		CreatedAt: time.Now(),
	}

	cs.buckets[name] = bucket
	cs.objects[name] = make(map[string]*ObjectInfo)

	return bucket, nil
}

// DeleteBucket deletes a bucket
func (cs *CloudStorage) DeleteBucket(name string) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	bucket, ok := cs.buckets[name]
	if !ok {
		return fmt.Errorf("bucket not found: %s", name)
	}

	if bucket.ObjectCount > 0 {
		return fmt.Errorf("bucket not empty")
	}

	bucketPath := filepath.Join(cs.basePath, name)
	os.RemoveAll(bucketPath)

	delete(cs.buckets, name)
	delete(cs.objects, name)

	return nil
}

// ListBuckets lists all buckets
func (cs *CloudStorage) ListBuckets() []*Bucket {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	result := make([]*Bucket, 0, len(cs.buckets))
	for _, b := range cs.buckets {
		result = append(result, b)
	}
	return result
}

// PutObject uploads an object
func (cs *CloudStorage) PutObject(bucket, key string, data []byte, contentType string, metadata map[string]string) (*ObjectInfo, error) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	b, ok := cs.buckets[bucket]
	if !ok {
		return nil, fmt.Errorf("bucket not found: %s", bucket)
	}

	// Calculate ETag
	hash := sha256.Sum256(data)
	etag := hex.EncodeToString(hash[:16])

	// Write to file
	objectPath := filepath.Join(cs.basePath, bucket, key)
	os.MkdirAll(filepath.Dir(objectPath), 0755)

	if err := os.WriteFile(objectPath, data, 0644); err != nil {
		return nil, err
	}

	// Check if updating existing
	existing, exists := cs.objects[bucket][key]
	if exists {
		b.TotalSize -= existing.Size
	} else {
		b.ObjectCount++
	}

	info := &ObjectInfo{
		Key:          key,
		Bucket:       bucket,
		Size:         int64(len(data)),
		ContentType:  contentType,
		ETag:         etag,
		LastModified: time.Now(),
		Metadata:     metadata,
	}

	cs.objects[bucket][key] = info
	b.TotalSize += info.Size

	return info, nil
}

// GetObject retrieves an object
func (cs *CloudStorage) GetObject(bucket, key string) ([]byte, *ObjectInfo, error) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	if _, ok := cs.buckets[bucket]; !ok {
		return nil, nil, fmt.Errorf("bucket not found: %s", bucket)
	}

	info, ok := cs.objects[bucket][key]
	if !ok {
		return nil, nil, fmt.Errorf("object not found: %s/%s", bucket, key)
	}

	objectPath := filepath.Join(cs.basePath, bucket, key)
	data, err := os.ReadFile(objectPath)
	if err != nil {
		return nil, nil, err
	}

	return data, info, nil
}

// DeleteObject deletes an object
func (cs *CloudStorage) DeleteObject(bucket, key string) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	b, ok := cs.buckets[bucket]
	if !ok {
		return fmt.Errorf("bucket not found: %s", bucket)
	}

	info, ok := cs.objects[bucket][key]
	if !ok {
		return fmt.Errorf("object not found: %s/%s", bucket, key)
	}

	objectPath := filepath.Join(cs.basePath, bucket, key)
	os.Remove(objectPath)

	b.ObjectCount--
	b.TotalSize -= info.Size
	delete(cs.objects[bucket], key)

	return nil
}

// ListObjects lists objects in a bucket
func (cs *CloudStorage) ListObjects(bucket, prefix string) []*ObjectInfo {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	objects, ok := cs.objects[bucket]
	if !ok {
		return nil
	}

	result := []*ObjectInfo{}
	for key, info := range objects {
		if prefix == "" || strings.HasPrefix(key, prefix) {
			result = append(result, info)
		}
	}

	return result
}

// CopyObject copies an object
func (cs *CloudStorage) CopyObject(srcBucket, srcKey, dstBucket, dstKey string) (*ObjectInfo, error) {
	data, info, err := cs.GetObject(srcBucket, srcKey)
	if err != nil {
		return nil, err
	}

	return cs.PutObject(dstBucket, dstKey, data, info.ContentType, info.Metadata)
}

// GetStats returns storage statistics
func (cs *CloudStorage) GetStats() map[string]interface{} {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	totalObjects := 0
	totalSize := int64(0)
	for _, b := range cs.buckets {
		totalObjects += b.ObjectCount
		totalSize += b.TotalSize
	}

	return map[string]interface{}{
		"total_buckets": len(cs.buckets),
		"total_objects": totalObjects,
		"total_size":    totalSize,
		"total_size_mb": float64(totalSize) / 1024 / 1024,
	}
}

// Server handles HTTP requests
type Server struct {
	storage *CloudStorage
}

func NewServer(storage *CloudStorage) *Server {
	return &Server{storage: storage}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/buckets" && r.Method == "GET":
		s.handleListBuckets(w, r)
	case path == "/api/buckets" && r.Method == "POST":
		s.handleCreateBucket(w, r)
	case strings.HasPrefix(path, "/api/buckets/") && r.Method == "DELETE":
		s.handleDeleteBucket(w, r)
	case path == "/api/objects" && r.Method == "POST":
		s.handleUpload(w, r)
	case strings.HasPrefix(path, "/api/objects/") && r.Method == "GET":
		s.handleDownload(w, r)
	case strings.HasPrefix(path, "/api/objects/") && r.Method == "DELETE":
		s.handleDeleteObject(w, r)
	case path == "/api/list" && r.Method == "GET":
		s.handleListObjects(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListBuckets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.storage.ListBuckets())
}

func (s *Server) handleCreateBucket(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var input struct {
		Name string `json:"name"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	bucket, err := s.storage.CreateBucket(input.Name)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(bucket)
}

func (s *Server) handleDeleteBucket(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	name := strings.TrimPrefix(r.URL.Path, "/api/buckets/")

	if err := s.storage.DeleteBucket(name); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	bucket := r.URL.Query().Get("bucket")
	key := r.URL.Query().Get("key")

	data, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	info, err := s.storage.PutObject(bucket, key, data, contentType, nil)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(info)
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/api/objects/"), "/", 2)
	if len(parts) != 2 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid path"})
		return
	}

	data, info, err := s.storage.GetObject(parts[0], parts[1])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", info.ContentType)
	w.Header().Set("ETag", info.ETag)
	w.Write(data)
}

func (s *Server) handleDeleteObject(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/api/objects/"), "/", 2)
	if len(parts) != 2 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := s.storage.DeleteObject(parts[0], parts[1]); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
}

func (s *Server) handleListObjects(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	bucket := r.URL.Query().Get("bucket")
	prefix := r.URL.Query().Get("prefix")
	json.NewEncoder(w).Encode(s.storage.ListObjects(bucket, prefix))
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.storage.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Cloud Storage</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#00bcd4}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#00bcd4;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.danger{background:#e74c3c}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#00bcd4}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460}
</style>
</head>
<body>
<h1>☁️ Go Cloud Storage</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>🪣 Create Bucket</h3>
<input id="bucketName" placeholder="Bucket name" value="my-bucket">
<button onclick="createBucket()">Create</button>
</div>
<div class="card">
<h3>📦 Buckets</h3>
<table id="buckets"><tr><th>Name</th><th>Objects</th><th>Size</th><th>Actions</th></tr></table>
</div>
<div class="card">
<h3>📄 Objects</h3>
<select id="selectedBucket" onchange="loadObjects()"></select>
<table id="objects"><tr><th>Key</th><th>Size</th><th>Type</th><th>Actions</th></tr></table>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_buckets+'</h3>Buckets</div>'+
        '<div class="stat"><h3>'+stats.total_objects+'</h3>Objects</div>'+
        '<div class="stat"><h3>'+stats.total_size_mb.toFixed(2)+'</h3>MB Used</div>'+
        '<div class="stat"><h3>'+stats.total_size+'</h3>Bytes</div>';
    const buckets=await(await fetch('/api/buckets')).json();
    document.getElementById('buckets').innerHTML='<tr><th>Name</th><th>Objects</th><th>Size</th><th>Actions</th></tr>'+
        (buckets||[]).map(b=>'<tr><td>'+b.name+'</td><td>'+b.object_count+'</td><td>'+b.total_size+'</td><td><button class="danger" onclick="deleteBucket(\''+b.name+'\')">Delete</button></td></tr>').join('');
    document.getElementById('selectedBucket').innerHTML=(buckets||[]).map(b=>'<option value="'+b.name+'">'+b.name+'</option>').join('');
    loadObjects();
}
async function loadObjects(){
    const bucket=document.getElementById('selectedBucket').value;
    if(!bucket)return;
    const objects=await(await fetch('/api/list?bucket='+bucket)).json();
    document.getElementById('objects').innerHTML='<tr><th>Key</th><th>Size</th><th>Type</th><th>Actions</th></tr>'+
        (objects||[]).map(o=>'<tr><td>'+o.key+'</td><td>'+o.size+'</td><td>'+o.content_type+'</td><td><button class="danger" onclick="deleteObject(\''+bucket+'\',\''+o.key+'\')">Delete</button></td></tr>').join('');
}
async function createBucket(){
    await fetch('/api/buckets',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:document.getElementById('bucketName').value})});loadData();
}
async function deleteBucket(name){await fetch('/api/buckets/'+name,{method:'DELETE'});loadData();}
async function deleteObject(bucket,key){await fetch('/api/objects/'+bucket+'/'+key,{method:'DELETE'});loadObjects();}
loadData();
</script>
</body>
</html>`)
}

func main() {
	storage := NewCloudStorage("./cloud_storage")

	// Create demo buckets and objects
	storage.CreateBucket("demo-bucket")
	storage.CreateBucket("backups")
	storage.PutObject("demo-bucket", "readme.txt", []byte("Hello, Cloud Storage!"), "text/plain", nil)
	storage.PutObject("demo-bucket", "config.json", []byte(`{"key":"value"}`), "application/json", nil)

	server := NewServer(storage)

	addr := ":8080"
	fmt.Println("☁️ Go Cloud Storage")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/buckets         - List buckets")
	fmt.Println("   POST /api/buckets         - Create bucket")
	fmt.Println("   DELETE /api/buckets/:name - Delete bucket")
	fmt.Println("   POST /api/objects?bucket=&key= - Upload")
	fmt.Println("   GET  /api/objects/:bucket/:key - Download")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
