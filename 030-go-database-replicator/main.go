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

// ReplicationMode defines the replication strategy
type ReplicationMode string

const (
	ModeMasterSlave  ReplicationMode = "master-slave"  // Single master, multiple slaves
	ModeMasterMaster ReplicationMode = "master-master" // Multi-master
)

// ReplicationState represents the state of a node
type ReplicationState string

const (
	StateHealthy    ReplicationState = "healthy"
	StateLagging    ReplicationState = "lagging"
	StateDown       ReplicationState = "down"
	StateSyncing    ReplicationState = "syncing"
)

// WALEntry represents a Write-Ahead Log entry
type WALEntry struct {
	LSN       int64                  `json:"lsn"`       // Log Sequence Number
	Operation string                 `json:"operation"` // INSERT, UPDATE, DELETE
	Table     string                 `json:"table"`
	Key       string                 `json:"key"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

// Node represents a database node
type Node struct {
	ID       string           `json:"id"`
	Name     string           `json:"name"`
	Role     string           `json:"role"` // master, slave
	Address  string           `json:"address"`
	State    ReplicationState `json:"state"`
	LastLSN  int64            `json:"last_lsn"`
	Lag      int64            `json:"lag"` // LSN lag from master
	LastSync time.Time        `json:"last_sync"`
	Data     map[string]map[string]interface{} `json:"-"` // table -> key -> data
	mu       sync.RWMutex
}

// Replicator manages database replication
type Replicator struct {
	Mode    ReplicationMode        `json:"mode"`
	Master  *Node                  `json:"master"`
	Slaves  []*Node                `json:"slaves"`
	WAL     []WALEntry             `json:"wal"`
	CurrentLSN int64               `json:"current_lsn"`
	mu      sync.RWMutex
}

// NewReplicator creates a new replicator
func NewReplicator(mode ReplicationMode) *Replicator {
	r := &Replicator{
		Mode:   mode,
		Slaves: []*Node{},
		WAL:    []WALEntry{},
	}

	// Create master node
	r.Master = &Node{
		ID:      "master-1",
		Name:    "Master",
		Role:    "master",
		Address: "localhost:5432",
		State:   StateHealthy,
		Data:    make(map[string]map[string]interface{}),
	}

	// Create slave nodes
	for i := 1; i <= 2; i++ {
		slave := &Node{
			ID:       fmt.Sprintf("slave-%d", i),
			Name:     fmt.Sprintf("Slave %d", i),
			Role:     "slave",
			Address:  fmt.Sprintf("localhost:543%d", 2+i),
			State:    StateHealthy,
			LastSync: time.Now(),
			Data:     make(map[string]map[string]interface{}),
		}
		r.Slaves = append(r.Slaves, slave)
	}

	// Start replication loop
	go r.replicationLoop()

	return r
}

// Write performs a write operation on master
func (r *Replicator) Write(table, key string, data map[string]interface{}, op string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Increment LSN
	r.CurrentLSN++

	// Create WAL entry
	entry := WALEntry{
		LSN:       r.CurrentLSN,
		Operation: op,
		Table:     table,
		Key:       key,
		Data:      data,
		Timestamp: time.Now(),
	}
	r.WAL = append(r.WAL, entry)

	// Keep only last 1000 WAL entries
	if len(r.WAL) > 1000 {
		r.WAL = r.WAL[len(r.WAL)-1000:]
	}

	// Apply to master
	r.applyToNode(r.Master, entry)
	r.Master.LastLSN = r.CurrentLSN
}

// Read performs a read operation (can be from slave for load balancing)
func (r *Replicator) Read(table, key string, fromSlave bool) (map[string]interface{}, bool) {
	var node *Node

	if fromSlave && len(r.Slaves) > 0 {
		// Simple round-robin load balancing
		for _, slave := range r.Slaves {
			if slave.State == StateHealthy {
				node = slave
				break
			}
		}
	}

	if node == nil {
		node = r.Master
	}

	node.mu.RLock()
	defer node.mu.RUnlock()

	if tableData, ok := node.Data[table]; ok {
		if data, ok := tableData[key]; ok {
			return data.(map[string]interface{}), true
		}
	}
	return nil, false
}

// applyToNode applies a WAL entry to a node
func (r *Replicator) applyToNode(node *Node, entry WALEntry) {
	node.mu.Lock()
	defer node.mu.Unlock()

	if node.Data[entry.Table] == nil {
		node.Data[entry.Table] = make(map[string]interface{})
	}

	switch entry.Operation {
	case "INSERT", "UPDATE":
		node.Data[entry.Table][entry.Key] = entry.Data
	case "DELETE":
		delete(node.Data[entry.Table], entry.Key)
	}

	node.LastLSN = entry.LSN
}

// replicationLoop continuously syncs slaves
func (r *Replicator) replicationLoop() {
	ticker := time.NewTicker(500 * time.Millisecond)
	for range ticker.C {
		r.syncSlaves()
	}
}

// syncSlaves replicates data to slave nodes
func (r *Replicator) syncSlaves() {
	r.mu.RLock()
	masterLSN := r.CurrentLSN
	wal := r.WAL
	r.mu.RUnlock()

	for _, slave := range r.Slaves {
		if slave.State == StateDown {
			continue
		}

		// Find entries to replicate
		for _, entry := range wal {
			if entry.LSN > slave.LastLSN {
				slave.State = StateSyncing
				r.applyToNode(slave, entry)
			}
		}

		// Update lag and state
		slave.Lag = masterLSN - slave.LastLSN
		if slave.Lag == 0 {
			slave.State = StateHealthy
		} else if slave.Lag > 10 {
			slave.State = StateLagging
		}
		slave.LastSync = time.Now()
	}
}

// GetStats returns replication statistics
func (r *Replicator) GetStats() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	slaveStats := []map[string]interface{}{}
	for _, slave := range r.Slaves {
		slaveStats = append(slaveStats, map[string]interface{}{
			"id":        slave.ID,
			"name":      slave.Name,
			"state":     slave.State,
			"last_lsn":  slave.LastLSN,
			"lag":       slave.Lag,
			"last_sync": slave.LastSync,
		})
	}

	return map[string]interface{}{
		"mode":        r.Mode,
		"master_lsn":  r.CurrentLSN,
		"wal_size":    len(r.WAL),
		"master": map[string]interface{}{
			"id":       r.Master.ID,
			"name":     r.Master.Name,
			"state":    r.Master.State,
			"last_lsn": r.Master.LastLSN,
		},
		"slaves": slaveStats,
	}
}

// GetWAL returns recent WAL entries
func (r *Replicator) GetWAL(limit int) []WALEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if limit > len(r.WAL) {
		limit = len(r.WAL)
	}
	return r.WAL[len(r.WAL)-limit:]
}

// FailoverSlave simulates a slave failure
func (r *Replicator) FailoverSlave(slaveID string) bool {
	for _, slave := range r.Slaves {
		if slave.ID == slaveID {
			if slave.State == StateDown {
				slave.State = StateSyncing
			} else {
				slave.State = StateDown
			}
			return true
		}
	}
	return false
}

// GetData returns all data from a node
func (r *Replicator) GetData(nodeID string) map[string]map[string]interface{} {
	var node *Node

	if nodeID == r.Master.ID {
		node = r.Master
	} else {
		for _, slave := range r.Slaves {
			if slave.ID == nodeID {
				node = slave
				break
			}
		}
	}

	if node == nil {
		return nil
	}

	node.mu.RLock()
	defer node.mu.RUnlock()

	result := make(map[string]map[string]interface{})
	for table, data := range node.Data {
		result[table] = make(map[string]interface{})
		for k, v := range data {
			result[table][k] = v
		}
	}
	return result
}

// Server handles HTTP requests
type Server struct {
	replicator *Replicator
}

func NewServer(replicator *Replicator) *Server {
	return &Server{replicator: replicator}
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
	case path == "/api/write" && r.Method == "POST":
		s.handleWrite(w, r)
	case path == "/api/read" && r.Method == "GET":
		s.handleRead(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "/api/wal" && r.Method == "GET":
		s.handleWAL(w, r)
	case path == "/api/failover" && r.Method == "POST":
		s.handleFailover(w, r)
	case strings.HasPrefix(path, "/api/data/"):
		s.handleGetData(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleWrite(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Table     string                 `json:"table"`
		Key       string                 `json:"key"`
		Data      map[string]interface{} `json:"data"`
		Operation string                 `json:"operation"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if input.Operation == "" {
		input.Operation = "INSERT"
	}

	s.replicator.Write(input.Table, input.Key, input.Data, input.Operation)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"lsn":     s.replicator.CurrentLSN,
	})
}

