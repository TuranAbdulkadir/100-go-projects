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

// SagaState represents the state of a saga
type SagaState string

const (
	SagaPending     SagaState = "pending"
	SagaRunning     SagaState = "running"
	SagaCompleted   SagaState = "completed"
	SagaFailed      SagaState = "failed"
	SagaCompensating SagaState = "compensating"
	SagaCompensated SagaState = "compensated"
)

// Step represents a saga step
type Step struct {
	Name          string                 `json:"name"`
	Action        string                 `json:"action"`         // URL or action name
	Compensation  string                 `json:"compensation"`   // Rollback action
	Payload       map[string]interface{} `json:"payload"`
	Status        string                 `json:"status"`         // pending, completed, failed, compensated
	Result        interface{}            `json:"result,omitempty"`
	Error         string                 `json:"error,omitempty"`
	StartedAt     time.Time              `json:"started_at,omitempty"`
	CompletedAt   time.Time              `json:"completed_at,omitempty"`
}

// Saga represents a distributed transaction
type Saga struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Steps       []*Step     `json:"steps"`
	State       SagaState   `json:"state"`
	CurrentStep int         `json:"current_step"`
	Context     map[string]interface{} `json:"context"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Error       string      `json:"error,omitempty"`
}

// SagaOrchestrator manages saga execution
type SagaOrchestrator struct {
	sagas         map[string]*Saga
	definitions   map[string][]Step // saga name -> step templates
	mu            sync.RWMutex
	sagaID        int
	totalComplete int64
	totalFailed   int64
}

// NewSagaOrchestrator creates a new orchestrator
func NewSagaOrchestrator() *SagaOrchestrator {
	return &SagaOrchestrator{
		sagas:       make(map[string]*Saga),
		definitions: make(map[string][]Step),
	}
}

// DefineSaga defines a new saga template
func (so *SagaOrchestrator) DefineSaga(name string, steps []Step) {
	so.mu.Lock()
	defer so.mu.Unlock()
	so.definitions[name] = steps
}

// StartSaga starts a new saga instance
func (so *SagaOrchestrator) StartSaga(name string, context map[string]interface{}) *Saga {
	so.mu.Lock()
	defer so.mu.Unlock()

	definition, ok := so.definitions[name]
	if !ok {
		return nil
	}

	so.sagaID++
	saga := &Saga{
		ID:          fmt.Sprintf("saga_%d", so.sagaID),
		Name:        name,
		Steps:       make([]*Step, len(definition)),
		State:       SagaPending,
		CurrentStep: 0,
		Context:     context,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Copy step templates
	for i, step := range definition {
		saga.Steps[i] = &Step{
			Name:         step.Name,
			Action:       step.Action,
			Compensation: step.Compensation,
			Payload:      step.Payload,
			Status:       "pending",
		}
	}

	so.sagas[saga.ID] = saga

	// Start execution
	go so.executeSaga(saga)

	return saga
}

// executeSaga runs the saga steps
func (so *SagaOrchestrator) executeSaga(saga *Saga) {
	saga.State = SagaRunning
	saga.UpdatedAt = time.Now()

	for saga.CurrentStep < len(saga.Steps) {
		step := saga.Steps[saga.CurrentStep]
		step.Status = "running"
		step.StartedAt = time.Now()

		// Simulate step execution
		success := so.executeStep(step, saga.Context)

		if success {
			step.Status = "completed"
			step.CompletedAt = time.Now()
			saga.CurrentStep++
		} else {
			step.Status = "failed"
			saga.State = SagaFailed
			saga.Error = step.Error
			saga.UpdatedAt = time.Now()

			// Start compensation
			go so.compensateSaga(saga)
			return
		}

		saga.UpdatedAt = time.Now()
	}

	saga.State = SagaCompleted
	saga.UpdatedAt = time.Now()
	so.totalComplete++
}

// executeStep simulates step execution
func (so *SagaOrchestrator) executeStep(step *Step, context map[string]interface{}) bool {
	// Simulate some work
	time.Sleep(100 * time.Millisecond)

	// Simulate random failures for demo (10% chance)
	// In real implementation, this would call actual services
	step.Result = map[string]interface{}{
		"action":    step.Action,
		"timestamp": time.Now(),
		"success":   true,
	}

	return true
}

// compensateSaga runs compensation steps
func (so *SagaOrchestrator) compensateSaga(saga *Saga) {
	saga.State = SagaCompensating
	saga.UpdatedAt = time.Now()

	// Compensate in reverse order
	for i := saga.CurrentStep - 1; i >= 0; i-- {
		step := saga.Steps[i]
		if step.Status == "completed" && step.Compensation != "" {
			step.Status = "compensating"

			// Simulate compensation
			time.Sleep(50 * time.Millisecond)

			step.Status = "compensated"
			step.CompletedAt = time.Now()
		}
	}

	saga.State = SagaCompensated
	saga.UpdatedAt = time.Now()
	so.totalFailed++
}

// GetSaga retrieves a saga by ID
func (so *SagaOrchestrator) GetSaga(id string) *Saga {
	so.mu.RLock()
	defer so.mu.RUnlock()
	return so.sagas[id]
}

// GetAllSagas returns all sagas
func (so *SagaOrchestrator) GetAllSagas() []*Saga {
	so.mu.RLock()
	defer so.mu.RUnlock()

	result := make([]*Saga, 0, len(so.sagas))
	for _, saga := range so.sagas {
		result = append(result, saga)
	}
	return result
}

// GetStats returns orchestrator statistics
func (so *SagaOrchestrator) GetStats() map[string]interface{} {
	so.mu.RLock()
	defer so.mu.RUnlock()

	running := 0
	pending := 0
	for _, saga := range so.sagas {
		switch saga.State {
		case SagaRunning:
			running++
		case SagaPending:
			pending++
		}
	}

	return map[string]interface{}{
		"total_sagas":     len(so.sagas),
		"definitions":     len(so.definitions),
		"running":         running,
		"pending":         pending,
		"total_completed": so.totalComplete,
		"total_failed":    so.totalFailed,
	}
}

// Server handles HTTP requests
type Server struct {
	orchestrator *SagaOrchestrator
}

func NewServer(orchestrator *SagaOrchestrator) *Server {
	return &Server{orchestrator: orchestrator}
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
	case path == "/api/sagas" && r.Method == "GET":
		s.handleList(w, r)
	case path == "/api/sagas" && r.Method == "POST":
		s.handleStart(w, r)
	case strings.HasPrefix(path, "/api/sagas/") && r.Method == "GET":
		s.handleGet(w, r)
	case path == "/api/definitions" && r.Method == "POST":
		s.handleDefine(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.orchestrator.GetAllSagas())
}

func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name    string                 `json:"name"`
		Context map[string]interface{} `json:"context"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	saga := s.orchestrator.StartSaga(input.Name, input.Context)
	if saga == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Saga definition not found"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(saga)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/sagas/")
	saga := s.orchestrator.GetSaga(id)
	if saga == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
		return
	}
	json.NewEncoder(w).Encode(saga)
}

