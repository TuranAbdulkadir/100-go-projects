package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Saga struct {
	ID     string   `json:"id"`
	Steps  []string `json:"steps"`
	Status string   `json:"status"`
	Current int     `json:"current"`
}

type Orchestrator struct {
	sagas map[string]*Saga
	mu    sync.RWMutex
	id    int
}

func (o *Orchestrator) Create(steps []string) *Saga {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.id++
	s := &Saga{ID: fmt.Sprintf("saga_%d", o.id), Steps: steps, Status: "running", Current: 0}
	o.sagas[s.ID] = s
	go o.execute(s)
	return s
}

func (o *Orchestrator) execute(s *Saga) {
	for i := range s.Steps {
		time.Sleep(time.Second)
		o.mu.Lock()
		s.Current = i + 1
		o.mu.Unlock()
	}
	o.mu.Lock()
	s.Status = "completed"
	o.mu.Unlock()
}

func main() {
	orch := &Orchestrator{sagas: make(map[string]*Saga)}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Saga</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}button{padding:10px 20px;margin:5px;border-radius:5px;border:none;background:#8e44ad;color:#fff;cursor:pointer}.saga{background:#0f3460;padding:15px;margin:10px;border-radius:5px}.completed{border-left:4px solid #27ae60}.running{border-left:4px solid #f39c12}</style></head><body><h1>🎭 Saga Orchestrator</h1><button onclick="create()">Create Saga (Order Flow)</button><div id="sagas"></div><script>async function load(){const r=await(await fetch('/api/sagas')).json();document.getElementById('sagas').innerHTML=Object.values(r||{}).map(s=>'<div class="saga '+s.status+'"><b>'+s.id+'</b> - '+s.status+' ('+s.current+'/'+s.steps.length+')<br>'+s.steps.join(' → ')+'</div>').join('')}async function create(){await fetch('/api/sagas',{method:'POST'});load()}load();setInterval(load,1000)</script></body></html>`)
	})
	http.HandleFunc("/api/sagas", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			s := orch.Create([]string{"CreateOrder", "ReserveStock", "ProcessPayment", "ShipOrder"})
			json.NewEncoder(w).Encode(s)
		} else {
			orch.mu.RLock(); defer orch.mu.RUnlock()
			json.NewEncoder(w).Encode(orch.sagas)
		}
	})
	fmt.Println("🎭 Saga Orchestrator on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
