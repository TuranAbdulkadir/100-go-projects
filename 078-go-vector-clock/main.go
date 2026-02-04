package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Node struct {
	ID     string            `json:"id"`
	Vector map[string]int    `json:"vector"`
	Data   map[string]string `json:"data"`
}

type VectorCluster struct {
	nodes map[string]*Node
	mu    sync.RWMutex
}

func NewVectorCluster() *VectorCluster {
	vc := &VectorCluster{nodes: make(map[string]*Node)}
	for _, id := range []string{"A", "B", "C"} {
		vc.nodes[id] = &Node{ID: id, Vector: map[string]int{"A": 0, "B": 0, "C": 0}, Data: make(map[string]string)}
	}
	return vc
}

func (vc *VectorCluster) Update(nodeID, key, value string) {
	vc.mu.Lock()
	defer vc.mu.Unlock()
	if n, ok := vc.nodes[nodeID]; ok {
		n.Vector[nodeID]++
		n.Data[key] = value
	}
}

func (vc *VectorCluster) Sync(from, to string) {
	vc.mu.Lock()
	defer vc.mu.Unlock()
	f, t := vc.nodes[from], vc.nodes[to]
	if f == nil || t == nil { return }
	for k, v := range f.Data { t.Data[k] = v }
	for k, v := range f.Vector { if v > t.Vector[k] { t.Vector[k] = v } }
}

func main() {
	cluster := NewVectorCluster()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Vector Clock</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}select,input,button{padding:10px;margin:5px;border-radius:5px;border:none}select,input{background:#0f3460;color:#fff}button{background:#9b59b6;color:#fff;cursor:pointer}.node{display:inline-block;background:#0f3460;padding:20px;margin:10px;border-radius:10px;min-width:150px}</style></head><body><h1>⏰ Vector Clocks</h1><select id="n"><option>A</option><option>B</option><option>C</option></select><input id="k" placeholder="Key"><input id="v" placeholder="Value"><button onclick="update()">Update</button><select id="f"><option>A</option><option>B</option><option>C</option></select>→<select id="t"><option>B</option><option>A</option><option>C</option></select><button onclick="sync()">Sync</button><div id="nodes"></div><script>async function load(){const r=await(await fetch('/api/nodes')).json();document.getElementById('nodes').innerHTML=Object.values(r).map(n=>'<div class="node"><b>Node '+n.id+'</b><br>Vector: '+JSON.stringify(n.vector)+'<br>Keys: '+Object.keys(n.data).length+'</div>').join('')}async function update(){await fetch('/api/update?node='+document.getElementById('n').value+'&key='+document.getElementById('k').value+'&value='+document.getElementById('v').value,{method:'POST'});load()}async function sync(){await fetch('/api/sync?from='+document.getElementById('f').value+'&to='+document.getElementById('t').value,{method:'POST'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/nodes", func(w http.ResponseWriter, r *http.Request) {
		cluster.mu.RLock(); defer cluster.mu.RUnlock()
		json.NewEncoder(w).Encode(cluster.nodes)
	})
	http.HandleFunc("/api/update", func(w http.ResponseWriter, r *http.Request) {
		cluster.Update(r.URL.Query().Get("node"), r.URL.Query().Get("key"), r.URL.Query().Get("value"))
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	http.HandleFunc("/api/sync", func(w http.ResponseWriter, r *http.Request) {
		cluster.Sync(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	fmt.Println("⏰ Vector Clocks on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
	_ = time.Now()
}