func (s *Server) handleDefine(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name  string `json:"name"`
		Steps []Step `json:"steps"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	s.orchestrator.DefineSaga(input.Name, input.Steps)
	json.NewEncoder(w).Encode(map[string]string{"message": "Defined"})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.orchestrator.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Saga Orchestrator</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#9b59b6}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#9b59b6;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#9b59b6}
.saga{background:#0f3460;padding:15px;border-radius:8px;margin:10px 0}
.steps{margin-top:10px}.step{display:inline-block;padding:5px 10px;margin:3px;border-radius:5px;font-size:12px}
.pending{background:#7f8c8d}.completed{background:#27ae60}.failed{background:#e74c3c}.compensated{background:#f39c12}
</style>
</head>
<body>
<h1>🎭 Go Saga Orchestrator</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>▶️ Start Saga</h3>
<select id="sagaName"><option value="order-saga">Order Saga</option><option value="payment-saga">Payment Saga</option></select>
<input id="orderId" placeholder="Order ID" value="ORD-123">
<button onclick="startSaga()">Start</button>
</div>
<div class="card">
<h3>📋 Sagas</h3>
<div id="sagas"></div>
</div>
<script>
async function loadStats(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_sagas+'</h3>Total</div>'+
        '<div class="stat"><h3>'+stats.running+'</h3>Running</div>'+
        '<div class="stat"><h3>'+stats.total_completed+'</h3>Completed</div>'+
        '<div class="stat"><h3>'+stats.total_failed+'</h3>Failed</div>';
    const sagas=await(await fetch('/api/sagas')).json();
    document.getElementById('sagas').innerHTML=(sagas||[]).map(s=>
        '<div class="saga"><strong>'+s.id+'</strong> - '+s.name+' ['+s.state+']<div class="steps">'+
        s.steps.map(st=>'<span class="step '+st.status+'">'+st.name+'</span>').join('')+'</div></div>'
    ).join('')||'<p>No sagas</p>';
}
async function startSaga(){
    await fetch('/api/sagas',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('sagaName').value,
        context:{order_id:document.getElementById('orderId').value}
    })});loadStats();
}
loadStats();setInterval(loadStats,1000);
</script>
</body>
</html>`)
}

func main() {
	orchestrator := NewSagaOrchestrator()

	// Define demo sagas
	orchestrator.DefineSaga("order-saga", []Step{
		{Name: "Create Order", Action: "order.create", Compensation: "order.cancel"},
		{Name: "Reserve Stock", Action: "inventory.reserve", Compensation: "inventory.release"},
		{Name: "Process Payment", Action: "payment.charge", Compensation: "payment.refund"},
		{Name: "Ship Order", Action: "shipping.create", Compensation: "shipping.cancel"},
	})

	orchestrator.DefineSaga("payment-saga", []Step{
		{Name: "Validate Card", Action: "payment.validate", Compensation: ""},
		{Name: "Authorize", Action: "payment.authorize", Compensation: "payment.void"},
		{Name: "Capture", Action: "payment.capture", Compensation: "payment.refund"},
	})

	server := NewServer(orchestrator)

	addr := ":8080"
	fmt.Println("🎭 Go Saga Orchestrator")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/sagas       - List sagas")
	fmt.Println("   POST /api/sagas       - Start saga")
	fmt.Println("   GET  /api/sagas/:id   - Get saga")
	fmt.Println("   POST /api/definitions - Define saga")
	fmt.Println("   GET  /api/stats       - Statistics")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
