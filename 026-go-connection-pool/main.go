package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Connection represents a database connection
type Connection struct {
	ID         int64     `json:"id"`
	InUse      bool      `json:"in_use"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	UseCount   int64     `json:"use_count"`
}

// PoolConfig configures the connection pool
type PoolConfig struct {
	MaxOpen        int           `json:"max_open"`       // Maximum open connections
	MaxIdle        int           `json:"max_idle"`       // Maximum idle connections
	ConnMaxLife    time.Duration `json:"conn_max_life"`  // Maximum connection lifetime
	ConnMaxIdle    time.Duration `json:"conn_max_idle"`  // Maximum idle time
	AcquireTimeout time.Duration `json:"acquire_timeout"` // Timeout for acquiring connection
}

// PoolStats holds pool statistics
type PoolStats struct {
	MaxOpen       int   `json:"max_open"`
	Open          int   `json:"open"`
	InUse         int   `json:"in_use"`
	Idle          int   `json:"idle"`
	WaitCount     int64 `json:"wait_count"`
	WaitDuration  int64 `json:"wait_duration_ms"`
	MaxIdleClosed int64 `json:"max_idle_closed"`
	MaxLifeClosed int64 `json:"max_life_closed"`
}

// Pool manages a pool of database connections
type Pool struct {
	config       PoolConfig
	conns        []*Connection
	freeConns    chan *Connection
	mu           sync.RWMutex
	nextID       int64
	waitCount    int64
	waitDuration int64
	idleClosed   int64
	lifeClosed   int64
	closed       bool
}

// NewPool creates a new connection pool
func NewPool(config PoolConfig) *Pool {
	if config.MaxOpen <= 0 {
		config.MaxOpen = 10
	}
	if config.MaxIdle <= 0 {
		config.MaxIdle = 5
	}
	if config.ConnMaxLife <= 0 {
		config.ConnMaxLife = time.Hour
	}
	if config.ConnMaxIdle <= 0 {
		config.ConnMaxIdle = 10 * time.Minute
	}
	if config.AcquireTimeout <= 0 {
		config.AcquireTimeout = 30 * time.Second
	}

	pool := &Pool{
		config:    config,
		conns:     make([]*Connection, 0, config.MaxOpen),
		freeConns: make(chan *Connection, config.MaxOpen),
	}

	// Pre-create some idle connections
	for i := 0; i < config.MaxIdle; i++ {
		conn := pool.createConnection()
		pool.conns = append(pool.conns, conn)
		pool.freeConns <- conn
	}

	// Start cleanup goroutine
	go pool.cleanup()

	return pool
}

// createConnection creates a new connection
func (p *Pool) createConnection() *Connection {
	id := atomic.AddInt64(&p.nextID, 1)
	return &Connection{
		ID:         id,
		InUse:      false,
		CreatedAt:  time.Now(),
		LastUsedAt: time.Now(),
		UseCount:   0,
	}
}

// Acquire gets a connection from the pool
func (p *Pool) Acquire(ctx context.Context) (*Connection, error) {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return nil, errors.New("pool is closed")
	}
	p.mu.RUnlock()

	start := time.Now()
	atomic.AddInt64(&p.waitCount, 1)
	defer func() {
		atomic.AddInt64(&p.waitDuration, time.Since(start).Milliseconds())
	}()

	// Try to get from free pool
	select {
	case conn := <-p.freeConns:
		if p.isExpired(conn) {
			p.closeConnection(conn)
			return p.Acquire(ctx)
		}
		conn.InUse = true
		conn.LastUsedAt = time.Now()
		conn.UseCount++
		return conn, nil
	default:
	}

	// Create new connection if under limit
	p.mu.Lock()
	if len(p.conns) < p.config.MaxOpen {
		conn := p.createConnection()
		conn.InUse = true
		conn.UseCount = 1
		p.conns = append(p.conns, conn)
		p.mu.Unlock()
		return conn, nil
	}
	p.mu.Unlock()

	// Wait for available connection
	ctx, cancel := context.WithTimeout(ctx, p.config.AcquireTimeout)
	defer cancel()

	select {
	case conn := <-p.freeConns:
		if p.isExpired(conn) {
			p.closeConnection(conn)
			return p.Acquire(ctx)
		}
		conn.InUse = true
		conn.LastUsedAt = time.Now()
		conn.UseCount++
		return conn, nil
	case <-ctx.Done():
		return nil, errors.New("acquire timeout")
	}
}

// Release returns a connection to the pool
func (p *Pool) Release(conn *Connection) {
	if conn == nil {
		return
	}

	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		p.closeConnection(conn)
		return
	}
	p.mu.RUnlock()

	conn.InUse = false
	conn.LastUsedAt = time.Now()

	// Check if expired
	if p.isExpired(conn) {
		p.closeConnection(conn)
		return
	}

	// Return to pool
	select {
	case p.freeConns <- conn:
	default:
		// Pool is full, close connection
		p.closeConnection(conn)
	}
}

// isExpired checks if connection is expired
func (p *Pool) isExpired(conn *Connection) bool {
	if time.Since(conn.CreatedAt) > p.config.ConnMaxLife {
		atomic.AddInt64(&p.lifeClosed, 1)
		return true
	}
	if time.Since(conn.LastUsedAt) > p.config.ConnMaxIdle {
		atomic.AddInt64(&p.idleClosed, 1)
		return true
	}
	return false
}

// closeConnection removes and closes a connection
func (p *Pool) closeConnection(conn *Connection) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i, c := range p.conns {
		if c.ID == conn.ID {
			p.conns = append(p.conns[:i], p.conns[i+1:]...)
			break
		}
	}
}

// cleanup periodically removes expired connections
func (p *Pool) cleanup() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return
		}

		// Remove expired connections
		for i := len(p.conns) - 1; i >= 0; i-- {
			conn := p.conns[i]
			if !conn.InUse && p.isExpired(conn) {
				p.conns = append(p.conns[:i], p.conns[i+1:]...)
			}
		}
		p.mu.Unlock()
	}
}

// Stats returns pool statistics
func (p *Pool) Stats() PoolStats {
	p.mu.RLock()
	defer p.mu.RUnlock()

	inUse := 0
	for _, conn := range p.conns {
		if conn.InUse {
			inUse++
		}
	}

	return PoolStats{
		MaxOpen:       p.config.MaxOpen,
		Open:          len(p.conns),
		InUse:         inUse,
		Idle:          len(p.conns) - inUse,
		WaitCount:     atomic.LoadInt64(&p.waitCount),
		WaitDuration:  atomic.LoadInt64(&p.waitDuration),
		MaxIdleClosed: atomic.LoadInt64(&p.idleClosed),
		MaxLifeClosed: atomic.LoadInt64(&p.lifeClosed),
	}
}

// Connections returns all connections info
func (p *Pool) Connections() []*Connection {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	result := make([]*Connection, len(p.conns))
	copy(result, p.conns)
	return result
}

// Close closes the pool
func (p *Pool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.closed = true
	close(p.freeConns)
	p.conns = nil
}

// Server handles HTTP requests
type Server struct {
	pool *Pool
}

func NewServer(pool *Pool) *Server {
	return &Server{pool: pool}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "/api/connections" && r.Method == "GET":
		s.handleConnections(w, r)
	case path == "/api/acquire" && r.Method == "POST":
		s.handleAcquire(w, r)
	case path == "/api/release" && r.Method == "POST":
		s.handleRelease(w, r)
	case path == "/api/simulate" && r.Method == "POST":
		s.handleSimulate(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.pool.Stats())
}

func (s *Server) handleConnections(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.pool.Connections())
}

func (s *Server) handleAcquire(w http.ResponseWriter, r *http.Request) {
	conn, err := s.pool.Acquire(context.Background())
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(conn)
}

func (s *Server) handleRelease(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID int64 `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	// Find and release connection
	for _, conn := range s.pool.Connections() {
		if conn.ID == input.ID {
			s.pool.Release(conn)
			json.NewEncoder(w).Encode(map[string]string{"message": "Released"})
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "Connection not found"})
}

