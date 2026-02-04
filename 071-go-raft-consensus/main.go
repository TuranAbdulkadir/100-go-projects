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

type Node struct {
	ID     string `json:"id"`
	State  string `json:"state"` // follower, candidate, leader
	Term   int    `json:"term"`
	VotedFor string `json:"voted_for"`
}

type Cluster struct {
	nodes map[string]*Node
	leader string
	mu    sync.RWMutex
}

func NewCluster() *Cluster {
	c := &Cluster{nodes: make(map[string]*Node)}
	for i := 1; i <= 5; i++ {
		id := fmt.Sprintf("node_%d", i)
		c.nodes[id] = &Node{ID: id, State: "follower", Term: 0}
	}
	go c.simulate()
	return c
}

func (c *Cluster) simulate() {
	for {
		time.Sleep(2 * time.Second)
		c.mu.Lock()
		// Random leader election
		if c.leader == "" || rand.Float64() < 0.1 {
			for id, n := range c.nodes {
				n.Term++
				n.State = "candidate"
				if rand.Float64() < 0.3 {
					n.State = "leader"
					c.leader = id
					for _, other := range c.nodes {
						if other.ID != id {
							other.State = "follower"
							other.VotedFor = id
						}
					}
					break
				}
			}
		}
		c.mu.Unlock()
	}
}

func (c *Cluster) GetStatus() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	nodes := make([]*Node, 0)
	for _, n := range c.nodes { nodes = append(nodes, n) }
	return map[string]interface{}{"nodes": nodes, "leader": c.leader}
}

func main() {
	cluster := NewCluster()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Raft</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}.node{display:inline-block;padding:20px;margin:10px;border-radius:10px;text-align:center}.leader{background:#27ae60}.follower{background:#3498db}.candidate{background:#f39c12}</style></head><body><h1>🗳️ Raft Consensus</h1><div id="nodes"></div><script>setInterval(async()=>{const s=await(await fetch('/api/status')).json();document.getElementById('nodes').innerHTML=s.nodes.map(n=>'<div class="node '+n.state+'"><b>'+n.id+'</b><br>'+n.state+'<br>Term: '+n.term+'</div>').join('')},1000)</script></body></html>`)
	})
	http.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cluster.GetStatus())
	})
	fmt.Println("🗳️ Raft Consensus on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
