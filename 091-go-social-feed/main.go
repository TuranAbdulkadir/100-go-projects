package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Post struct{ ID int; Content string; Likes int; Time time.Time }
type Social struct { posts []Post; id int; mu sync.RWMutex }

func (s *Social) Add(content string) Post {
	s.mu.Lock(); defer s.mu.Unlock(); s.id++
	p := Post{ID: s.id, Content: content, Time: time.Now()}
	s.posts = append([]Post{p}, s.posts...); return p
}
func (s *Social) Like(id int) { s.mu.Lock(); defer s.mu.Unlock(); for i := range s.posts { if s.posts[i].ID == id { s.posts[i].Likes++ } } }
func (s *Social) GetAll() []Post { s.mu.RLock(); defer s.mu.RUnlock(); return s.posts }

func main() {
	social := &Social{}
	social.Add("Hello World! 👋"); social.Add("Go is awesome! 🚀")
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Social</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px;max-width:600px;margin:0 auto}textarea{width:100%;height:80px;padding:10px;border:none;border-radius:10px;background:#0f3460;color:#fff}button{padding:10px 20px;margin:10px 0;border:none;border-radius:8px;background:#3498db;color:#fff;cursor:pointer}.post{background:#16213e;padding:15px;margin:10px 0;border-radius:10px}.like{background:#e74c3c;padding:5px 10px;border:none;border-radius:5px;color:#fff;cursor:pointer}</style></head><body><h1>📱 Social Feed</h1><textarea id="post" placeholder="What's on your mind?"></textarea><button onclick="add()">Post</button><div id="feed"></div><script>async function load(){const r=await(await fetch('/api/posts')).json();document.getElementById('feed').innerHTML=(r||[]).map(p=>'<div class="post"><p>'+p.Content+'</p><button class="like" onclick="like('+p.ID+')">❤️ '+p.Likes+'</button></div>').join('')}async function add(){await fetch('/api/posts?content='+encodeURIComponent(document.getElementById('post').value),{method:'POST'});document.getElementById('post').value='';load()}async function like(id){await fetch('/api/like?id='+id,{method:'POST'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/posts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method=="POST"{json.NewEncoder(w).Encode(social.Add(r.URL.Query().Get("content")))}else{json.NewEncoder(w).Encode(social.GetAll())}
	})
	http.HandleFunc("/api/like", func(w http.ResponseWriter, r *http.Request) { var id int; fmt.Sscanf(r.URL.Query().Get("id"), "%d", &id); social.Like(id); json.NewEncoder(w).Encode(map[string]string{"status":"ok"}) })
	fmt.Println("📱 Social Feed on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
