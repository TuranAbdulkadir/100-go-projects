package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Message struct{ ID int; From, To, Text string; Time time.Time }
type Chat struct { messages []Message; id int; mu sync.RWMutex }

func (c *Chat) Send(from, to, text string) Message {
	c.mu.Lock(); defer c.mu.Unlock(); c.id++
	m := Message{ID: c.id, From: from, To: to, Text: text, Time: time.Now()}
	c.messages = append(c.messages, m); return m
}
func (c *Chat) GetAll() []Message { c.mu.RLock(); defer c.mu.RUnlock(); return c.messages }

func main() {
	chat := &Chat{}
	chat.Send("Alice", "Bob", "Hey there!"); chat.Send("Bob", "Alice", "Hi Alice!")
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Chat</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px;max-width:600px;margin:0 auto}input{width:70%;padding:10px;border:none;border-radius:8px;background:#0f3460;color:#fff}button{padding:10px 20px;border:none;border-radius:8px;background:#9b59b6;color:#fff;cursor:pointer}.msg{background:#16213e;padding:10px 15px;margin:5px 0;border-radius:10px}.from{font-weight:bold;color:#3498db}</style></head><body><h1>💬 Chat</h1><div id="msgs"></div><input id="name" placeholder="Your name" style="width:20%"><input id="msg" placeholder="Message"><button onclick="send()">Send</button><script>async function load(){const r=await(await fetch('/api/messages')).json();document.getElementById('msgs').innerHTML=(r||[]).map(m=>'<div class="msg"><span class="from">'+m.From+':</span> '+m.Text+'</div>').join('')}async function send(){await fetch('/api/send?from='+document.getElementById('name').value+'&text='+encodeURIComponent(document.getElementById('msg').value),{method:'POST'});document.getElementById('msg').value='';load()}load();setInterval(load,2000)</script></body></html>`)
	})
	http.HandleFunc("/api/messages", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(chat.GetAll()) })
	http.HandleFunc("/api/send", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(chat.Send(r.URL.Query().Get("from"), "all", r.URL.Query().Get("text"))) })
	fmt.Println("💬 Chat on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