func (s *Server) handleSimulate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Queries  int `json:"queries"`
		Duration int `json:"duration_ms"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		input.Queries = 10
		input.Duration = 100
	}

	results := make([]map[string]interface{}, input.Queries)
	var wg sync.WaitGroup

	for i := 0; i < input.Queries; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			start := time.Now()
			conn, err := s.pool.Acquire(context.Background())
			if err != nil {
				results[idx] = map[string]interface{}{"error": err.Error()}
				return
			}

			// Simulate query
			time.Sleep(time.Duration(input.Duration) * time.Millisecond)
			s.pool.Release(conn)

			results[idx] = map[string]interface{}{
				"conn_id":  conn.ID,
				"duration": time.Since(start).Milliseconds(),
			}
		}(i)
	}

	wg.Wait()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"queries": input.Queries,
		"results": results,
		"stats":   s.pool.Stats(),
	})
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Connection Pool</title>
<style>
body{font-family:Arial;max-width:900px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#3498db}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px;width:100px}
button{padding:10px 20px;background:#3498db;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#3498db}
.conn{display:inline-block;padding:8px 12px;margin:5px;border-radius:5px;font-size:12px}
.conn.idle{background:#27ae60}.conn.inuse{background:#e74c3c}
</style>
</head>
<body>
<h1>🔌 Go Connection Pool</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>🔗 Connections</h3>
<div id="conns"></div>
</div>
<div class="card">
<h3>🎮 Simulate Load</h3>
<input type="number" id="queries" value="10" placeholder="Queries">
<input type="number" id="duration" value="100" placeholder="Duration (ms)">
<button onclick="simulate()">Run Simulation</button>
</div>
<div class="card">
<h3>📊 Results</h3>
<pre id="results">Run simulation to see results</pre>
</div>
<script>
async function loadStats(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.open+'/'+stats.max_open+'</h3>Open</div>'+
        '<div class="stat"><h3>'+stats.in_use+'</h3>In Use</div>'+
        '<div class="stat"><h3>'+stats.idle+'</h3>Idle</div>'+
        '<div class="stat"><h3>'+stats.wait_count+'</h3>Waits</div>';
    const conns=await(await fetch('/api/connections')).json();
    document.getElementById('conns').innerHTML=(conns||[]).map(c=>
        '<span class="conn '+(c.in_use?'inuse':'idle')+'">#'+c.id+' ('+c.use_count+' uses)</span>'
    ).join('');
}
async function simulate(){
    const res=await fetch('/api/simulate',{
        method:'POST',
        headers:{'Content-Type':'application/json'},
        body:JSON.stringify({
            queries:parseInt(document.getElementById('queries').value),
            duration_ms:parseInt(document.getElementById('duration').value)
        })
    });
    document.getElementById('results').textContent=JSON.stringify(await res.json(),null,2);
    loadStats();
}
loadStats();setInterval(loadStats,2000);
</script>
</body>
</html>`)
}

func main() {
	config := PoolConfig{
		MaxOpen:        10,
		MaxIdle:        5,
		ConnMaxLife:    time.Hour,
		ConnMaxIdle:    10 * time.Minute,
		AcquireTimeout: 30 * time.Second,
	}

	pool := NewPool(config)
	server := NewServer(pool)

	addr := ":8080"
	fmt.Println("🔌 Go Connection Pool")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Printf("📊 Max Open: %d, Max Idle: %d\n", config.MaxOpen, config.MaxIdle)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/stats       - Pool statistics")
	fmt.Println("   GET  /api/connections - List connections")
	fmt.Println("   POST /api/acquire     - Acquire connection")
	fmt.Println("   POST /api/release     - Release connection")
	fmt.Println("   POST /api/simulate    - Simulate load")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
