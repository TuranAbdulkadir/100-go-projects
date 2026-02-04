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

type Replica struct {
	ID     int                    `json:"id"`
	Data   map[string]interface{} `json:"data"`
	Synced bool                   `json:"synced"`
}

type Replicator struct {
	primary  *Replica
	replicas []*Replica
	mu       sync.RWMutex
}

func NewReplicator() *Replicator {
	r := &Replicator{primary: &Replica{ID: 0, Data: make(map[string]interface{}), Synced: true}}
	for i := 1; i <= 3; i++ {
		r.replicas = append(r.replicas, &Replica{ID: i, Data: make(map[string]interface{}), Synced: true})
	}
	return r
}

func (r *Replicator) Write(key string, value interface{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.primary.Data[key] = value
	for _, rep := range r.replicas { rep.Synced = false }
	go r.sync()
}

func (r *Replicator) sync() {
	time.Sleep(500 * time.Millisecond)
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, rep := range r.replicas {
		for k, v := range r.primary.Data { rep.Data[k] = v }
		rep.Synced = true
	}
}

func (r *Replicator) Read(key string) interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.primary.Data[key]
}

func main() {
	repl := NewReplicator()
	var writes int64
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Replication</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}input,button{padding:10px;margin:5px;border-radius:5px;border:none}input{background:#0f3460;color:#fff}button{background:#2ecc71;color:#fff;cursor:pointer}.replica{display:inline-block;background:#0f3460;padding:20px;margin:10px;border-radius:10px;min-width:120px}.synced{border:2px solid #2ecc71}.unsynced{border:2px solid #e74c3c}</style></head><body><h1>🔄 Data Replication</h1><input id="k" placeholder="Key"><input id="v" placeholder="Value"><button onclick="write()">Write</button><div id="replicas"></div><script>async function load(){const r=await(await fetch('/api/status')).json();document.getElementById('replicas').innerHTML='<div class="replica synced"><b>Primary</b><br>'+Object.keys(r.primary.data||{}).length+' keys</div>'+r.replicas.map(rep=>'<div class="replica '+(rep.synced?'synced':'unsynced')+'"><b>Replica '+rep.id+'</b><br>'+(rep.synced?'Synced':'Syncing...')+'</div>').join('')}async function write(){await fetch('/api/write?key='+document.getElementById('k').value+'&value='+document.getElementById('v').value,{method:'POST'});load()}load();setInterval(load,500)</script></body></html>`)
	})
	http.HandleFunc("/api/write", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&writes, 1)
		repl.Write(r.URL.Query().Get("key"), r.URL.Query().Get("value"))
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	http.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		repl.mu.RLock(); defer repl.mu.RUnlock()
		json.NewEncoder(w).Encode(map[string]interface{}{"primary": repl.primary, "replicas": repl.replicas})
	})
	fmt.Println("🔄 Data Replication on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
