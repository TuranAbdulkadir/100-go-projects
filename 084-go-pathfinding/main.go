package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Node struct{ X, Y, G, H, F float64; Parent *Node }
type Grid struct {
	Width, Height int
	Blocked       map[string]bool
	mu            sync.RWMutex
}

func NewGrid(w, h int) *Grid { return &Grid{Width: w, Height: h, Blocked: make(map[string]bool)} }

func (g *Grid) key(x, y int) string { return fmt.Sprintf("%d_%d", x, y) }

func (g *Grid) FindPath(sx, sy, ex, ey int) [][2]int {
	g.mu.RLock(); defer g.mu.RUnlock()
	if g.Blocked[g.key(ex, ey)] { return nil }
	open := []*Node{{X: float64(sx), Y: float64(sy)}}
	closed := make(map[string]bool)
	for len(open) > 0 {
		// Find lowest F
		best := 0
		for i, n := range open { if n.F < open[best].F { best = i } }
		curr := open[best]
		open = append(open[:best], open[best+1:]...)
		closed[g.key(int(curr.X), int(curr.Y))] = true
		if int(curr.X) == ex && int(curr.Y) == ey {
			path := [][2]int{}
			for curr != nil { path = append([][2]int{{int(curr.X), int(curr.Y)}}, path...); curr = curr.Parent }
			return path
		}
		for _, d := range [][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
			nx, ny := int(curr.X)+d[0], int(curr.Y)+d[1]
			if nx < 0 || nx >= g.Width || ny < 0 || ny >= g.Height { continue }
			if closed[g.key(nx, ny)] || g.Blocked[g.key(nx, ny)] { continue }
			gCost := curr.G + 1
			hCost := abs(ex-nx) + abs(ey-ny)
			open = append(open, &Node{X: float64(nx), Y: float64(ny), G: gCost, H: float64(hCost), F: gCost + float64(hCost), Parent: curr})
		}
	}
	return nil
}

func abs(x int) int { if x < 0 { return -x }; return x }

func main() {
	grid := NewGrid(20, 20)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>A*</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}.cell{width:20px;height:20px;display:inline-block;margin:1px;cursor:pointer}.empty{background:#0f3460}.blocked{background:#e74c3c}.path{background:#2ecc71}.start{background:#3498db}.end{background:#9b59b6}</style></head><body><h1>🗺️ A* Pathfinding</h1><p>Click to toggle walls, then click Find Path</p><button onclick="find()">Find Path</button><div id="grid"></div><script>let grid=[];for(let y=0;y<20;y++){grid[y]=[];for(let x=0;x<20;x++)grid[y][x]=0}function render(path=[]){const ps=path.map(p=>p[0]+'_'+p[1]);document.getElementById('grid').innerHTML=grid.map((row,y)=>row.map((c,x)=>'<div class="cell '+(x==0&&y==0?'start':x==19&&y==19?'end':ps.includes(x+'_'+y)?'path':c?'blocked':'empty')+'" onclick="toggle('+x+','+y+')"></div>').join('')+'<br>').join('')}function toggle(x,y){grid[y][x]=1-grid[y][x];fetch('/api/toggle?x='+x+'&y='+y,{method:'POST'});render()}async function find(){const r=await(await fetch('/api/path?sx=0&sy=0&ex=19&ey=19')).json();render(r||[])}render()</script></body></html>`)
	})
	http.HandleFunc("/api/toggle", func(w http.ResponseWriter, r *http.Request) {
		var x, y int; fmt.Sscanf(r.URL.Query().Get("x"), "%d", &x); fmt.Sscanf(r.URL.Query().Get("y"), "%d", &y)
		grid.mu.Lock(); k := grid.key(x, y); grid.Blocked[k] = !grid.Blocked[k]; grid.mu.Unlock()
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	http.HandleFunc("/api/path", func(w http.ResponseWriter, r *http.Request) {
		var sx, sy, ex, ey int
		fmt.Sscanf(r.URL.Query().Get("sx"), "%d", &sx); fmt.Sscanf(r.URL.Query().Get("sy"), "%d", &sy)
		fmt.Sscanf(r.URL.Query().Get("ex"), "%d", &ex); fmt.Sscanf(r.URL.Query().Get("ey"), "%d", &ey)
		json.NewEncoder(w).Encode(grid.FindPath(sx, sy, ex, ey))
	})
	fmt.Println("🗺️ A* Pathfinding on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
