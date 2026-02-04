package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Poll struct{ ID int; Question string; Options []string; Votes map[int]int }
type Polls struct { polls map[int]*Poll; id int; mu sync.RWMutex }

func (p *Polls) Create(q string, opts []string) *Poll {
	p.mu.Lock(); defer p.mu.Unlock(); p.id++
	poll := &Poll{ID: p.id, Question: q, Options: opts, Votes: make(map[int]int)}
	p.polls[p.id] = poll; return poll
}
func (p *Polls) Vote(pollID, optIdx int) { p.mu.Lock(); defer p.mu.Unlock(); if poll, ok := p.polls[pollID]; ok { poll.Votes[optIdx]++ } }
func (p *Polls) GetAll() []*Poll { p.mu.RLock(); defer p.mu.RUnlock(); r := []*Poll{}; for _, poll := range p.polls { r = append(r, poll) }; return r }

func main() {
	polls := &Polls{polls: make(map[int]*Poll)}
	polls.Create("Best programming language?", []string{"Go", "Python", "JavaScript", "Rust"})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Polls</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}.poll{background:#16213e;padding:20px;margin:15px 0;border-radius:10px}.opt{background:#0f3460;padding:10px;margin:5px 0;border-radius:5px;cursor:pointer}.opt:hover{background:#3498db}.bar{height:8px;background:#3498db;border-radius:4px;margin-top:5px}</style></head><body><h1>📊 Polls</h1><div id="polls"></div><script>async function load(){const r=await(await fetch('/api/polls')).json();const total=opt=>Object.values(opt.Votes||{}).reduce((a,b)=>a+b,0)||1;document.getElementById('polls').innerHTML=(r||[]).map(p=>'<div class="poll"><h3>'+p.Question+'</h3>'+p.Options.map((o,i)=>'<div class="opt" onclick="vote('+p.ID+','+i+')">'+o+' ('+(p.Votes[i]||0)+' votes)<div class="bar" style="width:'+((p.Votes[i]||0)/total(p)*100)+'%"></div></div>').join('')+'</div>').join('')}async function vote(id,opt){await fetch('/api/vote?poll='+id+'&opt='+opt,{method:'POST'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/polls", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(polls.GetAll()) })
	http.HandleFunc("/api/vote", func(w http.ResponseWriter, r *http.Request) { var p,o int; fmt.Sscanf(r.URL.Query().Get("poll"), "%d", &p); fmt.Sscanf(r.URL.Query().Get("opt"), "%d", &o); polls.Vote(p,o); json.NewEncoder(w).Encode(map[string]string{"status":"ok"}) })
	fmt.Println("📊 Polls on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
