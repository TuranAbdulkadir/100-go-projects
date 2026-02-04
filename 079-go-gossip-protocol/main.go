package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Gossip struct {
	Nodes  map[string]*NodeInfo
	mu     sync.RWMutex
}

type NodeInfo struct {
	ID       string    `json:"id"`
	Status   string    `json:"status"`
	Metadata string    `json:"metadata"`
	LastSeen time.Time `json:"last_seen"`
}

func NewGossip() *Gossip {
	g := &Gossip{Nodes: make(map[string]*NodeInfo)}
	for i := 1; i <= 5; i++ {
		id := fmt.Sprintf("node_%d", i)
		g.Nodes[id] = &NodeInfo{ID: id, Status: "alive", Metadata: fmt.Sprintf("rack-%d", i%3), LastSeen: time.Now()}
	}
	go g.simulate()
	return g
}

func (g *Gossip) simulate() {
	for {
		time.Sleep(2 * time.Second)
		g.mu.Lock()
		for id, n := range g.Nodes {
			if time.Since(n.LastSeen) > 10*time.Second { n.Status = "suspect" }
			if time.Since(n.LastSeen) > 20*time.Second { n.Status = "dead" }
			// Random heartbeat
			if id == "node_1" || id == "node_2" || id == "node_3" {
				n.LastSeen = time.Now()
				n.Status = "alive"
			}
		}
		g.mu.Unlock()
	}
}

func (g *Gossip) Heartbeat(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if n, ok := g.Nodes[id]; ok {
		n.LastSeen = time.Now()
		n.Status = "alive"
	}
}

func main() {
	gossip := NewGossip()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Gossip</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}.node{display:inline-block;padding:20px;margin:10px;border-radius:10px;min-width:100px;text-align:center}.alive{background:#27ae60}.suspect{background:#f39c12}.dead{background:#e74c3c}</style></head><body><h1>💬 Gossip Protocol</h1><div id="nodes"></div><script>async function load(){const r=await(await fetch('/api/nodes')).json();document.getElementById('nodes').innerHTML=Object.values(r).map(n=>'<div class="node '+n.status+'" onclick="beat(\''+n.id+'\')"><b>'+n.id+'</b><br>'+n.status+'<br>'+n.metadata+'</div>').join('')}async function beat(id){await fetch('/api/heartbeat?id='+id,{method:'POST'});load()}load();setInterval(load,1000)</script></body></html>`)
	})
	http.HandleFunc("/api/nodes", func(w http.ResponseWriter, r *http.Request) {
		gossip.mu.RLock(); defer gossip.mu.RUnlock()
		json.NewEncoder(w).Encode(gossip.Nodes)
	})
	http.HandleFunc("/api/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		gossip.Heartbeat(r.URL.Query().Get("id"))
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	fmt.Println("💬 Gossip Protocol on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
