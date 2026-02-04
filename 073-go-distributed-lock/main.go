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

type Lock struct {
	Key     string    `json:"key"`
	Owner   string    `json:"owner"`
	Expires time.Time `json:"expires"`
}

type LockManager struct {
	locks map[string]*Lock
	mu    sync.RWMutex
}

func NewLockManager() *LockManager {
	lm := &LockManager{locks: make(map[string]*Lock)}
	go func() {
		for { time.Sleep(time.Second); lm.cleanup() }
	}()
	return lm
}

func (lm *LockManager) cleanup() {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	for k, l := range lm.locks {
		if time.Now().After(l.Expires) { delete(lm.locks, k) }
	}
}

func (lm *LockManager) Acquire(key, owner string, ttl int) bool {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	if l, ok := lm.locks[key]; ok && time.Now().Before(l.Expires) { return false }
	lm.locks[key] = &Lock{Key: key, Owner: owner, Expires: time.Now().Add(time.Duration(ttl) * time.Second)}
	return true
}

func (lm *LockManager) Release(key, owner string) bool {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	if l, ok := lm.locks[key]; ok && l.Owner == owner { delete(lm.locks, key); return true }
	return false
}

func main() {
	lm := NewLockManager()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Locks</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}input,button{padding:10px;margin:5px;border-radius:5px;border:none}input{background:#0f3460;color:#fff}button{background:#e74c3c;color:#fff;cursor:pointer}.lock{background:#0f3460;padding:10px;margin:5px;border-radius:5px}</style></head><body><h1>🔒 Distributed Locks</h1><input id="k" placeholder="Key" value="resource1"><input id="o" placeholder="Owner" value="client1"><button onclick="acquire()">Acquire</button><button onclick="release()">Release</button><div id="locks"></div><script>async function load(){const r=await(await fetch('/api/locks')).json();document.getElementById('locks').innerHTML=(r||[]).map(l=>'<div class="lock">'+l.key+' → '+l.owner+'</div>').join('')}async function acquire(){await fetch('/api/acquire?key='+document.getElementById('k').value+'&owner='+document.getElementById('o').value,{method:'POST'});load()}async function release(){await fetch('/api/release?key='+document.getElementById('k').value+'&owner='+document.getElementById('o').value,{method:'POST'});load()}load();setInterval(load,1000)</script></body></html>`)
	})
	http.HandleFunc("/api/acquire", func(w http.ResponseWriter, r *http.Request) {
		ok := lm.Acquire(r.URL.Query().Get("key"), r.URL.Query().Get("owner"), 30)
		json.NewEncoder(w).Encode(map[string]bool{"acquired": ok})
	})
	http.HandleFunc("/api/release", func(w http.ResponseWriter, r *http.Request) {
		ok := lm.Release(r.URL.Query().Get("key"), r.URL.Query().Get("owner"))
		json.NewEncoder(w).Encode(map[string]bool{"released": ok})
	})
	http.HandleFunc("/api/locks", func(w http.ResponseWriter, r *http.Request) {
		lm.mu.RLock(); defer lm.mu.RUnlock()
		locks := make([]*Lock, 0); for _, l := range lm.locks { locks = append(locks, l) }
		json.NewEncoder(w).Encode(locks)
	})
	fmt.Println("🔒 Distributed Locks on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
	_ = rand.Int()
}
