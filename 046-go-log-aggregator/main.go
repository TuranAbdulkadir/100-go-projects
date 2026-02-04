package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// LogLevel represents log severity
type LogLevel string

const (
	LevelDebug   LogLevel = "debug"
	LevelInfo    LogLevel = "info"
	LevelWarning LogLevel = "warning"
	LevelError   LogLevel = "error"
	LevelFatal   LogLevel = "fatal"
)

// LogEntry represents a single log entry
type LogEntry struct {
	ID        string            `json:"id"`
	Timestamp time.Time         `json:"timestamp"`
	Level     LogLevel          `json:"level"`
	Message   string            `json:"message"`
	Source    string            `json:"source"` // application/service name
	Host      string            `json:"host"`
	Fields    map[string]string `json:"fields,omitempty"`
}

// Stream represents a log stream
type Stream struct {
	Name      string    `json:"name"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
	LogCount  int       `json:"log_count"`
}

// LogAggregator aggregates logs from multiple sources
type LogAggregator struct {
	logs      []*LogEntry
	streams   map[string]*Stream
	retention time.Duration
	maxLogs   int
	mu        sync.RWMutex
	logID     int64
}

// NewLogAggregator creates a new log aggregator
func NewLogAggregator(retention time.Duration, maxLogs int) *LogAggregator {
	la := &LogAggregator{
		logs:      []*LogEntry{},
		streams:   make(map[string]*Stream),
		retention: retention,
		maxLogs:   maxLogs,
	}

	// Start cleanup goroutine
	go la.cleanup()

	// Start demo log generator
	go la.generateDemoLogs()

	return la
}

// Ingest ingests a log entry
func (la *LogAggregator) Ingest(entry *LogEntry) {
	la.mu.Lock()
	defer la.mu.Unlock()

	la.logID++
	entry.ID = fmt.Sprintf("log_%d", la.logID)

	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}

	la.logs = append(la.logs, entry)

	// Update stream
	streamKey := entry.Source
	stream, ok := la.streams[streamKey]
	if !ok {
		stream = &Stream{
			Name:      streamKey,
			Source:    entry.Source,
			CreatedAt: time.Now(),
		}
		la.streams[streamKey] = stream
	}
	stream.LogCount++

	// Enforce max logs
	if len(la.logs) > la.maxLogs {
		la.logs = la.logs[len(la.logs)-la.maxLogs:]
	}
}

// Search searches logs with filters
func (la *LogAggregator) Search(query string, level LogLevel, source string, start, end time.Time, limit int) []*LogEntry {
	la.mu.RLock()
	defer la.mu.RUnlock()

	result := []*LogEntry{}

	var regex *regexp.Regexp
	if query != "" {
		regex, _ = regexp.Compile("(?i)" + query)
	}

	for i := len(la.logs) - 1; i >= 0 && len(result) < limit; i-- {
		entry := la.logs[i]

		// Filter by level
		if level != "" && entry.Level != level {
			continue
		}

		// Filter by source
		if source != "" && entry.Source != source {
			continue
		}

		// Filter by time range
		if !start.IsZero() && entry.Timestamp.Before(start) {
			continue
		}
		if !end.IsZero() && entry.Timestamp.After(end) {
			continue
		}

		// Filter by query
		if regex != nil && !regex.MatchString(entry.Message) {
			continue
		}

		result = append(result, entry)
	}

	return result
}

// GetStreams returns all log streams
func (la *LogAggregator) GetStreams() []*Stream {
	la.mu.RLock()
	defer la.mu.RUnlock()

	result := make([]*Stream, 0, len(la.streams))
	for _, s := range la.streams {
		result = append(result, s)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].LogCount > result[j].LogCount
	})

	return result
}

// GetTail returns the last N logs
func (la *LogAggregator) GetTail(n int) []*LogEntry {
	la.mu.RLock()
	defer la.mu.RUnlock()

	if n > len(la.logs) {
		n = len(la.logs)
	}

	result := make([]*LogEntry, n)
	copy(result, la.logs[len(la.logs)-n:])

	// Reverse order (newest first)
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return result
}

// GetStats returns aggregator statistics
func (la *LogAggregator) GetStats() map[string]interface{} {
	la.mu.RLock()
	defer la.mu.RUnlock()

	levelCounts := make(map[string]int)
	for _, entry := range la.logs {
		levelCounts[string(entry.Level)]++
	}

	return map[string]interface{}{
		"total_logs":    len(la.logs),
		"total_streams": len(la.streams),
		"max_logs":      la.maxLogs,
		"retention":     la.retention.String(),
		"level_counts":  levelCounts,
	}
}

// cleanup removes old logs
func (la *LogAggregator) cleanup() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		la.mu.Lock()
		cutoff := time.Now().Add(-la.retention)

		filtered := []*LogEntry{}
		for _, entry := range la.logs {
			if entry.Timestamp.After(cutoff) {
				filtered = append(filtered, entry)
			}
		}
		la.logs = filtered
		la.mu.Unlock()
	}
}

// generateDemoLogs generates demo log entries
func (la *LogAggregator) generateDemoLogs() {
	sources := []string{"web-server", "api-service", "database", "cache", "worker"}
	levels := []LogLevel{LevelDebug, LevelInfo, LevelInfo, LevelInfo, LevelWarning, LevelError}
	messages := []string{
		"Request received",
		"Processing started",
		"Database query executed",
		"Cache hit",
		"Cache miss",
		"Request completed",
		"Connection established",
		"Health check passed",
		"Slow query detected",
		"Error processing request",
	}

	ticker := time.NewTicker(2 * time.Second)
	for range ticker.C {
		source := sources[la.logID%int64(len(sources))]
		level := levels[la.logID%int64(len(levels))]
		message := messages[la.logID%int64(len(messages))]

		la.Ingest(&LogEntry{
			Level:   level,
			Message: message,
			Source:  source,
			Host:    "server-1",
			Fields: map[string]string{
				"request_id": fmt.Sprintf("req_%d", la.logID),
			},
		})
	}
}

// Server handles HTTP requests
type Server struct {
	aggregator *LogAggregator
}

func NewServer(aggregator *LogAggregator) *Server {
	return &Server{aggregator: aggregator}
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
	case path == "/api/logs" && r.Method == "POST":
		s.handleIngest(w, r)
	case path == "/api/logs" && r.Method == "GET":
		s.handleSearch(w, r)
	case path == "/api/tail" && r.Method == "GET":
		s.handleTail(w, r)
	case path == "/api/streams" && r.Method == "GET":
		s.handleStreams(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleIngest(w http.ResponseWriter, r *http.Request) {
	var entry LogEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	s.aggregator.Ingest(&entry)
	json.NewEncoder(w).Encode(map[string]string{"message": "OK", "id": entry.ID})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	level := LogLevel(r.URL.Query().Get("level"))
	source := r.URL.Query().Get("source")
	limit := 100

	result := s.aggregator.Search(query, level, source, time.Time{}, time.Time{}, limit)
	json.NewEncoder(w).Encode(result)
}

func (s *Server) handleTail(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.aggregator.GetTail(50))
}

func (s *Server) handleStreams(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.aggregator.GetStreams())
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.aggregator.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Log Aggregator</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#17a2b8}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#17a2b8;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#17a2b8}
.log{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0;font-size:12px;font-family:monospace}
.debug{border-left:3px solid #6c757d}.info{border-left:3px solid #17a2b8}.warning{border-left:3px solid #ffc107}.error{border-left:3px solid #dc3545}.fatal{border-left:3px solid #e74c3c}
.level{font-weight:bold;margin-right:10px}.source{color:#95a5a6;margin-right:10px}
</style>
</head>
<body>
<h1>📋 Go Log Aggregator</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>🔍 Search</h3>
<input id="query" placeholder="Search query">
<select id="level"><option value="">All Levels</option><option value="debug">Debug</option><option value="info">Info</option><option value="warning">Warning</option><option value="error">Error</option></select>
<select id="source"><option value="">All Sources</option></select>
<button onclick="search()">Search</button>
</div>
<div class="card">
<h3>📜 Live Logs</h3>
<div id="logs"></div>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_logs+'</h3>Logs</div>'+
        '<div class="stat"><h3>'+stats.total_streams+'</h3>Streams</div>'+
        '<div class="stat"><h3>'+(stats.level_counts?.error||0)+'</h3>Errors</div>'+
        '<div class="stat"><h3>'+(stats.level_counts?.warning||0)+'</h3>Warnings</div>';
    const streams=await(await fetch('/api/streams')).json();
    document.getElementById('source').innerHTML='<option value="">All Sources</option>'+(streams||[]).map(s=>'<option value="'+s.source+'">'+s.source+' ('+s.log_count+')</option>').join('');
    const logs=await(await fetch('/api/tail')).json();
    renderLogs(logs);
}
function renderLogs(logs){
    document.getElementById('logs').innerHTML=(logs||[]).map(l=>
        '<div class="log '+l.level+'"><span class="level">['+l.level.toUpperCase()+']</span><span class="source">'+l.source+'</span>'+l.message+'</div>'
    ).join('')||'<p>No logs</p>';
}
async function search(){
    const q=document.getElementById('query').value;
    const level=document.getElementById('level').value;
    const source=document.getElementById('source').value;
    const logs=await(await fetch('/api/logs?q='+encodeURIComponent(q)+'&level='+level+'&source='+source)).json();
    renderLogs(logs);
}
loadData();setInterval(loadData,3000);
</script>
</body>
</html>`)
}

func main() {
	aggregator := NewLogAggregator(24*time.Hour, 10000)

	server := NewServer(aggregator)

	addr := ":8080"
	fmt.Println("📋 Go Log Aggregator")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/logs    - Ingest log")
	fmt.Println("   GET  /api/logs    - Search logs")
	fmt.Println("   GET  /api/tail    - Latest logs")
	fmt.Println("   GET  /api/streams - List streams")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
