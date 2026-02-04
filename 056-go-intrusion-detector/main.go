package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ThreatLevel represents threat severity
type ThreatLevel string

const (
	ThreatLow      ThreatLevel = "low"
	ThreatMedium   ThreatLevel = "medium"
	ThreatHigh     ThreatLevel = "high"
	ThreatCritical ThreatLevel = "critical"
)

// EventType represents security event types
type EventType string

const (
	EventBruteForce   EventType = "brute_force"
	EventSQLInjection EventType = "sql_injection"
	EventXSS          EventType = "xss"
	EventPortScan     EventType = "port_scan"
	EventDDoS         EventType = "ddos"
	EventMalware      EventType = "malware"
	EventUnauthorized EventType = "unauthorized_access"
	EventDataExfil    EventType = "data_exfiltration"
)

// SecurityEvent represents a detected security event
type SecurityEvent struct {
	ID          string      `json:"id"`
	Type        EventType   `json:"type"`
	ThreatLevel ThreatLevel `json:"threat_level"`
	SourceIP    string      `json:"source_ip"`
	TargetIP    string      `json:"target_ip,omitempty"`
	Port        int         `json:"port,omitempty"`
	Description string      `json:"description"`
	Payload     string      `json:"payload,omitempty"`
	Timestamp   time.Time   `json:"timestamp"`
	Blocked     bool        `json:"blocked"`
}

// Rule represents an IDS rule
type Rule struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Type        EventType   `json:"type"`
	Pattern     string      `json:"pattern"`
	ThreatLevel ThreatLevel `json:"threat_level"`
	Enabled     bool        `json:"enabled"`
	Actions     []string    `json:"actions"` // log, alert, block
	regex       *regexp.Regexp
}

// IPBlacklist represents blocked IPs
type IPBlacklist struct {
	IP        string    `json:"ip"`
	Reason    string    `json:"reason"`
	BlockedAt time.Time `json:"blocked_at"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
}

// IntrusionDetector detects security threats
type IntrusionDetector struct {
	events     []*SecurityEvent
	rules      map[string]*Rule
	blacklist  map[string]*IPBlacklist
	ipAttempts map[string][]time.Time // IP -> login attempt times
	mu         sync.RWMutex
	eventID    int
	ruleID     int
}

// NewIntrusionDetector creates a new intrusion detector
func NewIntrusionDetector() *IntrusionDetector {
	id := &IntrusionDetector{
		events:     []*SecurityEvent{},
		rules:      make(map[string]*Rule),
		blacklist:  make(map[string]*IPBlacklist),
		ipAttempts: make(map[string][]time.Time),
	}

	// Add default rules
	id.addDefaultRules()

	// Start background threat simulation
	go id.simulateThreats()

	return id
}

// addDefaultRules adds default detection rules
func (id *IntrusionDetector) addDefaultRules() {
	rules := []*Rule{
		{Name: "SQL Injection", Type: EventSQLInjection, Pattern: `(?i)(union|select|insert|delete|update|drop|create).*(\s|'|")`, ThreatLevel: ThreatHigh, Actions: []string{"log", "alert", "block"}},
		{Name: "XSS Attack", Type: EventXSS, Pattern: `(?i)<script|javascript:|on\w+\s*=`, ThreatLevel: ThreatMedium, Actions: []string{"log", "alert"}},
		{Name: "Path Traversal", Type: EventUnauthorized, Pattern: `\.\.\/|\.\.\\`, ThreatLevel: ThreatHigh, Actions: []string{"log", "alert", "block"}},
		{Name: "Command Injection", Type: EventUnauthorized, Pattern: `(?i)(;|\||&&)\s*(ls|cat|rm|wget|curl)`, ThreatLevel: ThreatCritical, Actions: []string{"log", "alert", "block"}},
	}

	for _, r := range rules {
		id.AddRule(r)
	}
}

// AddRule adds a detection rule
func (id *IntrusionDetector) AddRule(rule *Rule) *Rule {
	id.mu.Lock()
	defer id.mu.Unlock()

	id.ruleID++
	rule.ID = fmt.Sprintf("rule_%d", id.ruleID)
	rule.Enabled = true

	if rule.Pattern != "" {
		rule.regex, _ = regexp.Compile(rule.Pattern)
	}

	id.rules[rule.ID] = rule
	return rule
}

