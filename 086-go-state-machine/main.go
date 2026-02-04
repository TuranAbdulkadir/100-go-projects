package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type State struct{ Name string; Actions map[string]string }
type FSM struct {
	states  map[string]*State
	current string
	mu      sync.RWMutex
}

func NewFSM() *FSM {
	return &FSM{
		states: map[string]*State{
			"idle":     {Name: "idle", Actions: map[string]string{"attack": "attacking", "walk": "walking", "hurt": "hurt"}},
			"walking":  {Name: "walking", Actions: map[string]string{"stop": "idle", "attack": "attacking", "hurt": "hurt"}},
			"attacking":{Name: "attacking", Actions: map[string]string{"done": "idle", "hurt": "hurt"}},
			"hurt":     {Name: "hurt", Actions: map[string]string{"recover": "idle", "die": "dead"}},
			"dead":     {Name: "dead", Actions: map[string]string{"respawn": "idle"}},
		},
		current: "idle",
	}
}

func (f *FSM) Transition(action string) (string, bool) {
	f.mu.Lock(); defer f.mu.Unlock()
	if state, ok := f.states[f.current]; ok {
		if next, ok := state.Actions[action]; ok {
			f.current = next
			return next, true
		}
	}
	return f.current, false
}

func main() {
	fsm := NewFSM()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>FSM</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}button{padding:10px 20px;margin:5px;border:none;border-radius:5px;background:#e74c3c;color:#fff;cursor:pointer}.state{font-size:40px;padding:30px;background:#0f3460;border-radius:10px;text-align:center;margin:20px}</style></head><body><h1>🎭 Finite State Machine</h1><div class="state" id="state">idle</div><div id="actions"></div><script>async function load(){const r=await(await fetch('/api/state')).json();document.getElementById('state').textContent=r.current;document.getElementById('actions').innerHTML=Object.keys(r.actions||{}).map(a=>'<button onclick="act(\''+a+'\')">'+a+'</button>').join('')}async function act(a){await fetch('/api/transition?action='+a,{method:'POST'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		fsm.mu.RLock(); defer fsm.mu.RUnlock()
		json.NewEncoder(w).Encode(map[string]interface{}{"current": fsm.current, "actions": fsm.states[fsm.current].Actions})
	})
	http.HandleFunc("/api/transition", func(w http.ResponseWriter, r *http.Request) {
		next, ok := fsm.Transition(r.URL.Query().Get("action"))
		json.NewEncoder(w).Encode(map[string]interface{}{"current": next, "success": ok})
	})
	fmt.Println("🎭 FSM on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
