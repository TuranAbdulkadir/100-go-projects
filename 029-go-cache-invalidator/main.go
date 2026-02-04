package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// InvalidationStrategy defines how to invalidate cache
type InvalidationStrategy string

const (
	StrategyImmediate InvalidationStrategy = "immediate" // Invalidate now
	StrategyDeferred  InvalidationStrategy = "deferred"  // Invalidate after delay
	StrategyPattern   InvalidationStrategy = "pattern"   // Invalidate by pattern
	StrategyTag       InvalidationStrategy = "tag"       // Invalidate by tag
	StrategyAll       InvalidationStrategy = "all"       // Invalidate all
)

// CacheEntry represents a cached item
type CacheEntry struct {
	Key        string                 `json:"key"`
	Value      interface{}            `json:"value"`
	Tags       []string               `json:"tags"`
	ExpiresAt  time.Time              `json:"expires_at"`
	Metadata   map[string]interface{} `json:"metadata"`
	Version    int                    `json:"version"`
	Dependencies []string             `json:"dependencies"`
}

// InvalidationEvent represents a cache invalidation event
type InvalidationEvent struct {
	ID         string               `json:"id"`
	Strategy   InvalidationStrategy `json:"strategy"`
	Target     string               `json:"target"` // key, pattern, or tag
	Timestamp  time.Time            `json:"timestamp"`
	Count      int                  `json:"count"` // number of keys invalidated
	Status     string               `json:"status"`
}

// CacheInvalidator manages cache invalidation
type CacheInvalidator struct {
	cache      map[string]*CacheEntry
	tagIndex   map[string][]string // tag -> keys
	depIndex   map[string][]string // key -> dependent keys
	events     []InvalidationEvent
	pending    []InvalidationEvent
	mu         sync.RWMutex
	eventID    int
}

// NewCacheInvalidator creates a new cache invalidator
func NewCacheInvalidator() *CacheInvalidator {
	ci := &CacheInvalidator{
		cache:    make(map[string]*CacheEntry),
		tagIndex: make(map[string][]string),
		depIndex: make(map[string][]string),
		events:   []InvalidationEvent{},
		pending:  []InvalidationEvent{},
	}

	// Start background processor for deferred invalidations
	go ci.processDeferred()

	return ci
}

// Set adds an entry to the cache
func (ci *CacheInvalidator) Set(entry *CacheEntry) {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	// Increment version if key exists
	if existing, ok := ci.cache[entry.Key]; ok {
		entry.Version = existing.Version + 1
	} else {
		entry.Version = 1
	}

	ci.cache[entry.Key] = entry

	// Index by tags
	for _, tag := range entry.Tags {
		ci.tagIndex[tag] = append(ci.tagIndex[tag], entry.Key)
	}

	// Index dependencies
	for _, dep := range entry.Dependencies {
		ci.depIndex[dep] = append(ci.depIndex[dep], entry.Key)
	}
}

// Get retrieves an entry from cache
func (ci *CacheInvalidator) Get(key string) (*CacheEntry, bool) {
	ci.mu.RLock()
	defer ci.mu.RUnlock()

	entry, ok := ci.cache[key]
	if !ok {
		return nil, false
	}

	// Check expiration
	if !entry.ExpiresAt.IsZero() && time.Now().After(entry.ExpiresAt) {
		return nil, false
	}

	return entry, true
}

// InvalidateKey invalidates a specific key
func (ci *CacheInvalidator) InvalidateKey(key string) int {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	count := 0
	if _, ok := ci.cache[key]; ok {
		// Also invalidate dependent keys
		dependents := ci.depIndex[key]
		for _, depKey := range dependents {
			delete(ci.cache, depKey)
			count++
		}
		delete(ci.cache, key)
		delete(ci.depIndex, key)
		count++
	}

	ci.recordEvent(StrategyImmediate, key, count)
	return count
}

