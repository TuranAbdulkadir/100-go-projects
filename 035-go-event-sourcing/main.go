package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// Event represents a domain event
type Event struct {
	ID            string                 `json:"id"`
	AggregateID   string                 `json:"aggregate_id"`
	AggregateType string                 `json:"aggregate_type"`
	EventType     string                 `json:"event_type"`
	Payload       map[string]interface{} `json:"payload"`
	Metadata      map[string]string      `json:"metadata,omitempty"`
	Version       int                    `json:"version"`
	Timestamp     time.Time              `json:"timestamp"`
}

// Aggregate represents the current state of an entity
type Aggregate struct {
	ID      string                 `json:"id"`
	Type    string                 `json:"type"`
	Version int                    `json:"version"`
	State   map[string]interface{} `json:"state"`
}

// Snapshot represents a point-in-time state
type Snapshot struct {
	AggregateID string                 `json:"aggregate_id"`
	Version     int                    `json:"version"`
	State       map[string]interface{} `json:"state"`
	Timestamp   time.Time              `json:"timestamp"`
}

// EventStore stores and retrieves events
type EventStore struct {
	events    map[string][]*Event // aggregateID -> events
	snapshots map[string]*Snapshot
	handlers  map[string][]func(*Event)
	mu        sync.RWMutex
	eventID   int
}

// NewEventStore creates a new event store
func NewEventStore() *EventStore {
	return &EventStore{
		events:    make(map[string][]*Event),
		snapshots: make(map[string]*Snapshot),
		handlers:  make(map[string][]func(*Event)),
	}
}

// Append appends an event to the store
func (es *EventStore) Append(aggregateID, aggregateType, eventType string, payload map[string]interface{}) *Event {
	es.mu.Lock()
	defer es.mu.Unlock()

	events := es.events[aggregateID]
	version := len(events) + 1

	es.eventID++
	event := &Event{
		ID:            fmt.Sprintf("evt_%d", es.eventID),
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		EventType:     eventType,
		Payload:       payload,
		Version:       version,
		Timestamp:     time.Now(),
	}

	es.events[aggregateID] = append(events, event)

	// Notify handlers
	go es.notifyHandlers(event)

	return event
}

// GetEvents retrieves events for an aggregate
func (es *EventStore) GetEvents(aggregateID string, fromVersion int) []*Event {
	es.mu.RLock()
	defer es.mu.RUnlock()

	events := es.events[aggregateID]
	if fromVersion <= 0 {
		return events
	}

	result := []*Event{}
	for _, e := range events {
		if e.Version >= fromVersion {
			result = append(result, e)
		}
	}
	return result
}

// GetAllEvents returns all events
func (es *EventStore) GetAllEvents() []*Event {
	es.mu.RLock()
	defer es.mu.RUnlock()

	all := []*Event{}
	for _, events := range es.events {
		all = append(all, events...)
	}

	// Sort by timestamp
	sort.Slice(all, func(i, j int) bool {
		return all[i].Timestamp.Before(all[j].Timestamp)
	})

	return all
}

// Rebuild reconstructs the aggregate state from events
func (es *EventStore) Rebuild(aggregateID, aggregateType string) *Aggregate {
	es.mu.RLock()
	defer es.mu.RUnlock()

	events := es.events[aggregateID]
	if len(events) == 0 {
		return nil
	}

	// Start from snapshot if available
	state := make(map[string]interface{})
	version := 0

	if snapshot, ok := es.snapshots[aggregateID]; ok {
		for k, v := range snapshot.State {
			state[k] = v
		}
		version = snapshot.Version
	}

	// Apply events
	for _, e := range events {
		if e.Version <= version {
			continue
		}

		// Apply event payload to state
		switch e.EventType {
		case "Created":
			for k, v := range e.Payload {
				state[k] = v
			}
		case "Updated":
			for k, v := range e.Payload {
				state[k] = v
			}
		case "Deleted":
			state["deleted"] = true
		default:
			for k, v := range e.Payload {
				state[k] = v
			}
		}
		version = e.Version
	}

	return &Aggregate{
		ID:      aggregateID,
		Type:    aggregateType,
		Version: version,
		State:   state,
	}
}

// CreateSnapshot creates a snapshot
func (es *EventStore) CreateSnapshot(aggregateID, aggregateType string) *Snapshot {
	aggregate := es.Rebuild(aggregateID, aggregateType)
	if aggregate == nil {
		return nil
	}

	es.mu.Lock()
	defer es.mu.Unlock()

	snapshot := &Snapshot{
		AggregateID: aggregateID,
		Version:     aggregate.Version,
		State:       aggregate.State,
		Timestamp:   time.Now(),
	}

	es.snapshots[aggregateID] = snapshot
	return snapshot
}

// Subscribe subscribes to events of a specific type
func (es *EventStore) Subscribe(eventType string, handler func(*Event)) {
	es.mu.Lock()
	defer es.mu.Unlock()
	es.handlers[eventType] = append(es.handlers[eventType], handler)
}

func (es *EventStore) notifyHandlers(event *Event) {
	es.mu.RLock()
	handlers := es.handlers[event.EventType]
	allHandlers := es.handlers["*"] // Wildcard handlers
	es.mu.RUnlock()

	for _, h := range handlers {
		h(event)
	}
	for _, h := range allHandlers {
		h(event)
	}
}

// GetStats returns store statistics
func (es *EventStore) GetStats() map[string]interface{} {
	es.mu.RLock()
	defer es.mu.RUnlock()

	totalEvents := 0
	for _, events := range es.events {
		totalEvents += len(events)
	}

	return map[string]interface{}{
		"total_aggregates": len(es.events),
		"total_events":     totalEvents,
		"total_snapshots":  len(es.snapshots),
	}
}

