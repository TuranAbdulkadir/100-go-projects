package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Message represents a queue message
type Message struct {
	ID        string                 `json:"id"`
	Topic     string                 `json:"topic"`
	Body      interface{}            `json:"body"`
	Headers   map[string]string      `json:"headers,omitempty"`
	Priority  int                    `json:"priority"`
	Timestamp time.Time              `json:"timestamp"`
	Attempts  int                    `json:"attempts"`
	MaxRetries int                   `json:"max_retries"`
	DelayUntil time.Time             `json:"delay_until,omitempty"`
	Status    string                 `json:"status"` // pending, processing, completed, failed, dead
}

// Subscription represents a topic subscription
type Subscription struct {
	ID        string    `json:"id"`
	Topic     string    `json:"topic"`
	CreatedAt time.Time `json:"created_at"`
	Messages  chan *Message
}

// Topic holds messages for a specific topic
type Topic struct {
	Name         string     `json:"name"`
	Messages     []*Message `json:"-"`
	Subscribers  []*Subscription `json:"-"`
	MaxMessages  int        `json:"max_messages"`
	RetainTime   time.Duration `json:"retain_time"`
	DeadLetter   string     `json:"dead_letter,omitempty"`
	mu           sync.RWMutex
}

// MessageQueue is an in-memory message queue
type MessageQueue struct {
	topics          map[string]*Topic
	mu              sync.RWMutex
	messageID       int64
	subscriptionID  int64
	totalPublished  int64
	totalConsumed   int64
	totalDeadLetter int64
}

// NewMessageQueue creates a new message queue
func NewMessageQueue() *MessageQueue {
	mq := &MessageQueue{
		topics: make(map[string]*Topic),
	}

	// Start message processor
	go mq.processLoop()

	return mq
}

// CreateTopic creates a new topic
func (mq *MessageQueue) CreateTopic(name string, maxMessages int, retainTime time.Duration) *Topic {
	mq.mu.Lock()
	defer mq.mu.Unlock()

	if topic, ok := mq.topics[name]; ok {
		return topic
	}

	topic := &Topic{
		Name:        name,
		Messages:    []*Message{},
		Subscribers: []*Subscription{},
		MaxMessages: maxMessages,
		RetainTime:  retainTime,
	}

	mq.topics[name] = topic
	return topic
}

// GetTopic gets a topic
func (mq *MessageQueue) GetTopic(name string) *Topic {
	mq.mu.RLock()
	defer mq.mu.RUnlock()
	return mq.topics[name]
}

// Publish publishes a message to a topic
func (mq *MessageQueue) Publish(topicName string, body interface{}, headers map[string]string, priority int) *Message {
	mq.mu.Lock()
	topic, ok := mq.topics[topicName]
	if !ok {
		topic = &Topic{
			Name:        topicName,
			Messages:    []*Message{},
			Subscribers: []*Subscription{},
			MaxMessages: 10000,
			RetainTime:  time.Hour,
		}
		mq.topics[topicName] = topic
	}
	mq.mu.Unlock()

	id := atomic.AddInt64(&mq.messageID, 1)
	msg := &Message{
		ID:         fmt.Sprintf("msg_%d", id),
		Topic:      topicName,
		Body:       body,
		Headers:    headers,
		Priority:   priority,
		Timestamp:  time.Now(),
		MaxRetries: 3,
		Status:     "pending",
	}

	topic.mu.Lock()
	// Add message
	topic.Messages = append(topic.Messages, msg)

	// Enforce max messages
	if topic.MaxMessages > 0 && len(topic.Messages) > topic.MaxMessages {
		topic.Messages = topic.Messages[1:]
	}

	// Notify subscribers
	for _, sub := range topic.Subscribers {
		select {
		case sub.Messages <- msg:
		default:
			// Channel full, skip
		}
	}
	topic.mu.Unlock()

	atomic.AddInt64(&mq.totalPublished, 1)
	return msg
}

// Subscribe subscribes to a topic
func (mq *MessageQueue) Subscribe(topicName string) *Subscription {
	mq.mu.Lock()
	topic, ok := mq.topics[topicName]
	if !ok {
		topic = &Topic{
			Name:        topicName,
			Messages:    []*Message{},
			Subscribers: []*Subscription{},
			MaxMessages: 10000,
			RetainTime:  time.Hour,
		}
		mq.topics[topicName] = topic
	}
	mq.mu.Unlock()

	id := atomic.AddInt64(&mq.subscriptionID, 1)
	sub := &Subscription{
		ID:        fmt.Sprintf("sub_%d", id),
		Topic:     topicName,
		CreatedAt: time.Now(),
		Messages:  make(chan *Message, 100),
	}

	topic.mu.Lock()
	topic.Subscribers = append(topic.Subscribers, sub)
	topic.mu.Unlock()

	return sub
}

