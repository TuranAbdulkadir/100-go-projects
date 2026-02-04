package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Recipe struct{ ID int; Name, Desc string; Ingredients []string; Steps []string }
type Recipes struct { recipes map[int]*Recipe; id int; mu sync.RWMutex }

func (r *Recipes) Add(name, desc string, ing, steps []string) *Recipe {
	r.mu.Lock(); defer r.mu.Unlock(); r.id++
	rec := &Recipe{ID: r.id, Name: name, Desc: desc, Ingredients: ing, Steps: steps}
	r.recipes[r.id] = rec; return rec
}
func (r *Recipes) GetAll() []*Recipe { r.mu.RLock(); defer r.mu.RUnlock(); res := []*Recipe{}; for _, rec := range r.recipes { res = append(res, rec) }; return res }

func main() {
	recipes := &Recipes{recipes: make(map[int]*Recipe)}
	recipes.Add("Pasta", "Classic Italian", []string{"Pasta", "Tomato Sauce", "Cheese"}, []string{"Boil pasta", "Add sauce", "Serve"})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Recipes</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}.recipe{background:#16213e;padding:20px;margin:15px 0;border-radius:10px}.ing{background:#0f3460;display:inline-block;padding:5px 10px;margin:3px;border-radius:5px;font-size:12px}</style></head><body><h1>🍳 Recipes</h1><div id="recipes"></div><script>async function load(){const r=await(await fetch('/api/recipes')).json();document.getElementById('recipes').innerHTML=(r||[]).map(rec=>'<div class="recipe"><h2>'+rec.Name+'</h2><p>'+rec.Desc+'</p><div>'+(rec.Ingredients||[]).map(i=>'<span class="ing">'+i+'</span>').join('')+'</div><ol>'+(rec.Steps||[]).map(s=>'<li>'+s+'</li>').join('')+'</ol></div>').join('')}load()</script></body></html>`)
	})
	http.HandleFunc("/api/recipes", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(recipes.GetAll()) })
	fmt.Println("🍳 Recipes on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
