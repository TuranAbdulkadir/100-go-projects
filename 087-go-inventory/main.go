package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Item struct{ ID, Name string; Stats map[string]int }
type Inventory struct {
	items map[string]*Item
	mu    sync.RWMutex
}

func (i *Inventory) Add(item *Item) { i.mu.Lock(); defer i.mu.Unlock(); i.items[item.ID] = item }
func (i *Inventory) Remove(id string) { i.mu.Lock(); defer i.mu.Unlock(); delete(i.items, id) }
func (i *Inventory) GetAll() []*Item { i.mu.RLock(); defer i.mu.RUnlock(); r := []*Item{}; for _, it := range i.items { r = append(r, it) }; return r }

func main() {
	inv := &Inventory{items: make(map[string]*Item)}
	inv.Add(&Item{ID: "sword", Name: "Iron Sword", Stats: map[string]int{"atk": 10}})
	inv.Add(&Item{ID: "shield", Name: "Wooden Shield", Stats: map[string]int{"def": 5}})
	inv.Add(&Item{ID: "potion", Name: "Health Potion", Stats: map[string]int{"heal": 50}})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Inventory</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}.item{background:#0f3460;padding:15px;margin:10px;border-radius:8px;display:inline-block;min-width:150px}button{padding:5px 10px;margin-top:5px;border:none;border-radius:5px;background:#e74c3c;color:#fff;cursor:pointer}.stats{font-size:12px;color:#888}</style></head><body><h1>🎒 Inventory System</h1><button onclick="add()">Add Random Item</button><div id="items"></div><script>async function load(){const r=await(await fetch('/api/items')).json();document.getElementById('items').innerHTML=(r||[]).map(i=>'<div class="item"><b>'+i.Name+'</b><div class="stats">'+Object.entries(i.Stats||{}).map(([k,v])=>k+':'+v).join(' ')+'</div><button onclick="remove(\''+i.ID+'\')">Drop</button></div>').join('')}async function add(){const items=['Dagger','Bow','Staff','Helmet','Boots'];const n=items[Math.floor(Math.random()*items.length)];await fetch('/api/items?id='+n.toLowerCase()+'&name='+n+'&atk='+(Math.floor(Math.random()*20)+1),{method:'POST'});load()}async function remove(id){await fetch('/api/items/'+id,{method:'DELETE'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			inv.Add(&Item{ID: r.URL.Query().Get("id"), Name: r.URL.Query().Get("name"), Stats: map[string]int{"atk": 10}})
			json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		} else { json.NewEncoder(w).Encode(inv.GetAll()) }
	})
	http.HandleFunc("/api/items/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "DELETE" { inv.Remove(r.URL.Path[len("/api/items/"):]); json.NewEncoder(w).Encode(map[string]string{"status": "ok"}) }
	})
	fmt.Println("🎒 Inventory on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