// Server handles HTTP requests
type Server struct {
	store *EventStore
}

func NewServer(store *EventStore) *Server {
	return &Server{store: store}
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
		s.handleGetAllEvents(w, r)
	case path == "/api/events" && r.Method == "POST":
		s.handleAppend(w, r)
	case strings.HasPrefix(path, "/api/events/") && r.Method == "GET":
		s.handleGetEvents(w, r)
	case strings.HasPrefix(path, "/api/aggregate/") && r.Method == "GET":
		s.handleRebuild(w, r)
	case path == "/api/snapshot" && r.Method == "POST":
		s.handleSnapshot(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleGetAllEvents(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.store.GetAllEvents())
}

func (s *Server) handleAppend(w http.ResponseWriter, r *http.Request) {
	var input struct {
		AggregateID   string                 `json:"aggregate_id"`
		AggregateType string                 `json:"aggregate_type"`
		EventType     string                 `json:"event_type"`
		Payload       map[string]interface{} `json:"payload"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	event := s.store.Append(input.AggregateID, input.AggregateType, input.EventType, input.Payload)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(event)
}

func (s *Server) handleGetEvents(w http.ResponseWriter, r *http.Request) {
	aggregateID := strings.TrimPrefix(r.URL.Path, "/api/events/")
	events := s.store.GetEvents(aggregateID, 0)
	json.NewEncoder(w).Encode(events)
}

func (s *Server) handleRebuild(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/aggregate/"), "/")
	if len(parts) < 2 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Format: /api/aggregate/:type/:id"})
		return
	}

	aggregate := s.store.Rebuild(parts[1], parts[0])
	if aggregate == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
		return
	}
	json.NewEncoder(w).Encode(aggregate)
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	var input struct {
		AggregateID   string `json:"aggregate_id"`
		AggregateType string `json:"aggregate_type"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	snapshot := s.store.CreateSnapshot(input.AggregateID, input.AggregateType)
	if snapshot == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Aggregate not found"})
		return
	}
	json.NewEncoder(w).Encode(snapshot)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.store.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Event Sourcing</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#2ecc71}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px;width:150px}
button{padding:10px 20px;background:#2ecc71;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(3,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#2ecc71}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460;font-size:12px}
pre{background:#0f3460;padding:15px;border-radius:8px;max-height:200px;overflow:auto}
</style>
</head>
<body>
<h1>📚 Go Event Sourcing</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Append Event</h3>
<input id="aggId" placeholder="Aggregate ID" value="order-1">
<input id="aggType" placeholder="Type" value="Order">
<input id="evtType" placeholder="Event Type" value="Created">
<input id="payload" placeholder="Payload JSON" value='{"product":"Widget","qty":2}'>
<button onclick="appendEvent()">Append</button>
</div>
<div class="card">
<h3>🔄 Rebuild Aggregate</h3>
<input id="rebuildType" placeholder="Type" value="Order">
<input id="rebuildId" placeholder="ID" value="order-1">
<button onclick="rebuild()">Rebuild</button>
<pre id="aggregate">Click Rebuild to see state</pre>
</div>
<div class="card">
<h3>📋 Events</h3>
<table id="events"><tr><th>ID</th><th>Aggregate</th><th>Type</th><th>Version</th><th>Time</th></tr></table>
</div>
<script>
async function loadStats(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_aggregates+'</h3>Aggregates</div>'+
        '<div class="stat"><h3>'+stats.total_events+'</h3>Events</div>'+
        '<div class="stat"><h3>'+stats.total_snapshots+'</h3>Snapshots</div>';
    const events=await(await fetch('/api/events')).json();
    document.getElementById('events').innerHTML='<tr><th>ID</th><th>Aggregate</th><th>Type</th><th>Ver</th><th>Time</th></tr>'+
        (events||[]).slice(-10).reverse().map(e=>'<tr><td>'+e.id+'</td><td>'+e.aggregate_id+'</td><td>'+e.event_type+'</td><td>'+e.version+'</td><td>'+new Date(e.timestamp).toLocaleTimeString()+'</td></tr>').join('');
}
async function appendEvent(){
    let payload;try{payload=JSON.parse(document.getElementById('payload').value)}catch{payload={}}
    await fetch('/api/events',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        aggregate_id:document.getElementById('aggId').value,
        aggregate_type:document.getElementById('aggType').value,
        event_type:document.getElementById('evtType').value,
        payload:payload
    })});loadStats();
}
async function rebuild(){
    const res=await fetch('/api/aggregate/'+document.getElementById('rebuildType').value+'/'+document.getElementById('rebuildId').value);
    document.getElementById('aggregate').textContent=JSON.stringify(await res.json(),null,2);
}
loadStats();setInterval(loadStats,3000);
</script>
</body>
</html>`)
}

func main() {
	store := NewEventStore()

	// Add demo events
	store.Append("order-1", "Order", "Created", map[string]interface{}{"product": "Widget", "quantity": 2, "price": 99.99})
	store.Append("order-1", "Order", "Updated", map[string]interface{}{"status": "processing"})
	store.Append("order-1", "Order", "Updated", map[string]interface{}{"status": "shipped"})
	store.Append("user-1", "User", "Created", map[string]interface{}{"name": "John Doe", "email": "john@example.com"})
	store.Append("user-1", "User", "Updated", map[string]interface{}{"email": "john.doe@example.com"})

	server := NewServer(store)

	addr := ":8080"
	fmt.Println("📚 Go Event Sourcing")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/events            - All events")
	fmt.Println("   POST /api/events            - Append event")
	fmt.Println("   GET  /api/events/:id        - Aggregate events")
	fmt.Println("   GET  /api/aggregate/:t/:id  - Rebuild state")
	fmt.Println("   POST /api/snapshot          - Create snapshot")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
