package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type Shard struct {
	ID    int                    `json:"id"`
	Data  map[string]interface{} `json:"data"`
	Count int                    `json:"count"`
}

type ShardManager struct {
	shards []*Shard
	mu     sync.RWMutex
}

func NewShardManager(n int) *ShardManager {
	sm := &ShardManager{shards: make([]*Shard, n)}
	for i := 0; i < n; i++ { sm.shards[i] = &Shard{ID: i, Data: make(map[string]interface{})} }
	return sm
}

func (sm *ShardManager) getShard(key string) *Shard {
	h := 0; for _, c := range key { h = h*31 + int(c) }
	if h < 0 { h = -h }
	return sm.shards[h%len(sm.shards)]
}

func (sm *ShardManager) Set(key string, value interface{}) int {
	shard := sm.getShard(key)
	sm.mu.Lock()
	defer sm.mu.Unlock()
	shard.Data[key] = value
	shard.Count = len(shard.Data)
	return shard.ID
}

func (sm *ShardManager) Get(key string) (interface{}, int) {
	shard := sm.getShard(key)
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return shard.Data[key], shard.ID
}

func main() {
	sm := NewShardManager(4)
	var ops int64
	go func() { for { time.Sleep(time.Second); atomic.StoreInt64(&ops, 0) } }()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Sharding</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}input,button{padding:10px;margin:5px;border-radius:5px;border:none}input{background:#0f3460;color:#fff}button{background:#3498db;color:#fff;cursor:pointer}.shard{display:inline-block;background:#0f3460;padding:20px;margin:10px;border-radius:10px;min-width:100px;text-align:center}</style></head><body><h1>🔀 Data Sharding</h1><input id="k" placeholder="Key"><input id="v" placeholder="Value"><button onclick="set()">Set</button><button onclick="get()">Get</button><pre id="out"></pre><div id="shards"></div><script>async function load(){const r=await(await fetch('/api/shards')).json();document.getElementById('shards').innerHTML=(r||[]).map(s=>'<div class="shard"><b>Shard '+s.id+'</b><br>'+s.count+' keys</div>').join('')}async function set(){const r=await(await fetch('/api/set?key='+document.getElementById('k').value+'&value='+document.getElementById('v').value,{method:'POST'})).json();document.getElementById('out').textContent=JSON.stringify(r);load()}async function get(){const r=await(await fetch('/api/get?key='+document.getElementById('k').value)).json();document.getElementById('out').textContent=JSON.stringify(r)}load()</script></body></html>`)
	})
	http.HandleFunc("/api/set", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&ops, 1)
		shard := sm.Set(r.URL.Query().Get("key"), r.URL.Query().Get("value"))
		json.NewEncoder(w).Encode(map[string]interface{}{"shard": shard})
	})
	http.HandleFunc("/api/get", func(w http.ResponseWriter, r *http.Request) {
		val, shard := sm.Get(r.URL.Query().Get("key"))
		json.NewEncoder(w).Encode(map[string]interface{}{"value": val, "shard": shard})
	})
	http.HandleFunc("/api/shards", func(w http.ResponseWriter, r *http.Request) {
		sm.mu.RLock(); defer sm.mu.RUnlock()
		json.NewEncoder(w).Encode(sm.shards)
	})
	fmt.Println("🔀 Data Sharding on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
