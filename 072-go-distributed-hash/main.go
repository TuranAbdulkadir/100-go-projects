package main

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"sync"
)

type DHT struct {
	data  map[string]string
	nodes []string
	mu    sync.RWMutex
}

func NewDHT() *DHT {
	return &DHT{data: make(map[string]string), nodes: []string{"node1", "node2", "node3", "node4"}}
}

func (d *DHT) hash(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32()) % len(d.nodes)
}

func (d *DHT) Put(key, value string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.data[key] = value
	return d.nodes[d.hash(key)]
}

func (d *DHT) Get(key string) (string, string) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.data[key], d.nodes[d.hash(key)]
}

func main() {
	dht := NewDHT()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>DHT</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}input,button{padding:10px;margin:5px;border-radius:5px;border:none}input{background:#0f3460;color:#fff}button{background:#9b59b6;color:#fff;cursor:pointer}</style></head><body><h1>🔗 Distributed Hash Table</h1><input id="k" placeholder="Key"><input id="v" placeholder="Value"><button onclick="put()">Put</button><button onclick="get()">Get</button><pre id="out"></pre><script>async function put(){const r=await(await fetch('/api/put?key='+document.getElementById('k').value+'&value='+document.getElementById('v').value,{method:'POST'})).json();document.getElementById('out').textContent=JSON.stringify(r,null,2)}async function get(){const r=await(await fetch('/api/get?key='+document.getElementById('k').value)).json();document.getElementById('out').textContent=JSON.stringify(r,null,2)}</script></body></html>`)
	})
	http.HandleFunc("/api/put", func(w http.ResponseWriter, r *http.Request) {
		node := dht.Put(r.URL.Query().Get("key"), r.URL.Query().Get("value"))
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "node": node})
	})
	http.HandleFunc("/api/get", func(w http.ResponseWriter, r *http.Request) {
		val, node := dht.Get(r.URL.Query().Get("key"))
		json.NewEncoder(w).Encode(map[string]string{"value": val, "node": node})
	})
	fmt.Println("🔗 DHT on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
