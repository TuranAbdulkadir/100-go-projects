package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Note struct{ ID int; Title, Content string; Tags []string; Time time.Time }
type Notes struct { notes map[int]*Note; id int; mu sync.RWMutex }

func (n *Notes) Add(title, content string, tags []string) *Note {
	n.mu.Lock(); defer n.mu.Unlock(); n.id++
	note := &Note{ID: n.id, Title: title, Content: content, Tags: tags, Time: time.Now()}
	n.notes[n.id] = note; return note
}
func (n *Notes) GetAll() []*Note { n.mu.RLock(); defer n.mu.RUnlock(); r := []*Note{}; for _, note := range n.notes { r = append(r, note) }; return r }
func (n *Notes) Delete(id int) { n.mu.Lock(); defer n.mu.Unlock(); delete(n.notes, id) }

func main() {
	notes := &Notes{notes: make(map[int]*Note)}
	notes.Add("Welcome", "Your first note!", []string{"intro"})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Notes</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}input,textarea{width:100%;padding:10px;margin:5px 0;border:none;border-radius:8px;background:#0f3460;color:#fff;box-sizing:border-box}button{padding:10px 20px;margin:5px;border:none;border-radius:8px;background:#f39c12;color:#fff;cursor:pointer}.note{background:#16213e;padding:15px;margin:10px 0;border-radius:10px}.tag{background:#9b59b6;padding:3px 8px;border-radius:5px;font-size:12px;margin-right:5px}.del{background:#e74c3c;float:right}</style></head><body><h1>📝 Notes App</h1><input id="title" placeholder="Title"><textarea id="content" placeholder="Content"></textarea><input id="tags" placeholder="Tags (comma sep)"><button onclick="add()">Add Note</button><div id="notes"></div><script>async function load(){const r=await(await fetch('/api/notes')).json();document.getElementById('notes').innerHTML=(r||[]).map(n=>'<div class="note"><button class="del" onclick="del('+n.ID+')">×</button><h3>'+n.Title+'</h3><p>'+n.Content+'</p><div>'+(n.Tags||[]).map(t=>'<span class="tag">'+t+'</span>').join('')+'</div></div>').join('')}async function add(){await fetch('/api/notes?title='+encodeURIComponent(document.getElementById('title').value)+'&content='+encodeURIComponent(document.getElementById('content').value)+'&tags='+document.getElementById('tags').value,{method:'POST'});load()}async function del(id){await fetch('/api/notes/'+id,{method:'DELETE'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/notes", func(w http.ResponseWriter, r *http.Request) {
		if r.Method=="POST"{t:=r.URL.Query().Get("tags");var tags[]string;if t!=""{tags=[]string{t}};json.NewEncoder(w).Encode(notes.Add(r.URL.Query().Get("title"),r.URL.Query().Get("content"),tags))}else{json.NewEncoder(w).Encode(notes.GetAll())}
	})
	http.HandleFunc("/api/notes/", func(w http.ResponseWriter, r *http.Request) { if r.Method=="DELETE"{var id int;fmt.Sscanf(r.URL.Path[len("/api/notes/"):],"d",&id);notes.Delete(id)};json.NewEncoder(w).Encode(map[string]string{"status":"ok"}) })
	fmt.Println("📝 Notes App on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
