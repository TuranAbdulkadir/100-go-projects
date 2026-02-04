package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"
)

// EventType represents stream event types
type EventType string

const (
	EventClick     EventType = "click"
	EventPurchase  EventType = "purchase"
	EventPageView  EventType = "page_view"
	EventSignup    EventType = "signup"
	EventError     EventType = "error"
)

// StreamEvent represents an event in the stream
type StreamEvent struct {
	ID        string                 `json:"id"`
	Type      EventType              `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	Processed bool                   `json:"processed"`
}

// WindowType represents aggregation window types
type WindowType string

const (
	WindowTumbling WindowType = "tumbling"
	WindowSliding  WindowType = "sliding"
	WindowSession  WindowType = "session"
)

// Aggregation represents a stream aggregation
type Aggregation struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	WindowType  WindowType `json:"window_type"`
	WindowSize  int        `json:"window_size"` // seconds
	EventType   EventType  `json:"event_type"`
	Field       string     `json:"field"`
	Operation   string     `json:"operation"` // count, sum, avg, min, max
	Value       float64    `json:"value"`
	EventCount  int        `json:"event_count"`
	LastUpdated time.Time  `json:"last_updated"`
}

// Consumer represents a stream consumer
type Consumer struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Offset     int       `json:"offset"`
	Active     bool      `json:"active"`
	LastActive time.Time `json:"last_active"`
}

// StreamProcessor processes event streams
type StreamProcessor struct {
	events       []*StreamEvent
	aggregations map[string]*Aggregation
	consumers    map[string]*Consumer
	mu           sync.RWMutex
	eventID      int
	aggID        int
	consumerID   int
	running      bool
}

// NewStreamProcessor creates a new stream processor
func NewStreamProcessor() *StreamProcessor {
	sp := &StreamProcessor{
		events:       []*StreamEvent{},
		aggregations: make(map[string]*Aggregation),
		consumers:    make(map[string]*Consumer),
	}

	// Start event generator
	go sp.generateEvents()
	// Start aggregation processor
	go sp.processAggregations()

	return sp
}

// generateEvents simulates incoming events
func (sp *StreamProcessor) generateEvents() {
	sp.running = true
	ticker := time.NewTicker(500 * time.Millisecond)
	
	eventTypes := []EventType{EventClick, EventPurchase, EventPageView, EventSignup, EventError}
	users := []string{"user_1", "user_2", "user_3", "user_4", "user_5"}
	pages := []string{"/home", "/products", "/cart", "/checkout", "/profile"}

	for range ticker.C {
		if !sp.running {
			return
		}

		sp.mu.Lock()
		sp.eventID++

		eventType := eventTypes[rand.Intn(len(eventTypes))]
		data := map[string]interface{}{
			"user_id": users[rand.Intn(len(users))],
			"page":    pages[rand.Intn(len(pages))],
		}

		if eventType == EventPurchase {
			data["amount"] = float64(rand.Intn(500) + 10)
			data["product_id"] = fmt.Sprintf("prod_%d", rand.Intn(100))
		}

		if eventType == EventError {
			data["error_code"] = rand.Intn(500) + 400
			data["message"] = "Simulated error"
		}

		event := &StreamEvent{
			ID:        fmt.Sprintf("evt_%d", sp.eventID),
			Type:      eventType,
			Timestamp: time.Now(),
			Data:      data,
			Processed: false,
		}

		sp.events = append(sp.events, event)

		// Keep only last 1000 events
		if len(sp.events) > 1000 {
			sp.events = sp.events[len(sp.events)-1000:]
		}

		sp.mu.Unlock()
	}
}

// processAggregations updates aggregations
func (sp *StreamProcessor) processAggregations() {
	ticker := time.NewTicker(1 * time.Second)

	for range ticker.C {
		sp.mu.Lock()

		for _, agg := range sp.aggregations {
			// Get events within window
			cutoff := time.Now().Add(-time.Duration(agg.WindowSize) * time.Second)
			windowEvents := []*StreamEvent{}

			for _, e := range sp.events {
				if e.Type == agg.EventType && e.Timestamp.After(cutoff) {
					windowEvents = append(windowEvents, e)
				}
			}

			// Calculate aggregation
			agg.EventCount = len(windowEvents)
			agg.LastUpdated = time.Now()

			switch agg.Operation {
			case "count":
				agg.Value = float64(len(windowEvents))
			case "sum", "avg":
				sum := 0.0
				count := 0
				for _, e := range windowEvents {
					if val, ok := e.Data[agg.Field].(float64); ok {
						sum += val
						count++
					}
				}
				if agg.Operation == "sum" {
					agg.Value = sum
				} else if count > 0 {
					agg.Value = sum / float64(count)
				}
			case "max":
				maxVal := float64(0)
				for _, e := range windowEvents {
					if val, ok := e.Data[agg.Field].(float64); ok && val > maxVal {
						maxVal = val
					}
				}
				agg.Value = maxVal
			case "min":
				minVal := float64(1e18)
				for _, e := range windowEvents {
					if val, ok := e.Data[agg.Field].(float64); ok && val < minVal {
						minVal = val
					}
				}
				if len(windowEvents) > 0 {
					agg.Value = minVal
				} else {
					agg.Value = 0
				}
			}
		}

		sp.mu.Unlock()
	}
}

// CreateAggregation creates a new aggregation
func (sp *StreamProcessor) CreateAggregation(name string, windowType WindowType, windowSize int, eventType EventType, field, operation string) *Aggregation {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	sp.aggID++

	agg := &Aggregation{
		ID:         fmt.Sprintf("agg_%d", sp.aggID),
		Name:       name,
		WindowType: windowType,
		WindowSize: windowSize,
		EventType:  eventType,
		Field:      field,
		Operation:  operation,
	}

	sp.aggregations[agg.ID] = agg
	return agg
}

// CreateConsumer creates a stream consumer
func (sp *StreamProcessor) CreateConsumer(name string) *Consumer {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	sp.consumerID++

	consumer := &Consumer{
		ID:         fmt.Sprintf("consumer_%d", sp.consumerID),
		Name:       name,
		Offset:     0,
		Active:     true,
		LastActive: time.Now(),
	}

	sp.consumers[consumer.ID] = consumer
	return consumer
}

// ConsumeEvents returns events for a consumer
func (sp *StreamProcessor) ConsumeEvents(consumerID string, limit int) []*StreamEvent {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	consumer, ok := sp.consumers[consumerID]
	if !ok {
		return nil
	}

	consumer.LastActive = time.Now()

	if consumer.Offset >= len(sp.events) {
		return []*StreamEvent{}
	}

	end := consumer.Offset + limit
	if end > len(sp.events) {
		end = len(sp.events)
	}

	events := sp.events[consumer.Offset:end]
	consumer.Offset = end

	return events
}

// GetRecentEvents returns recent events
func (sp *StreamProcessor) GetRecentEvents(limit int) []*StreamEvent {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	if limit > len(sp.events) {
		limit = len(sp.events)
	}

	return sp.events[len(sp.events)-limit:]
}

// GetAggregations returns all aggregations
func (sp *StreamProcessor) GetAggregations() []*Aggregation {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	result := make([]*Aggregation, 0, len(sp.aggregations))
	for _, a := range sp.aggregations {
		result = append(result, a)
	}
	return result
}

// GetStats returns stream statistics
func (sp *StreamProcessor) GetStats() map[string]interface{} {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	eventCounts := make(map[EventType]int)
	for _, e := range sp.events {
		eventCounts[e.Type]++
	}

	return map[string]interface{}{
		"total_events":  len(sp.events),
		"aggregations":  len(sp.aggregations),
		"consumers":     len(sp.consumers),
		"event_counts":  eventCounts,
		"events_per_sec": 2, // Approximate
	}
}

// Server handles HTTP requests
type Server struct {
	processor *StreamProcessor
}

func NewServer(processor *StreamProcessor) *Server {
	return &Server{processor: processor}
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
	case path == "/api/aggregations" && r.Method == "GET":
		s.handleGetAggregations(w, r)
	case path == "/api/aggregations" && r.Method == "POST":
		s.handleCreateAggregation(w, r)
	case path == "/api/consumers" && r.Method == "POST":
		s.handleCreateConsumer(w, r)
	case path == "/api/consume" && r.Method == "POST":
		s.handleConsume(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleGetEvents(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.processor.GetRecentEvents(50))
}

func (s *Server) handleGetAggregations(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.processor.GetAggregations())
}

func (s *Server) handleCreateAggregation(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name       string     `json:"name"`
		WindowType WindowType `json:"window_type"`
		WindowSize int        `json:"window_size"`
		EventType  EventType  `json:"event_type"`
		Field      string     `json:"field"`
		Operation  string     `json:"operation"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.WindowSize == 0 {
		input.WindowSize = 60
	}

	agg := s.processor.CreateAggregation(input.Name, input.WindowType, input.WindowSize, input.EventType, input.Field, input.Operation)
	json.NewEncoder(w).Encode(agg)
}

