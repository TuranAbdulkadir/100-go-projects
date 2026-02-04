package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// WebhookEvent represents a webhook event
type WebhookEvent struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// Subscriber represents a webhook subscriber
type Subscriber struct {
	ID       string   `json:"id"`
	URL      string   `json:"url"`
	Events   []string `json:"events"`
	Secret   string   `json:"secret"`
	Active   bool     `json:"active"`
	Created  time.Time `json:"created"`
}

// DeliveryLog represents a webhook delivery attempt
type DeliveryLog struct {
	ID           string    `json:"id"`
	WebhookID    string    `json:"webhook_id"`
	SubscriberID string    `json:"subscriber_id"`
	Event        string    `json:"event"`
	Status       int       `json:"status"`
	Response     string    `json:"response"`
	Duration     int64     `json:"duration_ms"`
	Timestamp    time.Time `json:"timestamp"`
	Success      bool      `json:"success"`
}

// WebhookServer manages webhooks
type WebhookServer struct {
	subscribers map[string]*Subscriber
	logs        []DeliveryLog
	nextID      int
	mu          sync.RWMutex
}

// NewWebhookServer creates a new webhook server
func NewWebhookServer() *WebhookServer {
	return &WebhookServer{
		subscribers: make(map[string]*Subscriber),
		logs:        []DeliveryLog{},
		nextID:      1,
	}
}

// Subscribe adds a new subscriber
func (ws *WebhookServer) Subscribe(url string, events []string, secret string) *Subscriber {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	id := fmt.Sprintf("sub_%d", ws.nextID)
	ws.nextID++

	subscriber := &Subscriber{
		ID:      id,
		URL:     url,
		Events:  events,
		Secret:  secret,
		Active:  true,
		Created: time.Now(),
	}

	ws.subscribers[id] = subscriber
	return subscriber
}

// Unsubscribe removes a subscriber
func (ws *WebhookServer) Unsubscribe(id string) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if _, exists := ws.subscribers[id]; !exists {
		return false
	}
	delete(ws.subscribers, id)
	return true
}

// GetSubscribers returns all subscribers
func (ws *WebhookServer) GetSubscribers() []*Subscriber {
	ws.mu.RLock()
	defer ws.mu.RUnlock()

	subs := make([]*Subscriber, 0, len(ws.subscribers))
	for _, sub := range ws.subscribers {
		subs = append(subs, sub)
	}
	return subs
}

// Emit sends an event to all matching subscribers
func (ws *WebhookServer) Emit(eventType string, data map[string]interface{}) {
	ws.mu.RLock()
	subscribers := make([]*Subscriber, 0)
	for _, sub := range ws.subscribers {
		if sub.Active && ws.matchesEvent(sub.Events, eventType) {
			subscribers = append(subscribers, sub)
		}
	}
	ws.mu.RUnlock()

	event := WebhookEvent{
		ID:        fmt.Sprintf("evt_%d", time.Now().UnixNano()),
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	}

	// Send to all subscribers concurrently
	var wg sync.WaitGroup
	for _, sub := range subscribers {
		wg.Add(1)
		go func(s *Subscriber) {
			defer wg.Done()
			ws.deliver(event, s)
		}(sub)
	}
	wg.Wait()
}

func (ws *WebhookServer) matchesEvent(subscribed []string, event string) bool {
	for _, e := range subscribed {
		if e == "*" || e == event {
			return true
		}
		// Support prefix matching (e.g., "user.*" matches "user.created")
		if strings.HasSuffix(e, ".*") {
			prefix := strings.TrimSuffix(e, ".*")
			if strings.HasPrefix(event, prefix+".") {
				return true
			}
		}
	}
	return false
}

func (ws *WebhookServer) deliver(event WebhookEvent, sub *Subscriber) {
	start := time.Now()

	// Create payload
	payload, _ := json.Marshal(event)

	// Create signature
	signature := ""
	if sub.Secret != "" {
		h := hmac.New(sha256.New, []byte(sub.Secret))
		h.Write(payload)
		signature = hex.EncodeToString(h.Sum(nil))
	}

	// Create request
	req, err := http.NewRequest("POST", sub.URL, bytes.NewReader(payload))
	if err != nil {
		ws.logDelivery(event, sub, 0, err.Error(), time.Since(start), false)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-ID", event.ID)
	req.Header.Set("X-Webhook-Event", event.Type)
	req.Header.Set("X-Webhook-Timestamp", event.Timestamp.Format(time.RFC3339))
	if signature != "" {
		req.Header.Set("X-Webhook-Signature", "sha256="+signature)
	}

	// Send request with timeout
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)

	if err != nil {
		ws.logDelivery(event, sub, 0, err.Error(), time.Since(start), false)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	success := resp.StatusCode >= 200 && resp.StatusCode < 300

	ws.logDelivery(event, sub, resp.StatusCode, string(body), time.Since(start), success)
}

func (ws *WebhookServer) logDelivery(event WebhookEvent, sub *Subscriber, status int, response string, duration time.Duration, success bool) {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	log := DeliveryLog{
		ID:           fmt.Sprintf("log_%d", time.Now().UnixNano()),
		WebhookID:    event.ID,
		SubscriberID: sub.ID,
		Event:        event.Type,
		Status:       status,
		Response:     response,
		Duration:     duration.Milliseconds(),
		Timestamp:    time.Now(),
		Success:      success,
	}

	ws.logs = append(ws.logs, log)

	// Keep only last 100 logs
	if len(ws.logs) > 100 {
		ws.logs = ws.logs[len(ws.logs)-100:]
	}

	// Log to console
	icon := "✅"
	if !success {
		icon = "❌"
	}
	fmt.Printf("%s [%s] -> %s (%dms)\n", icon, event.Type, sub.URL, duration.Milliseconds())
}

// GetLogs returns delivery logs
func (ws *WebhookServer) GetLogs() []DeliveryLog {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	return ws.logs
}

// Server handles HTTP
type Server struct {
	webhooks *WebhookServer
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
	case path == "/api/subscribers" && r.Method == "GET":
		s.handleListSubscribers(w, r)
	case path == "/api/subscribers" && r.Method == "POST":
		s.handleSubscribe(w, r)
	case strings.HasPrefix(path, "/api/subscribers/") && r.Method == "DELETE":
		s.handleUnsubscribe(w, r)
	case path == "/api/emit" && r.Method == "POST":
		s.handleEmit(w, r)
	case path == "/api/logs" && r.Method == "GET":
		s.handleLogs(w, r)
	case path == "/api/test-receiver" && r.Method == "POST":
		s.handleTestReceiver(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListSubscribers(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.webhooks.GetSubscribers())
}

func (s *Server) handleSubscribe(w http.ResponseWriter, r *http.Request) {
	var input struct {
		URL    string   `json:"url"`
		Events []string `json:"events"`
		Secret string   `json:"secret"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if input.URL == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "URL is required"})
		return
	}

	if len(input.Events) == 0 {
		input.Events = []string{"*"}
	}

	sub := s.webhooks.Subscribe(input.URL, input.Events, input.Secret)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

func (s *Server) handleUnsubscribe(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/subscribers/")
	if s.webhooks.Unsubscribe(id) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Unsubscribed"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Subscriber not found"})
	}
}

func (s *Server) handleEmit(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Event string                 `json:"event"`
		Data  map[string]interface{} `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if input.Event == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Event type is required"})
		return
	}

	go s.webhooks.Emit(input.Event, input.Data)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":     "Event emitted",
		"event":       input.Event,
		"subscribers": len(s.webhooks.GetSubscribers()),
	})
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.webhooks.GetLogs())
}

