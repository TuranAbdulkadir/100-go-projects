package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// CacheEntry represents a cached item
type CacheEntry struct {
	Key       string      `json:"key"`
	Value     interface{} `json:"value"`
	ExpiresAt time.Time   `json:"expires_at,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
	Node      string      `json:"node"`
}

// Node represents a cache node in the cluster
type Node struct {
	ID        string    `json:"id"`
	Address   string    `json:"address"`
	Status    string    `json:"status"` // active, inactive
	HashValue uint32    `json:"-"`
	Cache     map[string]*CacheEntry `json:"-"`
	mu        sync.RWMutex
}

// DistributedCache implements consistent hashing distributed cache
type DistributedCache struct {
	nodes       []*Node
	ring        []uint32           // Sorted hash values
	hashToNode  map[uint32]*Node   // Hash to node mapping
	virtualNodes int               // Virtual nodes per physical node
	mu          sync.RWMutex
	totalGets   int64
	totalSets   int64
	totalHits   int64
	totalMisses int64
}

// NewDistributedCache creates a new distributed cache
func NewDistributedCache(virtualNodes int) *DistributedCache {
	return &DistributedCache{
		nodes:        []*Node{},
		ring:         []uint32{},
		hashToNode:   make(map[uint32]*Node),
		virtualNodes: virtualNodes,
	}
}

// hash generates a consistent hash for a key
func (dc *DistributedCache) hash(key string) uint32 {
	h := sha256.Sum256([]byte(key))
	return uint32(h[0])<<24 | uint32(h[1])<<16 | uint32(h[2])<<8 | uint32(h[3])
}

// AddNode adds a node to the cluster
func (dc *DistributedCache) AddNode(id, address string) *Node {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	node := &Node{
		ID:      id,
		Address: address,
		Status:  "active",
		Cache:   make(map[string]*CacheEntry),
	}

	dc.nodes = append(dc.nodes, node)

	// Add virtual nodes to the ring
	for i := 0; i < dc.virtualNodes; i++ {
		virtualKey := fmt.Sprintf("%s#%d", id, i)
		hashValue := dc.hash(virtualKey)
		dc.ring = append(dc.ring, hashValue)
		dc.hashToNode[hashValue] = node
	}

	// Sort the ring
	sort.Slice(dc.ring, func(i, j int) bool {
		return dc.ring[i] < dc.ring[j]
	})

	return node
}

// RemoveNode removes a node from the cluster
func (dc *DistributedCache) RemoveNode(id string) bool {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	// Find and remove node
	idx := -1
	for i, n := range dc.nodes {
		if n.ID == id {
			idx = i
			break
		}
	}

	if idx == -1 {
		return false
	}

	// Remove from nodes list
	dc.nodes = append(dc.nodes[:idx], dc.nodes[idx+1:]...)

	// Remove virtual nodes from ring
	newRing := []uint32{}
	for _, hashVal := range dc.ring {
		if dc.hashToNode[hashVal].ID != id {
			newRing = append(newRing, hashVal)
		} else {
			delete(dc.hashToNode, hashVal)
		}
	}
	dc.ring = newRing

	return true
}

// getNode finds the node responsible for a key
func (dc *DistributedCache) getNode(key string) *Node {
	if len(dc.ring) == 0 {
		return nil
	}

	hashValue := dc.hash(key)

	// Binary search for the first node with hash >= key hash
	idx := sort.Search(len(dc.ring), func(i int) bool {
		return dc.ring[i] >= hashValue
	})

	// Wrap around to first node if necessary
	if idx >= len(dc.ring) {
		idx = 0
	}

	return dc.hashToNode[dc.ring[idx]]
}

// Set stores a value in the cache
func (dc *DistributedCache) Set(key string, value interface{}, ttl time.Duration) *CacheEntry {
	dc.mu.RLock()
	node := dc.getNode(key)
	dc.mu.RUnlock()

	if node == nil {
		return nil
	}

	entry := &CacheEntry{
		Key:       key,
		Value:     value,
		CreatedAt: time.Now(),
		Node:      node.ID,
	}

	if ttl > 0 {
		entry.ExpiresAt = time.Now().Add(ttl)
	}

	node.mu.Lock()
	node.Cache[key] = entry
	node.mu.Unlock()

	dc.mu.Lock()
	dc.totalSets++
	dc.mu.Unlock()

	return entry
}

// Get retrieves a value from the cache
func (dc *DistributedCache) Get(key string) (*CacheEntry, bool) {
	dc.mu.RLock()
	node := dc.getNode(key)
	dc.mu.RUnlock()

	if node == nil {
		return nil, false
	}

	dc.mu.Lock()
	dc.totalGets++
	dc.mu.Unlock()

	node.mu.RLock()
	entry, ok := node.Cache[key]
	node.mu.RUnlock()

	if !ok {
		dc.mu.Lock()
		dc.totalMisses++
		dc.mu.Unlock()
		return nil, false
	}

	// Check expiration
	if !entry.ExpiresAt.IsZero() && time.Now().After(entry.ExpiresAt) {
		node.mu.Lock()
		delete(node.Cache, key)
		node.mu.Unlock()
		dc.mu.Lock()
		dc.totalMisses++
		dc.mu.Unlock()
		return nil, false
	}

	dc.mu.Lock()
	dc.totalHits++
	dc.mu.Unlock()

	return entry, true
}

// Delete removes a key from the cache
func (dc *DistributedCache) Delete(key string) bool {
	dc.mu.RLock()
	node := dc.getNode(key)
	dc.mu.RUnlock()

	if node == nil {
		return false
	}

	node.mu.Lock()
	_, ok := node.Cache[key]
	if ok {
		delete(node.Cache, key)
	}
	node.mu.Unlock()

	return ok
}

// GetNodeForKey returns which node is responsible for a key
func (dc *DistributedCache) GetNodeForKey(key string) string {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	node := dc.getNode(key)
	if node == nil {
		return ""
	}
	return node.ID
}

// GetStats returns cache statistics
func (dc *DistributedCache) GetStats() map[string]interface{} {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	nodeStats := []map[string]interface{}{}
	totalKeys := 0

	for _, node := range dc.nodes {
		node.mu.RLock()
		keyCount := len(node.Cache)
		node.mu.RUnlock()
		totalKeys += keyCount

		nodeStats = append(nodeStats, map[string]interface{}{
			"id":     node.ID,
			"status": node.Status,
			"keys":   keyCount,
		})
	}

	hitRate := float64(0)
	if dc.totalGets > 0 {
		hitRate = float64(dc.totalHits) / float64(dc.totalGets) * 100
	}

	return map[string]interface{}{
		"nodes":         len(dc.nodes),
		"virtual_nodes": dc.virtualNodes,
		"total_keys":    totalKeys,
		"total_gets":    dc.totalGets,
		"total_sets":    dc.totalSets,
		"total_hits":    dc.totalHits,
		"total_misses":  dc.totalMisses,
		"hit_rate":      fmt.Sprintf("%.2f%%", hitRate),
		"node_stats":    nodeStats,
	}
}

// Server handles HTTP requests
type Server struct {
	cache *DistributedCache
}

func NewServer(cache *DistributedCache) *Server {
	return &Server{cache: cache}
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
	case path == "/api/cache" && r.Method == "POST":
		s.handleSet(w, r)
	case path == "/api/cache" && r.Method == "GET":
		s.handleGet(w, r)
	case path == "/api/cache" && r.Method == "DELETE":
		s.handleDelete(w, r)
	case path == "/api/nodes" && r.Method == "GET":
		s.handleListNodes(w, r)
	case path == "/api/nodes" && r.Method == "POST":
		s.handleAddNode(w, r)
	case path == "/api/locate" && r.Method == "GET":
		s.handleLocate(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleSet(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Key   string      `json:"key"`
		Value interface{} `json:"value"`
		TTL   int         `json:"ttl"` // seconds
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	entry := s.cache.Set(input.Key, input.Value, time.Duration(input.TTL)*time.Second)
	if entry == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"error": "No nodes available"})
		return
	}

	json.NewEncoder(w).Encode(entry)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	entry, ok := s.cache.Get(key)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Key not found"})
		return
	}
	json.NewEncoder(w).Encode(entry)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if s.cache.Delete(key) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Key not found"})
	}
}

func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	stats := s.cache.GetStats()
	json.NewEncoder(w).Encode(stats["node_stats"])
}

func (s *Server) handleAddNode(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID      string `json:"id"`
		Address string `json:"address"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	node := s.cache.AddNode(input.ID, input.Address)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":      node.ID,
		"address": node.Address,
		"status":  node.Status,
	})
}

