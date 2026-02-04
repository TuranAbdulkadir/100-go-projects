package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Entity struct {
	ID         int                    `json:"id"`
	Components map[string]interface{} `json:"components"`
}

type ECS struct {
	entities map[int]*Entity
	nextID   int
	mu       sync.RWMutex
}

func NewECS() *ECS { return &ECS{entities: make(map[int]*Entity)} }

func (e *ECS) CreateEntity(components map[string]interface{}) *Entity {
	e.mu.Lock(); defer e.mu.Unlock()
	e.nextID++
	ent := &Entity{ID: e.nextID, Components: components}
	e.entities[ent.ID] = ent
	return ent
}

func (e *ECS) Query(component string) []*Entity {
	e.mu.RLock(); defer e.mu.RUnlock()
	result := []*Entity{}
	for _, ent := range e.entities {
		if _, ok := ent.Components[component]; ok { result = append(result, ent) }
	}
	return result
}

func main() {
	ecs := NewECS()
	ecs.CreateEntity(map[string]interface{}{"position": map[string]float64{"x": 10, "y": 20}, "velocity": map[string]float64{"vx": 1, "vy": 0}})
	ecs.CreateEntity(map[string]interface{}{"position": map[string]float64{"x": 50, "y": 60}, "health": 100})
	ecs.CreateEntity(map[string]interface{}{"position": map[string]float64{"x": 100, "y": 100}, "velocity": map[string]float64{"vx": -1, "vy": 1}, "health": 50})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>ECS</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}button{padding:10px 20px;margin:5px;border:none;border-radius:5px;background:#9b59b6;color:#fff;cursor:pointer}.entity{background:#0f3460;padding:15px;margin:10px;border-radius:8px}.comp{display:inline-block;background:#16213e;padding:5px 10px;margin:3px;border-radius:5px;font-size:12px}</style></head><body><h1>🎯 Entity Component System</h1><button onclick="add()">Add Entity</button><button onclick="query('position')">Query Position</button><button onclick="query('velocity')">Query Velocity</button><button onclick="query('health')">Query Health</button><div id="entities"></div><script>async function load(){const r=await(await fetch('/api/entities')).json();document.getElementById('entities').innerHTML=Object.values(r).map(e=>'<div class="entity"><b>Entity #'+e.id+'</b><br>'+Object.keys(e.components).map(c=>'<span class="comp">'+c+'</span>').join('')+'</div>').join('')}async function add(){await fetch('/api/entities',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({position:{x:Math.random()*100,y:Math.random()*100}})});load()}async function query(c){const r=await(await fetch('/api/query?component='+c)).json();alert('Found '+r.length+' entities with '+c)}load()</script></body></html>`)
	})
	http.HandleFunc("/api/entities", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var comps map[string]interface{}
			json.NewDecoder(r.Body).Decode(&comps)
			json.NewEncoder(w).Encode(ecs.CreateEntity(comps))
		} else {
			ecs.mu.RLock(); defer ecs.mu.RUnlock()
			json.NewEncoder(w).Encode(ecs.entities)
		}
	})
	http.HandleFunc("/api/query", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(ecs.Query(r.URL.Query().Get("component")))
	})
	fmt.Println("🎯 ECS on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
