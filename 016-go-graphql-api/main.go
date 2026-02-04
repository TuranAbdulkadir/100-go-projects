package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Schema types
type Schema struct {
	Query    *Object `json:"query"`
	Mutation *Object `json:"mutation,omitempty"`
}

type Object struct {
	Name   string            `json:"name"`
	Fields map[string]*Field `json:"fields"`
}

type Field struct {
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Args     map[string]string `json:"args,omitempty"`
	Resolver func(args map[string]interface{}) interface{}
}

// Data models
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Posts     []*Post   `json:"posts,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type Post struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	AuthorID  int       `json:"authorId"`
	Author    *User     `json:"author,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// DataStore holds sample data
type DataStore struct {
	Users  map[int]*User
	Posts  map[int]*Post
	NextID int
	mu     sync.RWMutex
}

// NewDataStore creates a data store with sample data
func NewDataStore() *DataStore {
	ds := &DataStore{
		Users:  make(map[int]*User),
		Posts:  make(map[int]*Post),
		NextID: 1,
	}

	// Add sample users
	ds.Users[1] = &User{ID: 1, Name: "John Doe", Email: "john@example.com", CreatedAt: time.Now()}
	ds.Users[2] = &User{ID: 2, Name: "Jane Smith", Email: "jane@example.com", CreatedAt: time.Now()}
	ds.Users[3] = &User{ID: 3, Name: "Bob Wilson", Email: "bob@example.com", CreatedAt: time.Now()}

	// Add sample posts
	ds.Posts[1] = &Post{ID: 1, Title: "Hello World", Content: "My first post", AuthorID: 1, CreatedAt: time.Now()}
	ds.Posts[2] = &Post{ID: 2, Title: "GraphQL is awesome", Content: "Learn how to build APIs", AuthorID: 1, CreatedAt: time.Now()}
	ds.Posts[3] = &Post{ID: 3, Title: "Go Programming", Content: "Tips and tricks", AuthorID: 2, CreatedAt: time.Now()}
	ds.NextID = 4

	return ds
}

// GraphQL Request/Response
type GraphQLRequest struct {
	Query         string                 `json:"query"`
	Variables     map[string]interface{} `json:"variables,omitempty"`
	OperationName string                 `json:"operationName,omitempty"`
}

type GraphQLResponse struct {
	Data   interface{}            `json:"data,omitempty"`
	Errors []map[string]string    `json:"errors,omitempty"`
}

// GraphQL Server
type GraphQLServer struct {
	store *DataStore
}

func NewGraphQLServer(store *DataStore) *GraphQLServer {
	return &GraphQLServer{store: store}
}

// Execute handles GraphQL queries
func (s *GraphQLServer) Execute(req GraphQLRequest) GraphQLResponse {
	query := strings.TrimSpace(req.Query)

	// Simple introspection
	if strings.Contains(query, "__schema") || strings.Contains(query, "__type") {
		return s.handleIntrospection()
	}

	// Parse and execute query
	if strings.HasPrefix(query, "query") || strings.HasPrefix(query, "{") {
		return s.handleQuery(query, req.Variables)
	}

	if strings.HasPrefix(query, "mutation") {
		return s.handleMutation(query, req.Variables)
	}

	return GraphQLResponse{
		Errors: []map[string]string{{"message": "Invalid query"}},
	}
}