func (s *Server) handleRead(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	key := r.URL.Query().Get("key")
	fromSlave := r.URL.Query().Get("slave") == "true"

	data, ok := s.replicator.Read(table, key, fromSlave)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
		return
	}

	json.NewEncoder(w).Encode(data)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.replicator.GetStats())
}

func (s *Server) handleWAL(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.replicator.GetWAL(50))
}

func (s *Server) handleFailover(w http.ResponseWriter, r *http.Request) {
	var input struct {
		SlaveID string `json:"slave_id"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if s.replicator.FailoverSlave(input.SlaveID) {
		json.NewEncoder(w).Encode(map[string]string{"status": "toggled"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Slave not found"})
	}
}

func (s *Server) handleGetData(w http.ResponseWriter, r *http.Request) {
	nodeID := strings.TrimPrefix(r.URL.Path, "/api/data/")
	data := s.replicator.GetData(nodeID)
	if data == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Node not found"})
		return
	}
	json.NewEncoder(w).Encode(data)
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Database Replicator</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#2ecc71}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#2ecc71;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.nodes{display:grid;grid-template-columns:repeat(3,1fr);gap:15px;margin:20px 0}
.node{background:#0f3460;padding:20px;border-radius:10px;text-align:center}
.node h3{margin:0 0 10px 0}.node.master{border:2px solid #2ecc71}
.healthy{color:#2ecc71}.lagging{color:#f39c12}.down{color:#e74c3c}.syncing{color:#3498db}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460;font-size:12px}
</style>
</head>
<body>
<h1>🔄 Go Database Replicator</h1>
<div class="nodes" id="nodes"></div>
<div class="card">
<h3>✏️ Write Data (to Master)</h3>
<input id="table" placeholder="Table" value="users">
<input id="key" placeholder="Key" value="1">
<input id="data" placeholder="Data (JSON)" value='{"name":"John"}'>
<button onclick="writeData()">Write</button>
</div>
<div class="card">
<h3>📊 WAL (Write-Ahead Log)</h3>
<table id="wal"><tr><th>LSN</th><th>Operation</th><th>Table</th><th>Key</th><th>Time</th></tr></table>
</div>
<script>
async function loadStats(){
    const stats=await(await fetch('/api/stats')).json();
    let html='<div class="node master"><h3>👑 '+stats.master.name+'</h3><div class="'+stats.master.state+'">'+stats.master.state+'</div><div>LSN: '+stats.master.last_lsn+'</div></div>';
    (stats.slaves||[]).forEach(s=>{
        html+='<div class="node"><h3>📋 '+s.name+'</h3><div class="'+s.state+'">'+s.state+'</div><div>LSN: '+s.last_lsn+' (lag: '+s.lag+')</div><button onclick="toggleSlave(\''+s.id+'\')">Toggle</button></div>';
    });
    document.getElementById('nodes').innerHTML=html;
    const wal=await(await fetch('/api/wal')).json();
    document.getElementById('wal').innerHTML='<tr><th>LSN</th><th>Op</th><th>Table</th><th>Key</th><th>Time</th></tr>'+
        (wal||[]).reverse().slice(0,10).map(e=>'<tr><td>'+e.lsn+'</td><td>'+e.operation+'</td><td>'+e.table+'</td><td>'+e.key+'</td><td>'+new Date(e.timestamp).toLocaleTimeString()+'</td></tr>').join('');
}
async function writeData(){
    let data;try{data=JSON.parse(document.getElementById('data').value)}catch{data={value:document.getElementById('data').value}}
    await fetch('/api/write',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        table:document.getElementById('table').value,
        key:document.getElementById('key').value,
        data:data,operation:'INSERT'})});loadStats();
}
async function toggleSlave(id){await fetch('/api/failover',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({slave_id:id})});loadStats();}
loadStats();setInterval(loadStats,2000);
</script>
</body>
</html>`)
}

func main() {
	replicator := NewReplicator(ModeMasterSlave)

	// Add demo data
	replicator.Write("users", "1", map[string]interface{}{"name": "John", "email": "john@example.com"}, "INSERT")
	replicator.Write("users", "2", map[string]interface{}{"name": "Jane", "email": "jane@example.com"}, "INSERT")
	replicator.Write("products", "1", map[string]interface{}{"name": "Widget", "price": 99.99}, "INSERT")

	server := NewServer(replicator)

	addr := ":8080"
	fmt.Println("🔄 Go Database Replicator")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Printf("📊 Mode: %s\n", replicator.Mode)
	fmt.Printf("👑 Master: %s\n", replicator.Master.ID)
	fmt.Printf("📋 Slaves: %d\n", len(replicator.Slaves))
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/write    - Write to master")
	fmt.Println("   GET  /api/read     - Read (with ?slave=true)")
	fmt.Println("   GET  /api/stats    - Replication stats")
	fmt.Println("   GET  /api/wal      - View WAL")
	fmt.Println("   POST /api/failover - Toggle slave state")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