// AnalyzeRequest analyzes a request for threats
func (id *IntrusionDetector) AnalyzeRequest(sourceIP, path, body string) []*SecurityEvent {
	id.mu.Lock()
	defer id.mu.Unlock()

	events := []*SecurityEvent{}

	// Check if IP is blacklisted
	if _, blocked := id.blacklist[sourceIP]; blocked {
		id.eventID++
		event := &SecurityEvent{
			ID:          fmt.Sprintf("event_%d", id.eventID),
			Type:        EventUnauthorized,
			ThreatLevel: ThreatHigh,
			SourceIP:    sourceIP,
			Description: "Request from blacklisted IP",
			Timestamp:   time.Now(),
			Blocked:     true,
		}
		id.events = append(id.events, event)
		return []*SecurityEvent{event}
	}

	// Check against rules
	content := path + " " + body
	for _, rule := range id.rules {
		if !rule.Enabled || rule.regex == nil {
			continue
		}

		if rule.regex.MatchString(content) {
			id.eventID++
			event := &SecurityEvent{
				ID:          fmt.Sprintf("event_%d", id.eventID),
				Type:        rule.Type,
				ThreatLevel: rule.ThreatLevel,
				SourceIP:    sourceIP,
				Description: fmt.Sprintf("Rule matched: %s", rule.Name),
				Payload:     content[:min(100, len(content))],
				Timestamp:   time.Now(),
				Blocked:     contains(rule.Actions, "block"),
			}

			id.events = append(id.events, event)
			events = append(events, event)

			// Auto-block on critical threats
			if rule.ThreatLevel == ThreatCritical && contains(rule.Actions, "block") {
				id.blacklist[sourceIP] = &IPBlacklist{
					IP:        sourceIP,
					Reason:    rule.Name,
					BlockedAt: time.Now(),
					ExpiresAt: time.Now().Add(24 * time.Hour),
				}
			}
		}
	}

	return events
}

// RecordLoginAttempt records a login attempt for brute force detection
func (id *IntrusionDetector) RecordLoginAttempt(ip string, success bool) *SecurityEvent {
	id.mu.Lock()
	defer id.mu.Unlock()

	now := time.Now()

	// Clean old attempts
	cutoff := now.Add(-5 * time.Minute)
	attempts := []time.Time{}
	for _, t := range id.ipAttempts[ip] {
		if t.After(cutoff) {
			attempts = append(attempts, t)
		}
	}

	if !success {
		attempts = append(attempts, now)
	}
	id.ipAttempts[ip] = attempts

	// Check for brute force (more than 5 attempts in 5 minutes)
	if len(attempts) >= 5 && !success {
		id.eventID++
		event := &SecurityEvent{
			ID:          fmt.Sprintf("event_%d", id.eventID),
			Type:        EventBruteForce,
			ThreatLevel: ThreatHigh,
			SourceIP:    ip,
			Description: fmt.Sprintf("Brute force detected: %d failed attempts", len(attempts)),
			Timestamp:   now,
			Blocked:     true,
		}

		id.events = append(id.events, event)

		// Block IP
		id.blacklist[ip] = &IPBlacklist{
			IP:        ip,
			Reason:    "Brute force attack",
			BlockedAt: now,
			ExpiresAt: now.Add(1 * time.Hour),
		}

		return event
	}

	return nil
}

// simulateThreats generates sample threat events
func (id *IntrusionDetector) simulateThreats() {
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		if rand.Float32() < 0.3 { // 30% chance
			id.mu.Lock()
			id.eventID++

			types := []EventType{EventPortScan, EventDDoS, EventMalware, EventDataExfil}
			selectedType := types[rand.Intn(len(types))]

			levels := []ThreatLevel{ThreatLow, ThreatMedium, ThreatHigh}
			selectedLevel := levels[rand.Intn(len(levels))]

			event := &SecurityEvent{
				ID:          fmt.Sprintf("event_%d", id.eventID),
				Type:        selectedType,
				ThreatLevel: selectedLevel,
				SourceIP:    fmt.Sprintf("%d.%d.%d.%d", rand.Intn(256), rand.Intn(256), rand.Intn(256), rand.Intn(256)),
				Description: fmt.Sprintf("Simulated %s attack detected", selectedType),
				Timestamp:   time.Now(),
				Blocked:     selectedLevel == ThreatHigh,
			}

			id.events = append(id.events, event)
			id.mu.Unlock()
		}
	}
}

// GetEvents returns recent events
func (id *IntrusionDetector) GetEvents(limit int) []*SecurityEvent {
	id.mu.RLock()
	defer id.mu.RUnlock()

	if limit > len(id.events) {
		limit = len(id.events)
	}

	// Return most recent events
	result := make([]*SecurityEvent, limit)
	for i := 0; i < limit; i++ {
		result[i] = id.events[len(id.events)-limit+i]
	}
	return result
}

// GetBlacklist returns blacklisted IPs
func (id *IntrusionDetector) GetBlacklist() []*IPBlacklist {
	id.mu.RLock()
	defer id.mu.RUnlock()

	result := make([]*IPBlacklist, 0, len(id.blacklist))
	for _, b := range id.blacklist {
		result = append(result, b)
	}
	return result
}

