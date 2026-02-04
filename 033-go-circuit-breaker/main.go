package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// CircuitState represents the current state of the circuit breaker
type CircuitState string

const (
	StateClosed   CircuitState = "closed"    // Normal operation
	StateOpen     CircuitState = "open"      // Failing, rejecting calls
	StateHalfOpen CircuitState = "half-open" // Testing if service recovered
)

// CircuitBreakerConfig holds configuration
type CircuitBreakerConfig struct {
	FailureThreshold int           `json:"failure_threshold"` // Failures before opening
	SuccessThreshold int           `json:"success_threshold"` // Successes to close from half-open
	Timeout          time.Duration `json:"timeout"`           // Time before trying half-open
	MaxConcurrent    int           `json:"max_concurrent"`    // Max concurrent calls
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	name           string
	config         CircuitBreakerConfig
	state          CircuitState
	failures       int
	successes      int
	lastFailureTime time.Time
	mu             sync.RWMutex
	concurrent     int
	totalCalls     int64
	totalFailures  int64
	totalSuccesses int64
	stateChanges   []StateChange
}

// StateChange records state transitions
type StateChange struct {
	From      CircuitState `json:"from"`
	To        CircuitState `json:"to"`
	Timestamp time.Time    `json:"timestamp"`
	Reason    string       `json:"reason"`
}

var ErrCircuitOpen = errors.New("circuit breaker is open")
var ErrTooManyConcurrent = errors.New("too many concurrent requests")

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(name string, config CircuitBreakerConfig) *CircuitBreaker {
	if config.FailureThreshold == 0 {
		config.FailureThreshold = 5
	}
	if config.SuccessThreshold == 0 {
		config.SuccessThreshold = 2
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.MaxConcurrent == 0 {
		config.MaxConcurrent = 100
	}

	return &CircuitBreaker{
		name:         name,
		config:       config,
		state:        StateClosed,
		stateChanges: []StateChange{},
	}
}

// Execute runs the given function through the circuit breaker
func (cb *CircuitBreaker) Execute(fn func() error) error {
	if err := cb.canExecute(); err != nil {
		return err
	}

	cb.mu.Lock()
	cb.concurrent++
	cb.totalCalls++
	cb.mu.Unlock()

	defer func() {
		cb.mu.Lock()
		cb.concurrent--
		cb.mu.Unlock()
	}()

	err := fn()

	if err != nil {
		cb.recordFailure()
		return err
	}

	cb.recordSuccess()
	return nil
}

// canExecute checks if a request can be executed
func (cb *CircuitBreaker) canExecute() error {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	if cb.concurrent >= cb.config.MaxConcurrent {
		return ErrTooManyConcurrent
	}

	switch cb.state {
	case StateClosed:
		return nil
	case StateOpen:
		// Check if timeout has passed
		if time.Since(cb.lastFailureTime) > cb.config.Timeout {
			// Transition to half-open
			cb.mu.RUnlock()
			cb.transitionTo(StateHalfOpen, "timeout elapsed")
			cb.mu.RLock()
			return nil
		}
		return ErrCircuitOpen
	case StateHalfOpen:
		return nil
	}

	return nil
}

// recordSuccess records a successful call
func (cb *CircuitBreaker) recordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.totalSuccesses++

	switch cb.state {
	case StateHalfOpen:
		cb.successes++
		if cb.successes >= cb.config.SuccessThreshold {
			cb.transitionToLocked(StateClosed, "success threshold reached")
		}
	case StateClosed:
		cb.failures = 0 // Reset failures on success
	}
}

// recordFailure records a failed call
func (cb *CircuitBreaker) recordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.totalFailures++
	cb.failures++
	cb.lastFailureTime = time.Now()

	switch cb.state {
	case StateClosed:
		if cb.failures >= cb.config.FailureThreshold {
			cb.transitionToLocked(StateOpen, "failure threshold reached")
		}
	case StateHalfOpen:
		cb.transitionToLocked(StateOpen, "failure in half-open state")
	}
}

// transitionTo changes the circuit state
func (cb *CircuitBreaker) transitionTo(newState CircuitState, reason string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.transitionToLocked(newState, reason)
}

func (cb *CircuitBreaker) transitionToLocked(newState CircuitState, reason string) {
	if cb.state == newState {
		return
	}

	change := StateChange{
		From:      cb.state,
		To:        newState,
		Timestamp: time.Now(),
		Reason:    reason,
	}
	cb.stateChanges = append(cb.stateChanges, change)

	// Keep only last 100 state changes
	if len(cb.stateChanges) > 100 {
		cb.stateChanges = cb.stateChanges[1:]
	}

	cb.state = newState
	cb.failures = 0
	cb.successes = 0
}

// GetState returns the current state
func (cb *CircuitBreaker) GetState() CircuitState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// GetStats returns circuit breaker statistics
func (cb *CircuitBreaker) GetStats() map[string]interface{} {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	return map[string]interface{}{
		"name":            cb.name,
		"state":           cb.state,
		"failures":        cb.failures,
		"successes":       cb.successes,
		"concurrent":      cb.concurrent,
		"total_calls":     cb.totalCalls,
		"total_failures":  cb.totalFailures,
		"total_successes": cb.totalSuccesses,
		"config":          cb.config,
		"state_changes":   cb.stateChanges,
	}
}

// Reset resets the circuit breaker to closed state
func (cb *CircuitBreaker) Reset() {
	cb.transitionTo(StateClosed, "manual reset")
}

// CircuitBreakerManager manages multiple circuit breakers
type CircuitBreakerManager struct {
	breakers map[string]*CircuitBreaker
	mu       sync.RWMutex
}

