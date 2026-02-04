package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
)

type Player struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Score int    `json:"score"`
	X, Y  int    `json:"x,y"`
}

type GameServer struct {
	players map[string]*Player
	mu      sync.RWMutex
}

func (g *GameServer) Join(name string) *Player {
	g.mu.Lock(); defer g.mu.Unlock()
	id := fmt.Sprintf("p_%d", rand.Int()%1000)
	p := &Player{ID: id, Name: name, X: rand.Intn(400), Y: rand.Intn(400)}
	g.players[id] = p
	return p
}

func (g *GameServer) Move(id string, dx, dy int) {
	g.mu.Lock(); defer g.mu.Unlock()
	if p, ok := g.players[id]; ok {
		p.X += dx; p.Y += dy
		if p.X < 0 { p.X = 0 }; if p.X > 400 { p.X = 400 }
		if p.Y < 0 { p.Y = 0 }; if p.Y > 400 { p.Y = 400 }
	}
}

func main() {
	game := &GameServer{players: make(map[string]*Player)}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Multiplayer</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}canvas{background:#0f3460;border-radius:10px}input,button{padding:10px;margin:5px;border:none;border-radius:5px}input{background:#16213e;color:#fff}button{background:#27ae60;color:#fff;cursor:pointer}</style></head><body><h1>🎮 Multiplayer Game</h1><input id="name" placeholder="Your name"><button onclick="join()">Join</button><canvas id="c" width="400" height="400"></canvas><script>let myId='';const c=document.getElementById('c').getContext('2d');async function join(){const r=await(await fetch('/api/join?name='+document.getElementById('name').value,{method:'POST'})).json();myId=r.id;document.onkeydown=e=>{let dx=0,dy=0;if(e.key=='ArrowUp')dy=-10;if(e.key=='ArrowDown')dy=10;if(e.key=='ArrowLeft')dx=-10;if(e.key=='ArrowRight')dx=10;fetch('/api/move?id='+myId+'&dx='+dx+'&dy='+dy,{method:'POST'})}}async function render(){const r=await(await fetch('/api/players')).json();c.clearRect(0,0,400,400);Object.values(r||{}).forEach(p=>{c.fillStyle=p.id==myId?'#e74c3c':'#3498db';c.beginPath();c.arc(p.x,p.y,15,0,Math.PI*2);c.fill();c.fillStyle='#fff';c.fillText(p.name,p.x-15,p.y-20)})}setInterval(render,50)</script></body></html>`)
	})
	http.HandleFunc("/api/join", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(game.Join(r.URL.Query().Get("name")))
	})
	http.HandleFunc("/api/move", func(w http.ResponseWriter, r *http.Request) {
		var dx, dy int; fmt.Sscanf(r.URL.Query().Get("dx"), "%d", &dx); fmt.Sscanf(r.URL.Query().Get("dy"), "%d", &dy)
		game.Move(r.URL.Query().Get("id"), dx, dy)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	http.HandleFunc("/api/players", func(w http.ResponseWriter, r *http.Request) {
		game.mu.RLock(); defer game.mu.RUnlock()
		json.NewEncoder(w).Encode(game.players)
	})
	fmt.Println("🎮 Multiplayer on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