// GetStats returns IDS statistics
func (id *IntrusionDetector) GetStats() map[string]interface{} {
	id.mu.RLock()
	defer id.mu.RUnlock()

	blocked := 0
	byLevel := map[ThreatLevel]int{}

	for _, e := range id.events {
		if e.Blocked {
			blocked++
		}
		byLevel[e.ThreatLevel]++
	}

	return map[string]interface{}{
		"total_events":   len(id.events),
		"blocked":        blocked,
		"blacklisted":    len(id.blacklist),
		"active_rules":   len(id.rules),
		"critical":       byLevel[ThreatCritical],
		"high":           byLevel[ThreatHigh],
		"medium":         byLevel[ThreatMedium],
		"low":            byLevel[ThreatLow],
	}
}

func contains(arr []string, s string) bool {
	for _, v := range arr {
		if v == s {
			return true
		}
	}
	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Server handles HTTP requests
type Server struct {
	detector *IntrusionDetector
}

func NewServer(detector *IntrusionDetector) *Server {
	return &Server{detector: detector}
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
	case path == "/api/events" && r.Method == "GET":
		s.handleGetEvents(w, r)
	case path == "/api/analyze" && r.Method == "POST":
		s.handleAnalyze(w, r)
	case path == "/api/blacklist" && r.Method == "GET":
		s.handleGetBlacklist(w, r)
	case path == "/api/rules" && r.Method == "GET":
		s.handleGetRules(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleGetStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleGetEvents(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.detector.GetEvents(50))
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	var input struct {
		SourceIP string `json:"source_ip"`
		Path     string `json:"path"`
		Body     string `json:"body"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	events := s.detector.AnalyzeRequest(input.SourceIP, input.Path, input.Body)
	json.NewEncoder(w).Encode(events)
}

func (s *Server) handleGetBlacklist(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.detector.GetBlacklist())
}

func (s *Server) handleGetRules(w http.ResponseWriter, r *http.Request) {
	s.detector.mu.RLock()
	defer s.detector.mu.RUnlock()

	rules := make([]*Rule, 0, len(s.detector.rules))
	for _, r := range s.detector.rules {
		rules = append(rules, r)
	}
	json.NewEncoder(w).Encode(rules)
}

func (s *Server) handleGetStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.detector.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Intrusion Detector</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#ff5722}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#ff5722}
.event{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0;font-size:13px}
.critical{border-left:4px solid #9b59b6}.high{border-left:4px solid #e74c3c}.medium{border-left:4px solid #f39c12}.low{border-left:4px solid #3498db}
.badge{display:inline-block;padding:2px 8px;border-radius:3px;font-size:11px;margin-left:5px;background:#0f3460}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px;width:200px}
button{padding:10px 20px;background:#ff5722;color:white;border:none;border-radius:5px;cursor:pointer}
</style>
</head>
<body>
<h1>🛡️ Go Intrusion Detector</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>🔍 Test Analysis</h3>
<input id="testPath" placeholder="Path" value="/api/users?id=1' OR '1'='1">
<button onclick="testAnalyze()">Analyze</button>
</div>
<div class="card">
<h3>📋 Recent Events</h3>
<div id="events"></div>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_events+'</h3>Events</div>'+
        '<div class="stat"><h3>'+stats.blocked+'</h3>Blocked</div>'+
        '<div class="stat"><h3>'+stats.blacklisted+'</h3>Blacklisted</div>'+
        '<div class="stat"><h3>'+stats.critical+'</h3>Critical</div>';
    const events=await(await fetch('/api/events')).json();
    document.getElementById('events').innerHTML=(events||[]).slice().reverse().slice(0,20).map(e=>
        '<div class="event '+e.threat_level+'"><strong>'+e.type+'</strong><span class="badge">'+e.threat_level+'</span> '+e.description+' <small style="float:right">'+e.source_ip+' | '+new Date(e.timestamp).toLocaleTimeString()+'</small></div>'
    ).join('')||'<p>No events</p>';
}
async function testAnalyze(){
    const res=await(await fetch('/api/analyze',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        source_ip:'192.168.1.100',path:document.getElementById('testPath').value,body:''})})).json();
    loadData();
}
loadData();setInterval(loadData,5000);
</script>
</body>
</html>`)
}

func main() {
	detector := NewIntrusionDetector()
	server := NewServer(detector)

	addr := ":8080"
	fmt.Println("🛡️ Go Intrusion Detector")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/events    - Recent events")
	fmt.Println("   POST /api/analyze   - Analyze request")
	fmt.Println("   GET  /api/blacklist - Blocked IPs")
	fmt.Println("   GET  /api/rules     - Active rules")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