// InvalidatePattern invalidates keys matching a pattern
func (ci *CacheInvalidator) InvalidatePattern(pattern string) int {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	regex, err := regexp.Compile(pattern)
	if err != nil {
		// Try simple glob matching
		pattern = strings.ReplaceAll(pattern, "*", ".*")
		regex, _ = regexp.Compile("^" + pattern + "$")
	}

	count := 0
	for key := range ci.cache {
		if regex.MatchString(key) {
			delete(ci.cache, key)
			count++
		}
	}

	ci.recordEvent(StrategyPattern, pattern, count)
	return count
}

// InvalidateTag invalidates all keys with a specific tag
func (ci *CacheInvalidator) InvalidateTag(tag string) int {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	keys := ci.tagIndex[tag]
	count := 0

	for _, key := range keys {
		if _, ok := ci.cache[key]; ok {
			delete(ci.cache, key)
			count++
		}
	}
	delete(ci.tagIndex, tag)

	ci.recordEvent(StrategyTag, tag, count)
	return count
}

// InvalidateAll clears the entire cache
func (ci *CacheInvalidator) InvalidateAll() int {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	count := len(ci.cache)
	ci.cache = make(map[string]*CacheEntry)
	ci.tagIndex = make(map[string][]string)
	ci.depIndex = make(map[string][]string)

	ci.recordEvent(StrategyAll, "*", count)
	return count
}

// InvalidateDeferred schedules invalidation for later
func (ci *CacheInvalidator) InvalidateDeferred(key string, delay time.Duration) {
	ci.mu.Lock()
	ci.eventID++
	event := InvalidationEvent{
		ID:        fmt.Sprintf("evt_%d", ci.eventID),
		Strategy:  StrategyDeferred,
		Target:    key,
		Timestamp: time.Now().Add(delay),
		Status:    "pending",
	}
	ci.pending = append(ci.pending, event)
	ci.mu.Unlock()
}

// processDeferred handles deferred invalidations
func (ci *CacheInvalidator) processDeferred() {
	ticker := time.NewTicker(time.Second)
	for range ticker.C {
		ci.mu.Lock()
		now := time.Now()
		remaining := []InvalidationEvent{}

		for _, event := range ci.pending {
			if now.After(event.Timestamp) {
				// Execute the invalidation
				if _, ok := ci.cache[event.Target]; ok {
					delete(ci.cache, event.Target)
					event.Count = 1
				}
				event.Status = "completed"
				ci.events = append(ci.events, event)
			} else {
				remaining = append(remaining, event)
			}
		}
		ci.pending = remaining
		ci.mu.Unlock()
	}
}

func (ci *CacheInvalidator) recordEvent(strategy InvalidationStrategy, target string, count int) {
	ci.eventID++
	ci.events = append(ci.events, InvalidationEvent{
		ID:        fmt.Sprintf("evt_%d", ci.eventID),
		Strategy:  strategy,
		Target:    target,
		Timestamp: time.Now(),
		Count:     count,
		Status:    "completed",
	})

	// Keep only last 100 events
	if len(ci.events) > 100 {
		ci.events = ci.events[len(ci.events)-100:]
	}
}

// Stats returns cache statistics
func (ci *CacheInvalidator) Stats() map[string]interface{} {
	ci.mu.RLock()
	defer ci.mu.RUnlock()

	totalInvalidated := 0
	for _, e := range ci.events {
		totalInvalidated += e.Count
	}

	return map[string]interface{}{
		"cache_size":         len(ci.cache),
		"tag_count":          len(ci.tagIndex),
		"pending_count":      len(ci.pending),
		"total_invalidated":  totalInvalidated,
		"recent_events":      len(ci.events),
	}
}

// GetEvents returns recent invalidation events
func (ci *CacheInvalidator) GetEvents() []InvalidationEvent {
	ci.mu.RLock()
	defer ci.mu.RUnlock()
	return ci.events
}

// GetAllKeys returns all cache keys
func (ci *CacheInvalidator) GetAllKeys() []string {
	ci.mu.RLock()
	defer ci.mu.RUnlock()

	keys := make([]string, 0, len(ci.cache))
	for k := range ci.cache {
		keys = append(keys, k)
	}
	return keys
}

