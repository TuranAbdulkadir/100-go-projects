package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// CacheItem represents a cached item
type CacheItem struct {
	Value      interface{} `json:"value"`
	Expiration time.Time   `json:"expiration"`
	CreatedAt  time.Time   `json:"created_at"`
	Hits       int64       `json:"hits"`
}

// Cache is an in-memory cache with TTL support
type Cache struct {
	items       map[string]*CacheItem
	mu          sync.RWMutex
	defaultTTL  time.Duration
	maxItems    int
	stats       CacheStats
}

// CacheStats holds cache statistics
type CacheStats struct {
	Hits       int64 `json:"hits"`
	Misses     int64 `json:"misses"`
	Sets       int64 `json:"sets"`
	Deletes    int64 `json:"deletes"`
	Expirations int64 `json:"expirations"`
	ItemCount  int   `json:"item_count"`
	MemorySize int64 `json:"memory_size_bytes"`
}

// NewCache creates a new cache
func NewCache(defaultTTL time.Duration, maxItems int) *Cache {
	c := &Cache{
		items:      make(map[string]*CacheItem),
		defaultTTL: defaultTTL,
		maxItems:   maxItems,
	}

	// Start cleanup goroutine
	go c.cleanupLoop()

	return c
}

// Set stores a value with optional TTL
func (c *Cache) Set(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ttl == 0 {
		ttl = c.defaultTTL
	}

	// Evict if at capacity
	if len(c.items) >= c.maxItems {
		c.evictOldest()
	}

	c.items[key] = &CacheItem{
		Value:      value,
		Expiration: time.Now().Add(ttl),
		CreatedAt:  time.Now(),
		Hits:       0,
	}
	c.stats.Sets++
}

// Get retrieves a value
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	item, exists := c.items[key]
	c.mu.RUnlock()

	if !exists {
		c.mu.Lock()
		c.stats.Misses++
		c.mu.Unlock()
		return nil, false
	}

	// Check expiration
	if time.Now().After(item.Expiration) {
		c.Delete(key)
		c.mu.Lock()
		c.stats.Misses++
		c.stats.Expirations++
		c.mu.Unlock()
		return nil, false
	}

	c.mu.Lock()
	item.Hits++
	c.stats.Hits++
	c.mu.Unlock()

	return item.Value, true
}

// GetOrSet gets a value or sets it using the provided function
func (c *Cache) GetOrSet(key string, fn func() interface{}, ttl time.Duration) interface{} {
	if val, ok := c.Get(key); ok {
		return val
	}

	value := fn()
	c.Set(key, value, ttl)
	return value
}

// Delete removes a key
func (c *Cache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.items[key]; exists {
		delete(c.items, key)
		c.stats.Deletes++
		return true
	}
	return false
}

// Exists checks if a key exists
func (c *Cache) Exists(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return false
	}
	return time.Now().Before(item.Expiration)
}

// Keys returns all keys matching a pattern
func (c *Cache) Keys(pattern string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	keys := []string{}
	for key := range c.items {
		if pattern == "*" || strings.Contains(key, strings.Trim(pattern, "*")) {
			keys = append(keys, key)
		}
	}
	return keys
}

// Clear removes all items
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]*CacheItem)
}

// TTL returns remaining TTL for a key
func (c *Cache) TTL(key string) time.Duration {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return -1
	}

	remaining := time.Until(item.Expiration)
	if remaining < 0 {
		return -1
	}
	return remaining
}

// Expire sets a new expiration for a key
func (c *Cache) Expire(key string, ttl time.Duration) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, exists := c.items[key]
	if !exists {
		return false
	}
	item.Expiration = time.Now().Add(ttl)
	return true
}

// Incr increments a numeric value
func (c *Cache) Incr(key string) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, exists := c.items[key]
	if !exists {
		c.items[key] = &CacheItem{
			Value:      int64(1),
			Expiration: time.Now().Add(c.defaultTTL),
			CreatedAt:  time.Now(),
		}
		return 1, nil
	}

	switch v := item.Value.(type) {
	case int64:
		item.Value = v + 1
		return v + 1, nil
	case int:
		item.Value = int64(v + 1)
		return int64(v + 1), nil
	case float64:
		item.Value = int64(v + 1)
		return int64(v + 1), nil
	default:
		return 0, fmt.Errorf("value is not a number")
	}
}

