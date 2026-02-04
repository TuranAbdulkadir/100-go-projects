package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Event struct{ ID int; Title, Start, End string }
type Calendar struct { events map[int]*Event; id int; mu sync.RWMutex }

func (c *Calendar) Add(title, start, end string) *Event {
	c.mu.Lock(); defer c.mu.Unlock(); c.id++
	e := &Event{ID: c.id, Title: title, Start: start, End: end}
	c.events[c.id] = e; return e
}
func (c *Calendar) GetAll() []*Event { c.mu.RLock(); defer c.mu.RUnlock(); r := []*Event{}; for _, e := range c.events { r = append(r, e) }; return r }

func main() {
	cal := &Calendar{events: make(map[int]*Event)}
	cal.Add("Meeting", "2024-01-15 10:00", "2024-01-15 11:00")
	cal.Add("Lunch", "2024-01-15 12:00", "2024-01-15 13:00")
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Calendar</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}input{padding:10px;margin:5px;border:none;border-radius:8px;background:#0f3460;color:#fff}button{padding:10px 20px;border:none;border-radius:8px;background:#2ecc71;color:#fff;cursor:pointer}.event{background:#16213e;padding:15px;margin:10px 0;border-radius:10px;border-left:4px solid #3498db}</style></head><body><h1>📅 Calendar</h1><input id="title" placeholder="Event title"><input id="start" type="datetime-local"><input id="end" type="datetime-local"><button onclick="add()">Add Event</button><div id="events"></div><script>async function load(){const r=await(await fetch('/api/events')).json();document.getElementById('events').innerHTML=(r||[]).map(e=>'<div class="event"><b>'+e.Title+'</b><br>'+e.Start+' → '+e.End+'</div>').join('')}async function add(){await fetch('/api/events?title='+document.getElementById('title').value+'&start='+document.getElementById('start').value+'&end='+document.getElementById('end').value,{method:'POST'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		if r.Method=="POST"{json.NewEncoder(w).Encode(cal.Add(r.URL.Query().Get("title"),r.URL.Query().Get("start"),r.URL.Query().Get("end")))}else{json.NewEncoder(w).Encode(cal.GetAll())}
	})
	fmt.Println("📅 Calendar on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
	_ = time.Now()
}