// GetTags returns all tags
func (ci *CacheInvalidator) GetTags() map[string]int {
	ci.mu.RLock()
	defer ci.mu.RUnlock()

	tags := make(map[string]int)
	for tag, keys := range ci.tagIndex {
		tags[tag] = len(keys)
	}
	return tags
}

// Server handles HTTP requests
type Server struct {
	ci *CacheInvalidator
}

func NewServer(ci *CacheInvalidator) *Server {
	return &Server{ci: ci}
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
		s.handleList(w, r)
	case strings.HasPrefix(path, "/api/cache/") && r.Method == "GET":
		s.handleGet(w, r)
	case path == "/api/invalidate/key" && r.Method == "POST":
		s.handleInvalidateKey(w, r)
	case path == "/api/invalidate/pattern" && r.Method == "POST":
		s.handleInvalidatePattern(w, r)
	case path == "/api/invalidate/tag" && r.Method == "POST":
		s.handleInvalidateTag(w, r)
	case path == "/api/invalidate/all" && r.Method == "POST":
		s.handleInvalidateAll(w, r)
	case path == "/api/invalidate/deferred" && r.Method == "POST":
		s.handleInvalidateDeferred(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "/api/events" && r.Method == "GET":
		s.handleEvents(w, r)
	case path == "/api/tags" && r.Method == "GET":
		s.handleTags(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleSet(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Key          string                 `json:"key"`
		Value        interface{}            `json:"value"`
		Tags         []string               `json:"tags"`
		TTL          int                    `json:"ttl"`
		Dependencies []string               `json:"dependencies"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	entry := &CacheEntry{
		Key:          input.Key,
		Value:        input.Value,
		Tags:         input.Tags,
		Dependencies: input.Dependencies,
	}

	if input.TTL > 0 {
		entry.ExpiresAt = time.Now().Add(time.Duration(input.TTL) * time.Second)
	}

	s.ci.Set(entry)
	json.NewEncoder(w).Encode(entry)
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.ci.GetAllKeys())
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/api/cache/")
	entry, ok := s.ci.Get(key)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Key not found"})
		return
	}
	json.NewEncoder(w).Encode(entry)
}

func (s *Server) handleInvalidateKey(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Key string `json:"key"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	count := s.ci.InvalidateKey(input.Key)
	json.NewEncoder(w).Encode(map[string]interface{}{"invalidated": count})
}

func (s *Server) handleInvalidatePattern(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Pattern string `json:"pattern"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	count := s.ci.InvalidatePattern(input.Pattern)
	json.NewEncoder(w).Encode(map[string]interface{}{"invalidated": count})
}

func (s *Server) handleInvalidateTag(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Tag string `json:"tag"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	count := s.ci.InvalidateTag(input.Tag)
	json.NewEncoder(w).Encode(map[string]interface{}{"invalidated": count})
}

func (s *Server) handleInvalidateAll(w http.ResponseWriter, r *http.Request) {
	count := s.ci.InvalidateAll()
	json.NewEncoder(w).Encode(map[string]interface{}{"invalidated": count})
}

func (s *Server) handleInvalidateDeferred(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Key   string `json:"key"`
		Delay int    `json:"delay"` // seconds
	}
	json.NewDecoder(r.Body).Decode(&input)
	s.ci.InvalidateDeferred(input.Key, time.Duration(input.Delay)*time.Second)
	json.NewEncoder(w).Encode(map[string]string{"status": "scheduled"})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.ci.Stats())
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.ci.GetEvents())
}