func (s *Server) handleCreateConsumer(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.processor.CreateConsumer(input.Name))
}

func (s *Server) handleConsume(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ConsumerID string `json:"consumer_id"`
		Limit      int    `json:"limit"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.Limit == 0 {
		input.Limit = 10
	}

	events := s.processor.ConsumeEvents(input.ConsumerID, input.Limit)
	json.NewEncoder(w).Encode(events)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.processor.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Stream Processor</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#ff5722}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#ff5722;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#ff5722}
.event{background:#0f3460;padding:8px;border-radius:5px;margin:3px 0;font-size:12px}
.agg{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0}
.agg h3{margin:0;color:#ff5722}
</style>
</head>
<body>
<h1>📊 Go Stream Processor</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Create Aggregation</h3>
<select id="aggEvent"><option value="click">Click</option><option value="purchase">Purchase</option><option value="page_view">Page View</option></select>
<select id="aggOp"><option value="count">Count</option><option value="sum">Sum</option><option value="avg">Average</option></select>
<input id="aggField" placeholder="Field" value="amount">
<input id="aggWindow" type="number" placeholder="Window (sec)" value="30">
<button onclick="createAgg()">Create</button>
</div>
<div class="card">
<h3>📈 Aggregations</h3>
<div id="aggregations"></div>
</div>
<div class="card">
<h3>📋 Recent Events</h3>
<div id="events" style="max-height:200px;overflow-y:auto"></div>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_events+'</h3>Events</div>'+
        '<div class="stat"><h3>'+stats.events_per_sec+'</h3>/sec</div>'+
        '<div class="stat"><h3>'+stats.aggregations+'</h3>Aggs</div>'+
        '<div class="stat"><h3>'+stats.consumers+'</h3>Consumers</div>';
    const aggs=await(await fetch('/api/aggregations')).json();
    document.getElementById('aggregations').innerHTML=(aggs||[]).map(a=>
        '<div class="agg"><h3>'+a.value.toFixed(2)+'</h3>'+a.name+' ('+a.operation+' '+a.event_type+' / '+a.window_size+'s)</div>'
    ).join('')||'<p>No aggregations</p>';
    const events=await(await fetch('/api/events')).json();
    document.getElementById('events').innerHTML=(events||[]).slice().reverse().slice(0,20).map(e=>
        '<div class="event"><strong>'+e.type+'</strong> '+JSON.stringify(e.data)+' <small>'+new Date(e.timestamp).toLocaleTimeString()+'</small></div>'
    ).join('');
}
async function createAgg(){
    await fetch('/api/aggregations',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('aggOp').value+'_'+document.getElementById('aggEvent').value,
        event_type:document.getElementById('aggEvent').value,
        operation:document.getElementById('aggOp').value,
        field:document.getElementById('aggField').value,
        window_size:parseInt(document.getElementById('aggWindow').value),
        window_type:'tumbling'
    })});loadData();
}
loadData();setInterval(loadData,1000);
</script>
</body>
</html>`)
}

func main() {
	processor := NewStreamProcessor()

	// Create demo aggregations
	processor.CreateAggregation("Purchase Count", WindowTumbling, 60, EventPurchase, "", "count")
	processor.CreateAggregation("Total Revenue", WindowTumbling, 60, EventPurchase, "amount", "sum")
	processor.CreateAggregation("Avg Purchase", WindowSliding, 30, EventPurchase, "amount", "avg")

	server := NewServer(processor)

	addr := ":8080"
	fmt.Println("📊 Go Stream Processor")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/events       - Recent events")
	fmt.Println("   GET  /api/aggregations - Aggregations")
	fmt.Println("   POST /api/aggregations - Create agg")
	fmt.Println("   POST /api/consume      - Consume events")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