// Stats returns cache statistics
func (c *Cache) Stats() CacheStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	stats := c.stats
	stats.ItemCount = len(c.items)
	return stats
}

// evictOldest removes the oldest item (LRU)
func (c *Cache) evictOldest() {
	var oldestKey string
	var oldestTime time.Time = time.Now()

	for key, item := range c.items {
		if item.CreatedAt.Before(oldestTime) {
			oldestTime = item.CreatedAt
			oldestKey = key
		}
	}

	if oldestKey != "" {
		delete(c.items, oldestKey)
	}
}

// cleanupLoop periodically removes expired items
func (c *Cache) cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, item := range c.items {
			if now.After(item.Expiration) {
				delete(c.items, key)
				c.stats.Expirations++
			}
		}
		c.mu.Unlock()
	}
}

// Server handles HTTP requests
type Server struct {
	cache *Cache
}

func NewServer(cache *Cache) *Server {
	return &Server{cache: cache}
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
	case path == "/api/cache" && r.Method == "POST":
		s.handleSet(w, r)
	case strings.HasPrefix(path, "/api/cache/") && r.Method == "GET":
		s.handleGet(w, r)
	case strings.HasPrefix(path, "/api/cache/") && r.Method == "DELETE":
		s.handleDelete(w, r)
	case path == "/api/keys" && r.Method == "GET":
		s.handleKeys(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "/api/flush" && r.Method == "POST":
		s.handleFlush(w, r)
	case path == "/api/incr" && r.Method == "POST":
		s.handleIncr(w, r)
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

	ttl := time.Duration(input.TTL) * time.Second
	s.cache.Set(input.Key, input.Value, ttl)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"key":     input.Key,
		"ttl":     s.cache.TTL(input.Key).Seconds(),
	})
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/api/cache/")

	value, exists := s.cache.Get(key)
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Key not found"})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"key":   key,
		"value": value,
		"ttl":   s.cache.TTL(key).Seconds(),
	})
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/api/cache/")

	if s.cache.Delete(key) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Key not found"})
	}
}

func (s *Server) handleKeys(w http.ResponseWriter, r *http.Request) {
	pattern := r.URL.Query().Get("pattern")
	if pattern == "" {
		pattern = "*"
	}
	json.NewEncoder(w).Encode(s.cache.Keys(pattern))
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.cache.Stats())
}

func (s *Server) handleFlush(w http.ResponseWriter, r *http.Request) {
	s.cache.Clear()
	json.NewEncoder(w).Encode(map[string]string{"message": "Cache cleared"})
}

