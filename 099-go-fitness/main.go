package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Workout struct{ ID int; Name string; Exercises []Exercise }
type Exercise struct{ Name string; Sets, Reps int }
type Fitness struct { workouts map[int]*Workout; id int; mu sync.RWMutex }

func (f *Fitness) Add(name string, exs []Exercise) *Workout {
	f.mu.Lock(); defer f.mu.Unlock(); f.id++
	w := &Workout{ID: f.id, Name: name, Exercises: exs}
	f.workouts[f.id] = w; return w
}
func (f *Fitness) GetAll() []*Workout { f.mu.RLock(); defer f.mu.RUnlock(); r := []*Workout{}; for _, w := range f.workouts { r = append(r, w) }; return r }

func main() {
	fitness := &Fitness{workouts: make(map[int]*Workout)}
	fitness.Add("Full Body", []Exercise{{"Push-ups", 3, 15}, {"Squats", 3, 20}, {"Plank", 3, 30}})
	fitness.Add("Upper Body", []Exercise{{"Pull-ups", 4, 10}, {"Dips", 3, 12}})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Fitness</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}.workout{background:#16213e;padding:20px;margin:15px 0;border-radius:10px}.ex{background:#0f3460;padding:10px;margin:5px 0;border-radius:5px}</style></head><body><h1>💪 Fitness Tracker</h1><div id="workouts"></div><script>async function load(){const r=await(await fetch('/api/workouts')).json();document.getElementById('workouts').innerHTML=(r||[]).map(w=>'<div class="workout"><h2>'+w.Name+'</h2>'+(w.Exercises||[]).map(e=>'<div class="ex">'+e.Name+': '+e.Sets+'x'+e.Reps+'</div>').join('')+'</div>').join('')}load()</script></body></html>`)
	})
	http.HandleFunc("/api/workouts", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(fitness.GetAll()) })
	fmt.Println("💪 Fitness on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