func (s *Server) handleTags(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.ci.GetTags())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Cache Invalidator</title>
<style>
body{font-family:Arial;max-width:900px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#e67e22}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#e67e22;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.danger{background:#e74c3c}
.stats{display:grid;grid-template-columns:repeat(5,1fr);gap:10px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:20px;color:#e67e22}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460;font-size:12px}
</style>
</head>
<body>
<h1>🔄 Go Cache Invalidator</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Add Cache Entry</h3>
<input id="key" placeholder="Key"><input id="value" placeholder="Value"><input id="tags" placeholder="Tags (comma)">
<button onclick="addEntry()">Add</button>
</div>
<div class="card">
<h3>❌ Invalidate</h3>
<input id="target" placeholder="Key/Pattern/Tag">
<button onclick="invalidate('key')">By Key</button>
<button onclick="invalidate('pattern')">By Pattern</button>
<button onclick="invalidate('tag')">By Tag</button>
<button class="danger" onclick="invalidateAll()">All</button>
</div>
<div class="card">
<h3>📋 Cache Keys</h3>
<div id="keys"></div>
</div>
<div class="card">
<h3>📊 Events</h3>
<table id="events"><tr><th>ID</th><th>Strategy</th><th>Target</th><th>Count</th></tr></table>
</div>
<script>
async function loadStats(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.cache_size+'</h3>Cached</div>'+
        '<div class="stat"><h3>'+stats.tag_count+'</h3>Tags</div>'+
        '<div class="stat"><h3>'+stats.pending_count+'</h3>Pending</div>'+
        '<div class="stat"><h3>'+stats.total_invalidated+'</h3>Invalidated</div>'+
        '<div class="stat"><h3>'+stats.recent_events+'</h3>Events</div>';
    const keys=await(await fetch('/api/cache')).json();
    document.getElementById('keys').innerHTML=(keys||[]).map(k=>'<span style="background:#0f3460;padding:5px 10px;margin:3px;border-radius:5px;display:inline-block">'+k+'</span>').join('');
    const events=await(await fetch('/api/events')).json();
    document.getElementById('events').innerHTML='<tr><th>ID</th><th>Strategy</th><th>Target</th><th>Count</th></tr>'+
        (events||[]).slice(-10).reverse().map(e=>'<tr><td>'+e.id+'</td><td>'+e.strategy+'</td><td>'+e.target+'</td><td>'+e.count+'</td></tr>').join('');
}
async function addEntry(){
    await fetch('/api/cache',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        key:document.getElementById('key').value,
        value:document.getElementById('value').value,
        tags:document.getElementById('tags').value.split(',').filter(t=>t.trim())
    })});loadStats();
}
async function invalidate(type){
    await fetch('/api/invalidate/'+type,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        key:document.getElementById('target').value,
        pattern:document.getElementById('target').value,
        tag:document.getElementById('target').value
    })});loadStats();
}
async function invalidateAll(){if(confirm('Invalidate all?')){await fetch('/api/invalidate/all',{method:'POST'});loadStats();}}
loadStats();setInterval(loadStats,3000);
</script>
</body>
</html>`)
}

func main() {
	ci := NewCacheInvalidator()

	// Add demo data
	ci.Set(&CacheEntry{Key: "user:1", Value: "John Doe", Tags: []string{"users", "profile"}})
	ci.Set(&CacheEntry{Key: "user:2", Value: "Jane Smith", Tags: []string{"users", "profile"}})
	ci.Set(&CacheEntry{Key: "product:1", Value: "Widget", Tags: []string{"products", "catalog"}})
	ci.Set(&CacheEntry{Key: "product:2", Value: "Gadget", Tags: []string{"products", "catalog"}})
	ci.Set(&CacheEntry{Key: "order:1", Value: "Order #1", Tags: []string{"orders"}, Dependencies: []string{"user:1", "product:1"}})

	server := NewServer(ci)

	addr := ":8080"
	fmt.Println("🔄 Go Cache Invalidator")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Invalidation Strategies:")
	fmt.Println("   POST /api/invalidate/key     - By key")
	fmt.Println("   POST /api/invalidate/pattern - By pattern")
	fmt.Println("   POST /api/invalidate/tag     - By tag")
	fmt.Println("   POST /api/invalidate/all     - Clear all")
	fmt.Println("   POST /api/invalidate/deferred - Scheduled")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
