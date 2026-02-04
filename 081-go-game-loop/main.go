package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type Entity struct {
	ID   string  `json:"id"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	VX   float64 `json:"vx"`
	VY   float64 `json:"vy"`
	Type string  `json:"type"`
}

type GameLoop struct {
	entities map[string]*Entity
	mu       sync.RWMutex
	tick     int
}

func NewGameLoop() *GameLoop {
	gl := &GameLoop{entities: make(map[string]*Entity)}
	for i := 0; i < 10; i++ {
		id := fmt.Sprintf("e_%d", i)
		gl.entities[id] = &Entity{ID: id, X: rand.Float64() * 400, Y: rand.Float64() * 300, VX: rand.Float64()*4 - 2, VY: rand.Float64()*4 - 2, Type: "ball"}
	}
	go gl.run()
	return gl
}

func (gl *GameLoop) run() {
	ticker := time.NewTicker(33 * time.Millisecond) // ~30 FPS
	for range ticker.C {
		gl.mu.Lock()
		gl.tick++
		for _, e := range gl.entities {
			e.X += e.VX; e.Y += e.VY
			if e.X < 0 || e.X > 400 { e.VX = -e.VX }
			if e.Y < 0 || e.Y > 300 { e.VY = -e.VY }
		}
		gl.mu.Unlock()
	}
}

func main() {
	game := NewGameLoop()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Game Loop</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}canvas{background:#0f3460;border-radius:10px}</style></head><body><h1>🎮 Game Loop Engine</h1><canvas id="c" width="400" height="300"></canvas><p>Tick: <span id="tick">0</span></p><script>const c=document.getElementById('c').getContext('2d');async function render(){const r=await(await fetch('/api/state')).json();document.getElementById('tick').textContent=r.tick;c.clearRect(0,0,400,300);(r.entities||[]).forEach(e=>{c.fillStyle='#e74c3c';c.beginPath();c.arc(e.x,e.y,10,0,Math.PI*2);c.fill()})}setInterval(render,33)</script></body></html>`)
	})
	http.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		game.mu.RLock(); defer game.mu.RUnlock()
		entities := make([]*Entity, 0); for _, e := range game.entities { entities = append(entities, e) }
		json.NewEncoder(w).Encode(map[string]interface{}{"tick": game.tick, "entities": entities})
	})
	fmt.Println("🎮 Game Loop on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
