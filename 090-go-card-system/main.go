package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
)

type Card struct{ Suit, Value string }
type Deck struct { cards []Card; mu sync.Mutex }

func NewDeck() *Deck {
	suits := []string{"♠", "♥", "♦", "♣"}
	values := []string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}
	d := &Deck{}
	for _, s := range suits { for _, v := range values { d.cards = append(d.cards, Card{s, v}) } }
	return d
}

func (d *Deck) Shuffle() { d.mu.Lock(); defer d.mu.Unlock(); rand.Shuffle(len(d.cards), func(i, j int) { d.cards[i], d.cards[j] = d.cards[j], d.cards[i] }) }
func (d *Deck) Draw() *Card { d.mu.Lock(); defer d.mu.Unlock(); if len(d.cards) == 0 { return nil }; c := d.cards[0]; d.cards = d.cards[1:]; return &c }
func (d *Deck) Count() int { d.mu.Lock(); defer d.mu.Unlock(); return len(d.cards) }

func main() {
	deck := NewDeck()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Cards</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}button{padding:15px 30px;margin:10px;border:none;border-radius:10px;background:#e74c3c;color:#fff;cursor:pointer;font-size:16px}.card{display:inline-block;background:#fff;color:#000;padding:30px;margin:10px;border-radius:10px;font-size:30px;min-width:60px;text-align:center}.red{color:#e74c3c}</style></head><body><h1>🃏 Card System</h1><button onclick="shuffle()">Shuffle</button><button onclick="draw()">Draw</button><button onclick="reset()">New Deck</button><p>Cards: <span id="count">52</span></p><div id="hand"></div><script>let hand=[];async function update(){const r=await(await fetch('/api/deck')).json();document.getElementById('count').textContent=r.count}async function shuffle(){await fetch('/api/shuffle',{method:'POST'});update()}async function draw(){const r=await(await fetch('/api/draw',{method:'POST'})).json();if(r.card)hand.push(r.card);document.getElementById('hand').innerHTML=hand.map(c=>'<div class="card'+(c.Suit=='♥'||c.Suit=='♦'?' red':'')+'">'+c.Value+c.Suit+'</div>').join('');update()}async function reset(){hand=[];await fetch('/api/reset',{method:'POST'});document.getElementById('hand').innerHTML='';update()}update()</script></body></html>`)
	})
	http.HandleFunc("/api/deck", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(map[string]int{"count": deck.Count()}) })
	http.HandleFunc("/api/shuffle", func(w http.ResponseWriter, r *http.Request) { deck.Shuffle(); json.NewEncoder(w).Encode(map[string]string{"status": "ok"}) })
	http.HandleFunc("/api/draw", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(map[string]interface{}{"card": deck.Draw()}) })
	http.HandleFunc("/api/reset", func(w http.ResponseWriter, r *http.Request) { deck = NewDeck(); json.NewEncoder(w).Encode(map[string]string{"status": "ok"}) })
	fmt.Println("🃏 Card System on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