// NewCircuitBreakerManager creates a new manager
func NewCircuitBreakerManager() *CircuitBreakerManager {
	return &CircuitBreakerManager{
		breakers: make(map[string]*CircuitBreaker),
	}
}

// Get gets or creates a circuit breaker
func (m *CircuitBreakerManager) Get(name string, config CircuitBreakerConfig) *CircuitBreaker {
	m.mu.Lock()
	defer m.mu.Unlock()

	if cb, ok := m.breakers[name]; ok {
		return cb
	}

	cb := NewCircuitBreaker(name, config)
	m.breakers[name] = cb
	return cb
}

// GetAll returns all circuit breakers
func (m *CircuitBreakerManager) GetAll() map[string]*CircuitBreaker {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]*CircuitBreaker)
	for k, v := range m.breakers {
		result[k] = v
	}
	return result
}

// Server handles HTTP requests
type Server struct {
	manager *CircuitBreakerManager
}

func NewServer(manager *CircuitBreakerManager) *Server {
	return &Server{manager: manager}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/breakers" && r.Method == "GET":
		s.handleList(w, r)
	case path == "/api/breakers" && r.Method == "POST":
		s.handleCreate(w, r)
	case strings.HasPrefix(path, "/api/breakers/") && r.Method == "GET":
		s.handleGet(w, r)
	case path == "/api/call" && r.Method == "POST":
		s.handleCall(w, r)
	case path == "/api/reset" && r.Method == "POST":
		s.handleReset(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	breakers := s.manager.GetAll()
	result := []map[string]interface{}{}
	for _, cb := range breakers {
		result = append(result, cb.GetStats())
	}
	json.NewEncoder(w).Encode(result)
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name             string `json:"name"`
		FailureThreshold int    `json:"failure_threshold"`
		SuccessThreshold int    `json:"success_threshold"`
		TimeoutSeconds   int    `json:"timeout_seconds"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	config := CircuitBreakerConfig{
		FailureThreshold: input.FailureThreshold,
		SuccessThreshold: input.SuccessThreshold,
		Timeout:          time.Duration(input.TimeoutSeconds) * time.Second,
	}

	cb := s.manager.Get(input.Name, config)
	json.NewEncoder(w).Encode(cb.GetStats())
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/breakers/")
	breakers := s.manager.GetAll()

	if cb, ok := breakers[name]; ok {
		json.NewEncoder(w).Encode(cb.GetStats())
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleCall(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name    string `json:"name"`
		Succeed bool   `json:"succeed"` // Simulate success or failure
	}

	json.NewDecoder(r.Body).Decode(&input)

	cb := s.manager.Get(input.Name, CircuitBreakerConfig{})

	err := cb.Execute(func() error {
		if !input.Succeed {
			return errors.New("simulated failure")
		}
		return nil
	})

	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
			"state":   cb.GetState(),
		})
	} else {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"state":   cb.GetState(),
		})
	}
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	breakers := s.manager.GetAll()
	if cb, ok := breakers[input.Name]; ok {
		cb.Reset()
		json.NewEncoder(w).Encode(map[string]string{"message": "Reset"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Circuit Breaker</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#e74c3c}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#e74c3c;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.success{background:#27ae60}
.breaker{background:#0f3460;padding:15px;border-radius:8px;margin:10px 0}
.state{display:inline-block;padding:5px 10px;border-radius:5px;font-weight:bold}
.closed{background:#27ae60}.open{background:#e74c3c}.half-open{background:#f39c12}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:10px;margin-top:10px}
.stat{background:#16213e;padding:10px;border-radius:5px;text-align:center}
</style>
</head>
<body>
<h1>⚡ Go Circuit Breaker</h1>
<div class="card">
<h3>🎮 Simulate Calls</h3>
<input id="name" placeholder="Breaker name" value="payment-service">
<button class="success" onclick="call(true)">Success</button>
<button onclick="call(false)">Failure</button>
<button onclick="reset()">Reset</button>
</div>
<div class="card">
<h3>📋 Circuit Breakers</h3>
<div id="breakers"></div>
</div>
<script>
async function loadBreakers(){
    const breakers=await(await fetch('/api/breakers')).json();
    document.getElementById('breakers').innerHTML=(breakers||[]).map(b=>
        '<div class="breaker"><strong>'+b.name+'</strong> <span class="state '+b.state+'">'+b.state.toUpperCase()+'</span>'+
        '<div class="stats"><div class="stat">Failures: '+b.failures+'</div><div class="stat">Successes: '+b.successes+'</div>'+
        '<div class="stat">Total: '+b.total_calls+'</div><div class="stat">Concurrent: '+b.concurrent+'</div></div></div>'
    ).join('')||'<p>No circuit breakers</p>';
}
async function call(succeed){
    await fetch('/api/call',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('name').value,
        succeed:succeed
    })});loadBreakers();
}
async function reset(){
    await fetch('/api/reset',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('name').value
    })});loadBreakers();
}
loadBreakers();setInterval(loadBreakers,2000);
</script>
</body>
</html>`)
}

func main() {
	manager := NewCircuitBreakerManager()

	// Create demo circuit breakers
	manager.Get("payment-service", CircuitBreakerConfig{
		FailureThreshold: 3,
		SuccessThreshold: 2,
		Timeout:          10 * time.Second,
	})
	manager.Get("user-service", CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 3,
		Timeout:          30 * time.Second,
	})

	server := NewServer(manager)

	addr := ":8080"
	fmt.Println("⚡ Go Circuit Breaker")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/breakers     - List all")
	fmt.Println("   POST /api/breakers     - Create")
	fmt.Println("   GET  /api/breakers/:n  - Get one")
	fmt.Println("   POST /api/call         - Simulate call")
	fmt.Println("   POST /api/reset        - Reset breaker")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
