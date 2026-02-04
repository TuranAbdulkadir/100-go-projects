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

// AuditEventType represents audit event types
type AuditEventType string

const (
	EventLogin         AuditEventType = "login"
	EventLogout        AuditEventType = "logout"
	EventCreate        AuditEventType = "create"
	EventRead          AuditEventType = "read"
	EventUpdate        AuditEventType = "update"
	EventDelete        AuditEventType = "delete"
	EventPermission    AuditEventType = "permission_change"
	EventConfiguration AuditEventType = "configuration"
	EventSecurity      AuditEventType = "security"
	EventSystem        AuditEventType = "system"
)

// AuditSeverity represents event severity
type AuditSeverity string

const (
	SeverityInfo     AuditSeverity = "info"
	SeverityWarning  AuditSeverity = "warning"
	SeverityCritical AuditSeverity = "critical"
)

// AuditEvent represents an audit log entry
type AuditEvent struct {
	ID          string                 `json:"id"`
	Timestamp   time.Time              `json:"timestamp"`
	Type        AuditEventType         `json:"type"`
	Severity    AuditSeverity          `json:"severity"`
	Actor       string                 `json:"actor"` // user/system performing action
	ActorIP     string                 `json:"actor_ip,omitempty"`
	Resource    string                 `json:"resource"`
	ResourceID  string                 `json:"resource_id,omitempty"`
	Action      string                 `json:"action"`
	Description string                 `json:"description"`
	OldValue    interface{}            `json:"old_value,omitempty"`
	NewValue    interface{}            `json:"new_value,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Success     bool                   `json:"success"`
	FailReason  string                 `json:"fail_reason,omitempty"`
}

// AuditPolicy defines retention and notification rules
type AuditPolicy struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	RetentionDays   int            `json:"retention_days"`
	EventTypes      []AuditEventType `json:"event_types,omitempty"` // empty = all
	MinSeverity     AuditSeverity  `json:"min_severity"`
	NotifyOnCritical bool          `json:"notify_on_critical"`
	Enabled         bool           `json:"enabled"`
}

// AuditLogger manages audit logs
type AuditLogger struct {
	events   []*AuditEvent
	policies map[string]*AuditPolicy
	mu       sync.RWMutex
	eventID  int
	policyID int
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger() *AuditLogger {
	al := &AuditLogger{
		events:   []*AuditEvent{},
		policies: make(map[string]*AuditPolicy),
	}

	// Add default policy
	al.AddPolicy(&AuditPolicy{
		Name:             "Default Policy",
		RetentionDays:    90,
		MinSeverity:      SeverityInfo,
		NotifyOnCritical: true,
	})

	return al
}

// Log logs an audit event
func (al *AuditLogger) Log(event *AuditEvent) *AuditEvent {
	al.mu.Lock()
	defer al.mu.Unlock()

	al.eventID++
	event.ID = fmt.Sprintf("audit_%d", al.eventID)
	event.Timestamp = time.Now()

	al.events = append(al.events, event)

	// Check for critical events that need notification
	if event.Severity == SeverityCritical {
		go al.notifyCritical(event)
	}

	return event
}

// notifyCritical handles critical event notification
func (al *AuditLogger) notifyCritical(event *AuditEvent) {
	// In production, this would send email/webhook/etc.
	log.Printf("🚨 CRITICAL AUDIT EVENT: %s - %s", event.Type, event.Description)
}

// LogLogin logs a login event
func (al *AuditLogger) LogLogin(actor, actorIP string, success bool, failReason string) *AuditEvent {
	severity := SeverityInfo
	if !success {
		severity = SeverityWarning
	}

	return al.Log(&AuditEvent{
		Type:        EventLogin,
		Severity:    severity,
		Actor:       actor,
		ActorIP:     actorIP,
		Resource:    "authentication",
		Action:      "login",
		Description: fmt.Sprintf("User %s login attempt", actor),
		Success:     success,
		FailReason:  failReason,
	})
}

// LogCRUD logs create/read/update/delete events
func (al *AuditLogger) LogCRUD(eventType AuditEventType, actor, resource, resourceID string, oldValue, newValue interface{}, success bool) *AuditEvent {
	actionMap := map[AuditEventType]string{
		EventCreate: "created",
		EventRead:   "accessed",
		EventUpdate: "updated",
		EventDelete: "deleted",
	}

	return al.Log(&AuditEvent{
		Type:        eventType,
		Severity:    SeverityInfo,
		Actor:       actor,
		Resource:    resource,
		ResourceID:  resourceID,
		Action:      string(eventType),
		Description: fmt.Sprintf("%s %s %s", actor, actionMap[eventType], resource),
		OldValue:    oldValue,
		NewValue:    newValue,
		Success:     success,
	})
}

// LogSecurityEvent logs security-related events
func (al *AuditLogger) LogSecurityEvent(actor, actorIP, action, description string, severity AuditSeverity) *AuditEvent {
	return al.Log(&AuditEvent{
		Type:        EventSecurity,
		Severity:    severity,
		Actor:       actor,
		ActorIP:     actorIP,
		Resource:    "security",
		Action:      action,
		Description: description,
		Success:     true,
	})
}

// AddPolicy adds an audit policy
func (al *AuditLogger) AddPolicy(policy *AuditPolicy) *AuditPolicy {
	al.mu.Lock()
	defer al.mu.Unlock()

	al.policyID++
	policy.ID = fmt.Sprintf("policy_%d", al.policyID)
	policy.Enabled = true
	al.policies[policy.ID] = policy
	return policy
}

// Search searches audit events
func (al *AuditLogger) Search(actor, resource, eventType string, from, to time.Time, limit int) []*AuditEvent {
	al.mu.RLock()
	defer al.mu.RUnlock()

	result := []*AuditEvent{}

	for i := len(al.events) - 1; i >= 0 && len(result) < limit; i-- {
		e := al.events[i]

		// Filter by time
		if !from.IsZero() && e.Timestamp.Before(from) {
			continue
		}
		if !to.IsZero() && e.Timestamp.After(to) {
			continue
		}

		// Filter by actor
		if actor != "" && !strings.Contains(strings.ToLower(e.Actor), strings.ToLower(actor)) {
			continue
		}

		// Filter by resource
		if resource != "" && !strings.Contains(strings.ToLower(e.Resource), strings.ToLower(resource)) {
			continue
		}

		// Filter by event type
		if eventType != "" && string(e.Type) != eventType {
			continue
		}

		result = append(result, e)
	}

	return result
}

// GetRecentEvents returns recent events
func (al *AuditLogger) GetRecentEvents(limit int) []*AuditEvent {
	al.mu.RLock()
	defer al.mu.RUnlock()

	if limit > len(al.events) {
		limit = len(al.events)
	}

	result := make([]*AuditEvent, limit)
	for i := 0; i < limit; i++ {
		result[i] = al.events[len(al.events)-limit+i]
	}
	return result
}

// GetStats returns audit statistics
func (al *AuditLogger) GetStats() map[string]interface{} {
	al.mu.RLock()
	defer al.mu.RUnlock()

	byType := make(map[AuditEventType]int)
	bySeverity := make(map[AuditSeverity]int)
	failed := 0

	for _, e := range al.events {
		byType[e.Type]++
		bySeverity[e.Severity]++
		if !e.Success {
			failed++
		}
	}

	return map[string]interface{}{
		"total_events": len(al.events),
		"by_type":      byType,
		"by_severity":  bySeverity,
		"failed":       failed,
		"policies":     len(al.policies),
	}
}

// Export exports events in specified format
func (al *AuditLogger) Export(from, to time.Time) []*AuditEvent {
	return al.Search("", "", "", from, to, 10000)
}

// Server handles HTTP requests
type Server struct {
	logger *AuditLogger
}

func NewServer(logger *AuditLogger) *Server {
	return &Server{logger: logger}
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
	case path == "/api/events" && r.Method == "POST":
		s.handleLogEvent(w, r)
	case path == "/api/search" && r.Method == "GET":
		s.handleSearch(w, r)
	case path == "/api/policies" && r.Method == "GET":
		s.handleGetPolicies(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "/api/export" && r.Method == "GET":
		s.handleExport(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleGetEvents(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.logger.GetRecentEvents(100))
}

func (s *Server) handleLogEvent(w http.ResponseWriter, r *http.Request) {
	var event AuditEvent
	json.NewDecoder(r.Body).Decode(&event)
	result := s.logger.Log(&event)
	json.NewEncoder(w).Encode(result)
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	actor := r.URL.Query().Get("actor")
	resource := r.URL.Query().Get("resource")
	eventType := r.URL.Query().Get("type")

	events := s.logger.Search(actor, resource, eventType, time.Time{}, time.Time{}, 100)
	json.NewEncoder(w).Encode(events)
}

func (s *Server) handleGetPolicies(w http.ResponseWriter, r *http.Request) {
	s.logger.mu.RLock()
	defer s.logger.mu.RUnlock()

	policies := make([]*AuditPolicy, 0, len(s.logger.policies))
	for _, p := range s.logger.policies {
		policies = append(policies, p)
	}
	json.NewEncoder(w).Encode(policies)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.logger.GetStats())
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	events := s.logger.Export(time.Time{}, time.Time{})
	w.Header().Set("Content-Disposition", "attachment; filename=audit_log.json")
	json.NewEncoder(w).Encode(events)
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Audit Logger</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#ff9800}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#ff9800;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#ff9800}
.event{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0;font-size:13px}
.info{border-left:4px solid #3498db}.warning{border-left:4px solid #f39c12}.critical{border-left:4px solid #e74c3c}
</style>
</head>
<body>
<h1>📝 Go Audit Logger</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>🔍 Search</h3>
<input id="actor" placeholder="Actor">
<input id="resource" placeholder="Resource">
<select id="type"><option value="">All Types</option><option value="login">Login</option><option value="create">Create</option><option value="update">Update</option><option value="delete">Delete</option><option value="security">Security</option></select>
<button onclick="search()">Search</button>
<button onclick="exportLogs()">Export</button>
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
        '<div class="stat"><h3>'+(stats.by_severity.critical||0)+'</h3>Critical</div>'+
        '<div class="stat"><h3>'+(stats.by_severity.warning||0)+'</h3>Warnings</div>'+
        '<div class="stat"><h3>'+stats.failed+'</h3>Failed</div>';
    const events=await(await fetch('/api/events')).json();
    renderEvents(events);
}
function renderEvents(events){
    document.getElementById('events').innerHTML=(events||[]).slice().reverse().slice(0,30).map(e=>
        '<div class="event '+e.severity+'"><strong>['+e.type+']</strong> '+e.description+' <span style="float:right;color:#95a5a6">'+e.actor+' | '+new Date(e.timestamp).toLocaleString()+'</span></div>'
    ).join('')||'<p>No events</p>';
}
async function search(){
    const params=new URLSearchParams({actor:document.getElementById('actor').value,resource:document.getElementById('resource').value,type:document.getElementById('type').value});
    const events=await(await fetch('/api/search?'+params)).json();
    renderEvents(events);
}
function exportLogs(){window.location='/api/export';}
loadData();setInterval(loadData,5000);
</script>
</body>
</html>`)
}

func main() {
	logger := NewAuditLogger()

	// Generate demo events
	logger.LogLogin("admin@company.com", "192.168.1.100", true, "")
	logger.LogLogin("user@company.com", "192.168.1.101", false, "Invalid password")
	logger.LogCRUD(EventCreate, "admin@company.com", "user", "user_123", nil, map[string]string{"name": "John"}, true)
	logger.LogCRUD(EventUpdate, "admin@company.com", "settings", "config", map[string]int{"timeout": 30}, map[string]int{"timeout": 60}, true)
	logger.LogSecurityEvent("system", "", "permission_escalation", "Attempted privilege escalation detected", SeverityCritical)

	server := NewServer(logger)

	addr := ":8080"
	fmt.Println("📝 Go Audit Logger")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET/POST /api/events - Get/Log events")
	fmt.Println("   GET /api/search - Search events")
	fmt.Println("   GET /api/stats - Statistics")
	fmt.Println("   GET /api/export - Export logs")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