// Unsubscribe removes a subscription
func (mq *MessageQueue) Unsubscribe(topicName, subID string) bool {
	topic := mq.GetTopic(topicName)
	if topic == nil {
		return false
	}

	topic.mu.Lock()
	defer topic.mu.Unlock()

	for i, sub := range topic.Subscribers {
		if sub.ID == subID {
			close(sub.Messages)
			topic.Subscribers = append(topic.Subscribers[:i], topic.Subscribers[i+1:]...)
			return true
		}
	}
	return false
}

// Consume gets the next message from a topic
func (mq *MessageQueue) Consume(topicName string) *Message {
	topic := mq.GetTopic(topicName)
	if topic == nil {
		return nil
	}

	topic.mu.Lock()
	defer topic.mu.Unlock()

	now := time.Now()
	for i, msg := range topic.Messages {
		if msg.Status == "pending" && (msg.DelayUntil.IsZero() || now.After(msg.DelayUntil)) {
			msg.Status = "processing"
			msg.Attempts++
			topic.Messages = append(topic.Messages[:i], topic.Messages[i+1:]...)
			atomic.AddInt64(&mq.totalConsumed, 1)
			return msg
		}
	}
	return nil
}

// Ack acknowledges a message
func (mq *MessageQueue) Ack(topicName, msgID string) bool {
	// In this simple implementation, consuming already removes the message
	return true
}

// Nack negative acknowledges a message (retry or dead letter)
func (mq *MessageQueue) Nack(topicName string, msg *Message) {
	topic := mq.GetTopic(topicName)
	if topic == nil {
		return
	}

	topic.mu.Lock()
	defer topic.mu.Unlock()

	if msg.Attempts >= msg.MaxRetries {
		msg.Status = "dead"
		atomic.AddInt64(&mq.totalDeadLetter, 1)

		// Move to dead letter queue
		if topic.DeadLetter != "" {
			mq.Publish(topic.DeadLetter, msg.Body, msg.Headers, msg.Priority)
		}
	} else {
		msg.Status = "pending"
		msg.DelayUntil = time.Now().Add(time.Duration(msg.Attempts) * time.Second * 5) // Exponential backoff
		topic.Messages = append(topic.Messages, msg)
	}
}

// processLoop cleans up old messages
func (mq *MessageQueue) processLoop() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		mq.mu.RLock()
		topics := mq.topics
		mq.mu.RUnlock()

		now := time.Now()
		for _, topic := range topics {
			topic.mu.Lock()
			// Remove expired messages
			valid := []*Message{}
			for _, msg := range topic.Messages {
				if now.Sub(msg.Timestamp) < topic.RetainTime {
					valid = append(valid, msg)
				}
			}
			topic.Messages = valid
			topic.mu.Unlock()
		}
	}
}

// GetStats returns queue statistics
func (mq *MessageQueue) GetStats() map[string]interface{} {
	mq.mu.RLock()
	defer mq.mu.RUnlock()

	topicStats := []map[string]interface{}{}
	for _, topic := range mq.topics {
		topic.mu.RLock()
		topicStats = append(topicStats, map[string]interface{}{
			"name":        topic.Name,
			"messages":    len(topic.Messages),
			"subscribers": len(topic.Subscribers),
		})
		topic.mu.RUnlock()
	}

	return map[string]interface{}{
		"total_topics":      len(mq.topics),
		"total_published":   atomic.LoadInt64(&mq.totalPublished),
		"total_consumed":    atomic.LoadInt64(&mq.totalConsumed),
		"total_dead_letter": atomic.LoadInt64(&mq.totalDeadLetter),
		"topics":            topicStats,
	}
}

// Server handles HTTP requests
type Server struct {
	mq *MessageQueue
}