func (s *Server) handleLocate(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	nodeID := s.cache.GetNodeForKey(key)
	
	hash := sha256.Sum256([]byte(key))
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"key":     key,
		"hash":    hex.EncodeToString(hash[:8]),
		"node_id": nodeID,
	})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.cache.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Distributed Cache</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#3498db}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#3498db;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#3498db}
.nodes{display:grid;grid-template-columns:repeat(3,1fr);gap:10px}
.node{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
pre{background:#0f3460;padding:15px;border-radius:8px}
</style>
</head>
<body>
<h1>🌐 Go Distributed Cache</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>💾 Set Value</h3>
<input id="key" placeholder="Key" value="user:1">
<input id="value" placeholder="Value" value="John Doe">
<input id="ttl" type="number" placeholder="TTL (s)" value="300">
<button onclick="setValue()">Set</button>
</div>
<div class="card">
<h3>🔍 Get Value</h3>
<input id="getKey" placeholder="Key" value="user:1">
<button onclick="getValue()">Get</button>
<button onclick="locateKey()">Locate Node</button>
<pre id="result">Click Get to retrieve value</pre>
</div>
<div class="card">
<h3>🖥️ Nodes</h3>
<div class="nodes" id="nodes"></div>
</div>
<script>
async function loadStats(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.nodes+'</h3>Nodes</div>'+
        '<div class="stat"><h3>'+stats.total_keys+'</h3>Keys</div>'+
        '<div class="stat"><h3>'+stats.hit_rate+'</h3>Hit Rate</div>'+
        '<div class="stat"><h3>'+stats.total_gets+'</h3>Gets</div>';
    document.getElementById('nodes').innerHTML=(stats.node_stats||[]).map(n=>
        '<div class="node"><strong>'+n.id+'</strong><br>'+n.keys+' keys<br>'+n.status+'</div>'
    ).join('');
}
async function setValue(){
    let val=document.getElementById('value').value;try{val=JSON.parse(val)}catch{}
    await fetch('/api/cache',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        key:document.getElementById('key').value,value:val,ttl:parseInt(document.getElementById('ttl').value)
    })});loadStats();
}
async function getValue(){
    const res=await fetch('/api/cache?key='+document.getElementById('getKey').value);
    document.getElementById('result').textContent=JSON.stringify(await res.json(),null,2);
}
async function locateKey(){
    const res=await fetch('/api/locate?key='+document.getElementById('getKey').value);
    document.getElementById('result').textContent=JSON.stringify(await res.json(),null,2);
}
loadStats();setInterval(loadStats,3000);
</script>
</body>
</html>`)
}

func main() {
	cache := NewDistributedCache(100) // 100 virtual nodes per physical node

	// Add demo nodes
	cache.AddNode("node-1", "localhost:6001")
	cache.AddNode("node-2", "localhost:6002")
	cache.AddNode("node-3", "localhost:6003")

	// Add demo data
	cache.Set("user:1", map[string]interface{}{"name": "John", "email": "john@example.com"}, time.Hour)
	cache.Set("user:2", map[string]interface{}{"name": "Jane", "email": "jane@example.com"}, time.Hour)
	cache.Set("session:abc", "user:1", 30*time.Minute)
	cache.Set("config:app", map[string]interface{}{"theme": "dark", "lang": "en"}, 0)

	server := NewServer(cache)

	addr := ":8080"
	fmt.Println("🌐 Go Distributed Cache")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST   /api/cache   - Set value")
	fmt.Println("   GET    /api/cache   - Get value")
	fmt.Println("   DELETE /api/cache   - Delete")
	fmt.Println("   GET    /api/nodes   - List nodes")
	fmt.Println("   POST   /api/nodes   - Add node")
	fmt.Println("   GET    /api/locate  - Find node for key")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
