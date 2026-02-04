package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Event struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
	Data string `json:"data"`
	Time time.Time `json:"time"`
}

type EventStore struct {
	events []Event
	subs   []chan Event
	mu     sync.RWMutex
	id     int
}

func (es *EventStore) Append(etype, data string) Event {
	es.mu.Lock()
	defer es.mu.Unlock()
	es.id++
	e := Event{ID: es.id, Type: etype, Data: data, Time: time.Now()}
	es.events = append(es.events, e)
	for _, ch := range es.subs { select { case ch <- e: default: } }
	return e
}

func (es *EventStore) Subscribe() chan Event {
	es.mu.Lock()
	defer es.mu.Unlock()
	ch := make(chan Event, 10)
	es.subs = append(es.subs, ch)
	return ch
}

func (es *EventStore) GetAll() []Event {
	es.mu.RLock()
	defer es.mu.RUnlock()
	return es.events
}

func main() {
	store := &EventStore{}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Events</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}input,button{padding:10px;margin:5px;border-radius:5px;border:none}input{background:#0f3460;color:#fff}button{background:#16a085;color:#fff;cursor:pointer}.event{background:#0f3460;padding:10px;margin:5px;border-radius:5px}</style></head><body><h1>📝 Event Sourcing</h1><input id="t" placeholder="Type"><input id="d" placeholder="Data"><button onclick="add()">Add Event</button><div id="events"></div><script>async function load(){const r=await(await fetch('/api/events')).json();document.getElementById('events').innerHTML=(r||[]).reverse().map(e=>'<div class="event">#'+e.id+' ['+e.type+'] '+e.data+'</div>').join('')}async function add(){await fetch('/api/events?type='+document.getElementById('t').value+'&data='+document.getElementById('d').value,{method:'POST'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			e := store.Append(r.URL.Query().Get("type"), r.URL.Query().Get("data"))
			json.NewEncoder(w).Encode(e)
		} else {
			json.NewEncoder(w).Encode(store.GetAll())
		}
	})
	fmt.Println("📝 Event Sourcing on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
