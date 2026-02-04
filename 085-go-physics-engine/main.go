package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"sync"
)

type Vec2 struct{ X, Y float64 }
type Body struct {
	ID   int  `json:"id"`
	Pos  Vec2 `json:"pos"`
	Vel  Vec2 `json:"vel"`
	Mass float64 `json:"mass"`
}

type Physics struct {
	bodies []*Body
	mu     sync.RWMutex
	id     int
}

func (p *Physics) Add(x, y, mass float64) *Body {
	p.mu.Lock(); defer p.mu.Unlock()
	p.id++
	b := &Body{ID: p.id, Pos: Vec2{x, y}, Mass: mass}
	p.bodies = append(p.bodies, b)
	return b
}

func (p *Physics) Step(dt float64) {
	p.mu.Lock(); defer p.mu.Unlock()
	G := 100.0
	for i, a := range p.bodies {
		for j, b := range p.bodies {
			if i == j { continue }
			dx, dy := b.Pos.X-a.Pos.X, b.Pos.Y-a.Pos.Y
			dist := math.Sqrt(dx*dx+dy*dy) + 1
			f := G * a.Mass * b.Mass / (dist * dist)
			a.Vel.X += f * dx / dist / a.Mass * dt
			a.Vel.Y += f * dy / dist / a.Mass * dt
		}
	}
	for _, b := range p.bodies {
		b.Pos.X += b.Vel.X * dt
		b.Pos.Y += b.Vel.Y * dt
	}
}

func main() {
	phys := &Physics{}
	phys.Add(200, 200, 1000) // Sun
	phys.Add(280, 200, 10)   // Planet
	phys.bodies[1].Vel.Y = 8
	go func() {
		for { phys.Step(0.1); }
	}()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Physics</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}canvas{background:#000;border-radius:50%}</style></head><body><h1>🌍 Physics Engine</h1><canvas id="c" width="400" height="400"></canvas><script>const c=document.getElementById('c').getContext('2d');async function render(){const r=await(await fetch('/api/bodies')).json();c.fillStyle='rgba(0,0,0,0.1)';c.fillRect(0,0,400,400);(r||[]).forEach((b,i)=>{c.fillStyle=i==0?'#f39c12':'#3498db';c.beginPath();c.arc(b.pos.X,b.pos.Y,i==0?20:5,0,Math.PI*2);c.fill()})}setInterval(render,33)</script></body></html>`)
	})
	http.HandleFunc("/api/bodies", func(w http.ResponseWriter, r *http.Request) {
		phys.mu.RLock(); defer phys.mu.RUnlock()
		json.NewEncoder(w).Encode(phys.bodies)
	})
	fmt.Println("🌍 Physics Engine on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