func NewServer(mq *MessageQueue) *Server {
	return &Server{mq: mq}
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
	case path == "/api/topics" && r.Method == "GET":
		s.handleListTopics(w, r)
	case path == "/api/topics" && r.Method == "POST":
		s.handleCreateTopic(w, r)
	case path == "/api/publish" && r.Method == "POST":
		s.handlePublish(w, r)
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

func (s *Server) handleListTopics(w http.ResponseWriter, r *http.Request) {
	stats := s.mq.GetStats()
	json.NewEncoder(w).Encode(stats["topics"])
}

func (s *Server) handleCreateTopic(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name        string `json:"name"`
		MaxMessages int    `json:"max_messages"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.MaxMessages == 0 {
		input.MaxMessages = 10000
	}

	topic := s.mq.CreateTopic(input.Name, input.MaxMessages, time.Hour)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"name":         topic.Name,
		"max_messages": topic.MaxMessages,
	})
}

func (s *Server) handlePublish(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Topic    string                 `json:"topic"`
		Body     interface{}            `json:"body"`
		Headers  map[string]string      `json:"headers"`
		Priority int                    `json:"priority"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	msg := s.mq.Publish(input.Topic, input.Body, input.Headers, input.Priority)
	json.NewEncoder(w).Encode(msg)
}

func (s *Server) handleConsume(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Topic string `json:"topic"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	msg := s.mq.Consume(input.Topic)
	if msg == nil {
		json.NewEncoder(w).Encode(nil)
		return
	}
	json.NewEncoder(w).Encode(msg)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.mq.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Message Queue</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#f39c12}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,textarea{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#f39c12;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#f39c12}
.topic{background:#0f3460;padding:10px 15px;border-radius:5px;margin:5px 0;display:flex;justify-content:space-between}
pre{background:#0f3460;padding:15px;border-radius:8px;max-height:200px;overflow:auto}
</style>
</head>
<body>
<h1>📨 Go Message Queue</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>📤 Publish Message</h3>
<input id="topic" placeholder="Topic" value="orders">
<textarea id="body" placeholder="Message body (JSON)" style="width:100%%;height:60px">{"order_id": 123, "amount": 99.99}</textarea>
<button onclick="publish()">Publish</button>
</div>
<div class="card">
<h3>📥 Consume Message</h3>
<input id="consumeTopic" placeholder="Topic" value="orders">
<button onclick="consume()">Consume</button>
<pre id="consumed">Click consume to get a message</pre>
</div>
<div class="card">
<h3>📋 Topics</h3>
<div id="topics"></div>
</div>
<script>
async function loadStats(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_topics+'</h3>Topics</div>'+
        '<div class="stat"><h3>'+stats.total_published+'</h3>Published</div>'+
        '<div class="stat"><h3>'+stats.total_consumed+'</h3>Consumed</div>'+
        '<div class="stat"><h3>'+stats.total_dead_letter+'</h3>Dead Letter</div>';
    document.getElementById('topics').innerHTML=(stats.topics||[]).map(t=>
        '<div class="topic"><span>'+t.name+'</span><span>'+t.messages+' msgs, '+t.subscribers+' subs</span></div>'
    ).join('')||'<p>No topics</p>';
}
async function publish(){
    let body;try{body=JSON.parse(document.getElementById('body').value)}catch{body=document.getElementById('body').value}
    await fetch('/api/publish',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        topic:document.getElementById('topic').value,body:body})});loadStats();
}
async function consume(){
    const res=await fetch('/api/consume',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        topic:document.getElementById('consumeTopic').value})});
    document.getElementById('consumed').textContent=JSON.stringify(await res.json(),null,2);
    loadStats();
}
loadStats();setInterval(loadStats,3000);
</script>
</body>
</html>`)
}

func main() {
	mq := NewMessageQueue()

	// Create demo topics
	mq.CreateTopic("orders", 1000, time.Hour)
	mq.CreateTopic("notifications", 5000, 30*time.Minute)

	// Publish demo messages
	mq.Publish("orders", map[string]interface{}{"order_id": 1, "amount": 99.99}, nil, 1)
	mq.Publish("orders", map[string]interface{}{"order_id": 2, "amount": 149.99}, nil, 1)
	mq.Publish("notifications", map[string]interface{}{"type": "email", "to": "user@example.com"}, nil, 0)

	server := NewServer(mq)

	addr := ":8080"
	fmt.Println("📨 Go Message Queue")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/topics   - List topics")
	fmt.Println("   POST /api/topics   - Create topic")
	fmt.Println("   POST /api/publish  - Publish message")
	fmt.Println("   POST /api/consume  - Consume message")
	fmt.Println("   GET  /api/stats    - Statistics")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