func (s *GraphQLServer) handleQuery(query string, vars map[string]interface{}) GraphQLResponse {
	data := make(map[string]interface{})

	// Handle users query
	if strings.Contains(query, "users") {
		s.store.mu.RLock()
		users := make([]*User, 0)
		for _, u := range s.store.Users {
			user := *u
			user.Posts = s.getUserPosts(u.ID)
			users = append(users, &user)
		}
		s.store.mu.RUnlock()
		data["users"] = users
	}

	// Handle user(id) query
	if strings.Contains(query, "user(") {
		id := extractIntArg(query, "id", vars)
		if id > 0 {
			s.store.mu.RLock()
			if user, ok := s.store.Users[id]; ok {
				u := *user
				u.Posts = s.getUserPosts(id)
				data["user"] = &u
			} else {
				data["user"] = nil
			}
			s.store.mu.RUnlock()
		}
	}

	// Handle posts query
	if strings.Contains(query, "posts") && !strings.Contains(query, "posts:") {
		s.store.mu.RLock()
		posts := make([]*Post, 0)
		for _, p := range s.store.Posts {
			post := *p
			if author, ok := s.store.Users[p.AuthorID]; ok {
				post.Author = author
			}
			posts = append(posts, &post)
		}
		s.store.mu.RUnlock()
		data["posts"] = posts
	}

	// Handle post(id) query
	if strings.Contains(query, "post(") {
		id := extractIntArg(query, "id", vars)
		if id > 0 {
			s.store.mu.RLock()
			if post, ok := s.store.Posts[id]; ok {
				p := *post
				if author, ok := s.store.Users[post.AuthorID]; ok {
					p.Author = author
				}
				data["post"] = &p
			} else {
				data["post"] = nil
			}
			s.store.mu.RUnlock()
		}
	}

	return GraphQLResponse{Data: data}
}

func (s *GraphQLServer) handleMutation(query string, vars map[string]interface{}) GraphQLResponse {
	data := make(map[string]interface{})

	// createUser mutation
	if strings.Contains(query, "createUser") {
		name := extractStringArg(query, "name", vars)
		email := extractStringArg(query, "email", vars)

		if name != "" && email != "" {
			s.store.mu.Lock()
			id := s.store.NextID
			s.store.NextID++
			user := &User{
				ID:        id,
				Name:      name,
				Email:     email,
				CreatedAt: time.Now(),
			}
			s.store.Users[id] = user
			s.store.mu.Unlock()
			data["createUser"] = user
		}
	}

	// createPost mutation
	if strings.Contains(query, "createPost") {
		title := extractStringArg(query, "title", vars)
		content := extractStringArg(query, "content", vars)
		authorID := extractIntArg(query, "authorId", vars)

		if title != "" && authorID > 0 {
			s.store.mu.Lock()
			id := s.store.NextID
			s.store.NextID++
			post := &Post{
				ID:        id,
				Title:     title,
				Content:   content,
				AuthorID:  authorID,
				CreatedAt: time.Now(),
			}
			s.store.Posts[id] = post
			if author, ok := s.store.Users[authorID]; ok {
				post.Author = author
			}
			s.store.mu.Unlock()
			data["createPost"] = post
		}
	}

	// deletePost mutation
	if strings.Contains(query, "deletePost") {
		id := extractIntArg(query, "id", vars)
		if id > 0 {
			s.store.mu.Lock()
			if _, ok := s.store.Posts[id]; ok {
				delete(s.store.Posts, id)
				data["deletePost"] = true
			} else {
				data["deletePost"] = false
			}
			s.store.mu.Unlock()
		}
	}

	return GraphQLResponse{Data: data}
}

func (s *GraphQLServer) getUserPosts(userID int) []*Post {
	posts := make([]*Post, 0)
	for _, p := range s.store.Posts {
		if p.AuthorID == userID {
			posts = append(posts, p)
		}
	}
	return posts
}

func (s *GraphQLServer) handleIntrospection() GraphQLResponse {
	schema := map[string]interface{}{
		"queryType": map[string]string{"name": "Query"},
		"mutationType": map[string]string{"name": "Mutation"},
		"types": []map[string]interface{}{
			{"name": "Query", "kind": "OBJECT"},
			{"name": "Mutation", "kind": "OBJECT"},
			{"name": "User", "kind": "OBJECT"},
			{"name": "Post", "kind": "OBJECT"},
		},
	}
	return GraphQLResponse{Data: map[string]interface{}{"__schema": schema}}
}

func extractIntArg(query, name string, vars map[string]interface{}) int {
	// Check variables first
	if vars != nil {
		if v, ok := vars[name]; ok {
			switch val := v.(type) {
			case float64:
				return int(val)
			case int:
				return val
			}
		}
	}

	// Extract from query string
	pattern := name + ":"
	if idx := strings.Index(query, pattern); idx != -1 {
		start := idx + len(pattern)
		end := start
		for end < len(query) {
			c := query[end]
			if c >= '0' && c <= '9' {
				end++
			} else {
				break
			}
		}
		if num, err := strconv.Atoi(strings.TrimSpace(query[start:end])); err == nil {
			return num
		}
	}
	return 0
}

