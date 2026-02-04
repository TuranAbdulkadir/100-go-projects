package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Quote struct{ ID int; Text, Author string }
type Quotes struct { quotes []Quote; id int; mu sync.RWMutex }

func (q *Quotes) Add(text, author string) Quote {
	q.mu.Lock(); defer q.mu.Unlock(); q.id++
	quote := Quote{ID: q.id, Text: text, Author: author}
	q.quotes = append(q.quotes, quote); return quote
}
func (q *Quotes) Random() Quote { q.mu.RLock(); defer q.mu.RUnlock(); if len(q.quotes) == 0 { return Quote{} }; return q.quotes[time.Now().Unix()%int64(len(q.quotes))] }
func (q *Quotes) GetAll() []Quote { q.mu.RLock(); defer q.mu.RUnlock(); return q.quotes }

func main() {
	quotes := &Quotes{}
	quotes.Add("The only way to do great work is to love what you do.", "Steve Jobs")
	quotes.Add("Talk is cheap. Show me the code.", "Linus Torvalds")
	quotes.Add("Simplicity is the ultimate sophistication.", "Leonardo da Vinci")
	quotes.Add("First, solve the problem. Then, write the code.", "John Johnson")
	quotes.Add("Code is like humor. When you have to explain it, it's bad.", "Cory House")
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Quotes</title><style>body{font-family:Georgia;background:linear-gradient(135deg,#1a1a2e,#16213e);color:#eee;padding:60px;min-height:100vh;display:flex;flex-direction:column;align-items:center;justify-content:center}.quote{font-size:28px;font-style:italic;max-width:600px;text-align:center;line-height:1.6}.author{color:#f39c12;margin-top:20px;font-size:18px}button{margin-top:30px;padding:15px 30px;border:none;border-radius:30px;background:#e74c3c;color:#fff;font-size:16px;cursor:pointer}</style></head><body><div class="quote" id="quote"></div><div class="author" id="author"></div><button onclick="load()">New Quote ✨</button><script>async function load(){const r=await(await fetch('/api/random')).json();document.getElementById('quote').textContent='"'+r.Text+'"';document.getElementById('author').textContent='— '+r.Author}load()</script></body></html>`)
	})
	http.HandleFunc("/api/random", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(quotes.Random()) })
	http.HandleFunc("/api/quotes", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(quotes.GetAll()) })
	fmt.Println("✨ Quotes on http://localhost:8080")
	fmt.Println("\n🎉 Congratulations! Project 100 of 100 complete!")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
