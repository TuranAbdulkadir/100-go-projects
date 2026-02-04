package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Box struct{ X, Y, W, H float64 }
type QuadTree struct {
	bounds   Box
	objects  []Box
	children [4]*QuadTree
	divided  bool
	mu       sync.RWMutex
}

func NewQuadTree(b Box) *QuadTree { return &QuadTree{bounds: b, objects: []Box{}} }

func (q *QuadTree) Insert(b Box) {
	q.mu.Lock(); defer q.mu.Unlock()
	if !q.contains(b) { return }
	if len(q.objects) < 4 { q.objects = append(q.objects, b); return }
	if !q.divided { q.subdivide() }
	for _, c := range q.children { if c != nil { c.Insert(b) } }
}

func (q *QuadTree) contains(b Box) bool {
	return b.X >= q.bounds.X && b.X <= q.bounds.X+q.bounds.W && b.Y >= q.bounds.Y && b.Y <= q.bounds.Y+q.bounds.H
}

func (q *QuadTree) subdivide() {
	x, y, w, h := q.bounds.X, q.bounds.Y, q.bounds.W/2, q.bounds.H/2
	q.children[0] = NewQuadTree(Box{x, y, w, h})
	q.children[1] = NewQuadTree(Box{x + w, y, w, h})
	q.children[2] = NewQuadTree(Box{x, y + h, w, h})
	q.children[3] = NewQuadTree(Box{x + w, y + h, w, h})
	q.divided = true
}

func (q *QuadTree) GetAll() []Box {
	q.mu.RLock(); defer q.mu.RUnlock()
	all := append([]Box{}, q.objects...)
	for _, c := range q.children { if c != nil { all = append(all, c.GetAll()...) } }
	return all
}

func main() {
	qt := NewQuadTree(Box{0, 0, 400, 400})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>QuadTree</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}canvas{background:#0f3460;border-radius:10px;cursor:crosshair}</style></head><body><h1>🌲 QuadTree</h1><canvas id="c" width="400" height="400"></canvas><p>Click to add objects</p><script>const c=document.getElementById('c'),ctx=c.getContext('2d');c.onclick=async e=>{const rect=c.getBoundingClientRect();await fetch('/api/insert?x='+(e.clientX-rect.left)+'&y='+(e.clientY-rect.top),{method:'POST'});render()};async function render(){const r=await(await fetch('/api/objects')).json();ctx.clearRect(0,0,400,400);(r||[]).forEach(o=>{ctx.fillStyle='#e74c3c';ctx.fillRect(o.X-3,o.Y-3,6,6)})}render()</script></body></html>`)
	})
	http.HandleFunc("/api/insert", func(w http.ResponseWriter, r *http.Request) {
		var x, y float64
		fmt.Sscanf(r.URL.Query().Get("x"), "%f", &x)
		fmt.Sscanf(r.URL.Query().Get("y"), "%f", &y)
		qt.Insert(Box{x, y, 1, 1})
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	http.HandleFunc("/api/objects", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(qt.GetAll())
	})
	fmt.Println("🌲 QuadTree on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