func extractStringArg(query, name string, vars map[string]interface{}) string {
	// Check variables first
	if vars != nil {
		if v, ok := vars[name]; ok {
			if val, ok := v.(string); ok {
				return val
			}
		}
	}

	// Extract from query string
	pattern := name + ":"
	if idx := strings.Index(query, pattern); idx != -1 {
		start := idx + len(pattern)
		// Skip whitespace
		for start < len(query) && query[start] == ' ' {
			start++
		}
		if start < len(query) && query[start] == '"' {
			start++
			end := strings.Index(query[start:], "\"")
			if end > 0 {
				return query[start : start+end]
			}
		}
	}
	return ""
}

// HTTP Handler
func (s *GraphQLServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	if r.URL.Path == "/" {
		s.handlePlayground(w, r)
		return
	}

	if r.URL.Path != "/graphql" {
		http.NotFound(w, r)
		return
	}

	var req GraphQLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(GraphQLResponse{
			Errors: []map[string]string{{"message": "Invalid JSON"}},
		})
		return
	}

	resp := s.Execute(req)
	json.NewEncoder(w).Encode(resp)
}

func (s *GraphQLServer) handlePlayground(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
    <title>GraphQL Playground</title>
    <style>
        body { font-family: monospace; max-width: 1200px; margin: 50px auto; padding: 20px; background: #1a1a2e; color: #eee; }
        h1 { color: #e94560; }
        textarea { width: 100%%; height: 200px; background: #16213e; color: #eee; border: 1px solid #e94560; padding: 15px; font-family: monospace; }
        button { background: #e94560; color: white; border: none; padding: 15px 30px; cursor: pointer; font-size: 16px; margin: 10px 0; }
        #result { background: #16213e; padding: 20px; margin-top: 20px; white-space: pre-wrap; border-left: 3px solid #e94560; }
        .examples { background: #16213e; padding: 15px; margin: 20px 0; }
        .examples button { background: #0f3460; margin: 5px; padding: 8px 15px; }
    </style>
</head>
<body>
    <h1>🚀 GraphQL Playground</h1>
    
    <div class="examples">
        <strong>Examples:</strong>
        <button onclick="setQuery('query { users { id name email posts { title } } }')">Get Users</button>
        <button onclick="setQuery('query { user(id: 1) { name posts { title } } }')">Get User</button>
        <button onclick="setQuery('query { posts { id title author { name } } }')">Get Posts</button>
        <button onclick="setQuery('mutation { createUser(name: \"Alice\", email: \"alice@test.com\") { id name } }')">Create User</button>
        <button onclick="setQuery('mutation { createPost(title: \"New Post\", content: \"Hello\", authorId: 1) { id title } }')">Create Post</button>
    </div>
    
    <textarea id="query">query {
  users {
    id
    name
    email
    posts {
      id
      title
    }
  }
}</textarea>
    <button onclick="execute()">▶ Execute</button>
    
    <h3>Result:</h3>
    <div id="result">Click Execute to run query</div>
    
    <script>
    function setQuery(q) {
        document.getElementById('query').value = q;
    }
    
    async function execute() {
        const query = document.getElementById('query').value;
        try {
            const res = await fetch('/graphql', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({query})
            });
            const data = await res.json();
            document.getElementById('result').textContent = JSON.stringify(data, null, 2);
        } catch(e) {
            document.getElementById('result').textContent = 'Error: ' + e.message;
        }
    }
    </script>
</body>
</html>`)
}

func main() {
	store := NewDataStore()
	server := NewGraphQLServer(store)

	addr := ":8080"
	fmt.Println("🚀 Go GraphQL API")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /graphql    - GraphQL endpoint")
	fmt.Println("   GET  /           - GraphQL Playground")
	fmt.Println()
	fmt.Println("📝 Schema:")
	fmt.Println("   Query: users, user(id), posts, post(id)")
	fmt.Println("   Mutation: createUser, createPost, deletePost")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