func (s *Server) handleTestReceiver(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	fmt.Printf("📨 Received webhook: %s\n", string(body))
	json.NewEncoder(w).Encode(map[string]string{"received": "ok"})
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
    <title>Go Webhook Server</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 900px; margin: 50px auto; padding: 20px; }
        button { background: #3498db; color: white; padding: 10px 20px; border: none; cursor: pointer; margin: 5px; }
        input, select { padding: 8px; margin: 5px; width: 200px; }
        .logs { background: #f0f0f0; padding: 15px; margin-top: 20px; max-height: 300px; overflow-y: auto; }
        .success { color: green; } .error { color: red; }
        table { width: 100%%; border-collapse: collapse; margin-top: 20px; }
        th, td { border: 1px solid #ddd; padding: 10px; text-align: left; }
    </style>
</head>
<body>
    <h1>📡 Go Webhook Server</h1>
    
    <h3>Add Subscriber</h3>
    <input id="subUrl" placeholder="Webhook URL" value="http://localhost:8080/api/test-receiver">
    <input id="subEvents" placeholder="Events (comma-sep)" value="*">
    <button onclick="subscribe()">Subscribe</button>
    
    <h3>Emit Event</h3>
    <input id="eventType" placeholder="Event type" value="user.created">
    <input id="eventData" placeholder="Data (JSON)" value='{"id": 1, "name": "John"}'>
    <button onclick="emit()">Emit</button>
    
    <h3>Subscribers</h3>
    <table id="subscribers"><tr><th>ID</th><th>URL</th><th>Events</th><th>Actions</th></tr></table>
    
    <h3>Delivery Logs</h3>
    <div id="logs" class="logs">No logs yet</div>
    
    <script>
    async function subscribe() {
        await fetch('/api/subscribers', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({
                url: document.getElementById('subUrl').value,
                events: document.getElementById('subEvents').value.split(',').map(s => s.trim())
            })
        });
        refresh();
    }
    
    async function emit() {
        await fetch('/api/emit', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({
                event: document.getElementById('eventType').value,
                data: JSON.parse(document.getElementById('eventData').value)
            })
        });
        setTimeout(refresh, 500);
    }
    
    async function unsubscribe(id) {
        await fetch('/api/subscribers/' + id, {method: 'DELETE'});
        refresh();
    }
    
    async function refresh() {
        const subs = await (await fetch('/api/subscribers')).json();
        let html = '<tr><th>ID</th><th>URL</th><th>Events</th><th>Actions</th></tr>';
        subs.forEach(s => {
            html += '<tr><td>' + s.id + '</td><td>' + s.url + '</td><td>' + s.events.join(', ') + '</td><td><button onclick="unsubscribe(\'' + s.id + '\')">Delete</button></td></tr>';
        });
        document.getElementById('subscribers').innerHTML = html;
        
        const logs = await (await fetch('/api/logs')).json();
        if (logs.length) {
            document.getElementById('logs').innerHTML = logs.reverse().map(l => 
                '<div class="' + (l.success ? 'success' : 'error') + '">[' + l.event + '] ' + l.subscriber_id + ' - ' + l.status + ' (' + l.duration_ms + 'ms)</div>'
            ).join('');
        }
    }
    
    refresh();
    setInterval(refresh, 3000);
    </script>
</body>
</html>`)
}

func main() {
	webhooks := NewWebhookServer()
	server := &Server{webhooks: webhooks}

	addr := ":8080"
	fmt.Println("📡 Go Webhook Server")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/subscribers   - List subscribers")
	fmt.Println("   POST /api/subscribers   - Add subscriber")
	fmt.Println("   DELETE /api/subscribers/:id - Remove")
	fmt.Println("   POST /api/emit          - Emit event")
	fmt.Println("   GET  /api/logs          - Delivery logs")
	fmt.Println()
	fmt.Println("🖥️  Demo: http://localhost:8080")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
