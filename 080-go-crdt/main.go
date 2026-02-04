package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type CRDT struct {
	GCounter map[string]int `json:"g_counter"`
	mu       sync.RWMutex
}

func NewCRDT() *CRDT { return &CRDT{GCounter: make(map[string]int)} }

func (c *CRDT) Increment(node string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.GCounter[node]++
	return c.Value()
}

func (c *CRDT) Value() int {
	sum := 0
	for _, v := range c.GCounter { sum += v }
	return sum
}

func (c *CRDT) Merge(other map[string]int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range other {
		if v > c.GCounter[k] { c.GCounter[k] = v }
	}
}

func main() {
	crdt := NewCRDT()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>CRDT</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}button{padding:15px 30px;margin:10px;border-radius:10px;border:none;background:#e74c3c;color:#fff;cursor:pointer;font-size:18px}.counter{font-size:80px;color:#3498db;text-align:center;margin:30px}.node{display:inline-block;background:#0f3460;padding:15px;margin:5px;border-radius:5px}</style></head><body><h1>🔢 CRDT G-Counter</h1><div class="counter" id="val">0</div><button onclick="inc('A')">Node A ++</button><button onclick="inc('B')">Node B ++</button><button onclick="inc('C')">Node C ++</button><div id="nodes"></div><script>async function load(){const r=await(await fetch('/api/counter')).json();document.getElementById('val').textContent=r.value;document.getElementById('nodes').innerHTML=Object.entries(r.nodes).map(([k,v])=>'<div class="node">'+k+': '+v+'</div>').join('')}async function inc(n){await fetch('/api/increment?node='+n,{method:'POST'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/counter", func(w http.ResponseWriter, r *http.Request) {
		crdt.mu.RLock(); defer crdt.mu.RUnlock()
		json.NewEncoder(w).Encode(map[string]interface{}{"value": crdt.Value(), "nodes": crdt.GCounter})
	})
	http.HandleFunc("/api/increment", func(w http.ResponseWriter, r *http.Request) {
		val := crdt.Increment(r.URL.Query().Get("node"))
		json.NewEncoder(w).Encode(map[string]int{"value": val})
	})
	fmt.Println("🔢 CRDT Counter on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
	_ = time.Now()
}