func (s *Server) handleIncr(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Key string `json:"key"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	value, err := s.cache.Incr(input.Key)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"key":   input.Key,
		"value": value,
	})
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Go Redis Cache</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 900px; margin: 50px auto; padding: 20px; background: #1a1a2e; color: #eee; }
        h1 { color: #e94560; }
        .card { background: #16213e; padding: 20px; border-radius: 10px; margin: 15px 0; }
        input { padding: 10px; margin: 5px; background: #0f3460; border: none; color: white; border-radius: 5px; width: 200px; }
        button { padding: 10px 20px; background: #e94560; color: white; border: none; border-radius: 5px; cursor: pointer; margin: 5px; }
        button:hover { background: #c73e54; }
        .stats { display: grid; grid-template-columns: repeat(3, 1fr); gap: 15px; }
        .stat { background: #0f3460; padding: 15px; border-radius: 8px; text-align: center; }
        .stat h3 { margin: 0; font-size: 28px; color: #e94560; }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 10px; text-align: left; border-bottom: 1px solid #0f3460; }
        #result { background: #0f3460; padding: 15px; border-radius: 8px; margin-top: 15px; white-space: pre-wrap; }
    </style>
</head>
<body>
    <h1>🔴 Go Redis Cache</h1>
    
    <div class="card">
        <h3>📊 Statistics</h3>
        <div class="stats" id="stats"></div>
    </div>
    
    <div class="card">
        <h3>➕ Set Value</h3>
        <input id="setKey" placeholder="Key">
        <input id="setValue" placeholder="Value">
        <input id="setTTL" placeholder="TTL (seconds)" type="number" value="3600">
        <button onclick="setValue()">SET</button>
    </div>
    
    <div class="card">
        <h3>🔍 Get Value</h3>
        <input id="getKey" placeholder="Key">
        <button onclick="getValue()">GET</button>
        <button onclick="deleteValue()">DELETE</button>
        <div id="result"></div>
    </div>
    
    <div class="card">
        <h3>📋 All Keys</h3>
        <button onclick="loadKeys()">Refresh Keys</button>
        <button onclick="flushCache()">Flush All</button>
        <table id="keys"><tr><th>Key</th><th>Actions</th></tr></table>
    </div>
    
    <script>
    async function setValue() {
        const key = document.getElementById('setKey').value;
        const value = document.getElementById('setValue').value;
        const ttl = parseInt(document.getElementById('setTTL').value) || 3600;
        
        let parsedValue;
        try { parsedValue = JSON.parse(value); } catch { parsedValue = value; }
        
        await fetch('/api/cache', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({key, value: parsedValue, ttl})
        });
        loadKeys();
        loadStats();
    }
    
    async function getValue() {
        const key = document.getElementById('getKey').value;
        const res = await fetch('/api/cache/' + encodeURIComponent(key));
        const data = await res.json();
        document.getElementById('result').textContent = JSON.stringify(data, null, 2);
        loadStats();
    }
    
    async function deleteValue() {
        const key = document.getElementById('getKey').value;
        await fetch('/api/cache/' + encodeURIComponent(key), {method: 'DELETE'});
        loadKeys();
        loadStats();
    }
    
    async function loadKeys() {
        const keys = await (await fetch('/api/keys')).json();
        document.getElementById('keys').innerHTML = '<tr><th>Key</th><th>Actions</th></tr>' +
            keys.map(k => '<tr><td>' + k + '</td><td><button onclick="document.getElementById(\'getKey\').value=\'' + k + '\';getValue()">Get</button></td></tr>').join('');
    }
    
    async function loadStats() {
        const stats = await (await fetch('/api/stats')).json();
        const hitRate = stats.hits + stats.misses > 0 ? ((stats.hits / (stats.hits + stats.misses)) * 100).toFixed(1) : 0;
        document.getElementById('stats').innerHTML = 
            '<div class="stat"><h3>' + stats.item_count + '</h3>Items</div>' +
            '<div class="stat"><h3>' + stats.hits + '</h3>Hits</div>' +
            '<div class="stat"><h3>' + stats.misses + '</h3>Misses</div>' +
            '<div class="stat"><h3>' + hitRate + '%</h3>Hit Rate</div>' +
            '<div class="stat"><h3>' + stats.sets + '</h3>Sets</div>' +
            '<div class="stat"><h3>' + stats.expirations + '</h3>Expirations</div>';
    }
    
    async function flushCache() {
        if (confirm('Flush all cache?')) {
            await fetch('/api/flush', {method: 'POST'});
            loadKeys();
            loadStats();
        }
    }
    
    loadKeys();
    loadStats();
    setInterval(loadStats, 5000);
    </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func main() {
	cache := NewCache(time.Hour, 10000)
	server := NewServer(cache)

	// Add some demo data
	cache.Set("greeting", "Hello, World!", time.Hour)
	cache.Set("counter", int64(0), time.Hour)
	cache.Set("user:1", map[string]interface{}{"name": "John", "email": "john@example.com"}, time.Hour)

	addr := ":8080"
	fmt.Println("🔴 Go Redis Cache")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST   /api/cache        - Set value")
	fmt.Println("   GET    /api/cache/:key   - Get value")
	fmt.Println("   DELETE /api/cache/:key   - Delete value")
	fmt.Println("   GET    /api/keys         - List keys")
	fmt.Println("   GET    /api/stats        - Statistics")
	fmt.Println("   POST   /api/flush        - Clear cache")
	fmt.Println("   POST   /api/incr         - Increment")
	fmt.Println()
	fmt.Println("🖥️  Dashboard: http://localhost:8080")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
