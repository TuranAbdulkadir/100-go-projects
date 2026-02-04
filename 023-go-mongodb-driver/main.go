package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"
)

// MongoDB-like document store (in-memory implementation for demo)

// ObjectID represents a MongoDB ObjectID
type ObjectID string

// NewObjectID generates a new ObjectID
func NewObjectID() ObjectID {
	return ObjectID(fmt.Sprintf("%x%x", time.Now().UnixNano(), time.Now().UnixNano()%10000))
}

// Document represents a MongoDB document
type Document map[string]interface{}

// Collection represents a MongoDB collection
type Collection struct {
	Name      string
	Documents map[ObjectID]Document
	Indexes   map[string]map[interface{}][]ObjectID
	mu        sync.RWMutex
}

// Database represents a MongoDB database
type Database struct {
	Name        string
	Collections map[string]*Collection
	mu          sync.RWMutex
}

// Client represents a MongoDB client
type Client struct {
	Databases map[string]*Database
	mu        sync.RWMutex
}

// NewClient creates a new MongoDB client
func NewClient() *Client {
	return &Client{
		Databases: make(map[string]*Database),
	}
}

// Database gets or creates a database
func (c *Client) Database(name string) *Database {
	c.mu.Lock()
	defer c.mu.Unlock()

	if db, ok := c.Databases[name]; ok {
		return db
	}

	db := &Database{
		Name:        name,
		Collections: make(map[string]*Collection),
	}
	c.Databases[name] = db
	return db
}

// Collection gets or creates a collection
func (d *Database) Collection(name string) *Collection {
	d.mu.Lock()
	defer d.mu.Unlock()

	if col, ok := d.Collections[name]; ok {
		return col
	}

	col := &Collection{
		Name:      name,
		Documents: make(map[ObjectID]Document),
		Indexes:   make(map[string]map[interface{}][]ObjectID),
	}
	d.Collections[name] = col
	return col
}

// InsertOne inserts a document
func (c *Collection) InsertOne(ctx context.Context, doc Document) (ObjectID, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := NewObjectID()
	doc["_id"] = id
	doc["_createdAt"] = time.Now()
	doc["_updatedAt"] = time.Now()

	c.Documents[id] = doc

	// Update indexes
	for field, index := range c.Indexes {
		if val, ok := doc[field]; ok {
			index[val] = append(index[val], id)
		}
	}

	return id, nil
}

// InsertMany inserts multiple documents
func (c *Collection) InsertMany(ctx context.Context, docs []Document) ([]ObjectID, error) {
	ids := make([]ObjectID, len(docs))
	for i, doc := range docs {
		id, err := c.InsertOne(ctx, doc)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	return ids, nil
}

// FindOne finds a single document
func (c *Collection) FindOne(ctx context.Context, filter Document) (Document, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, doc := range c.Documents {
		if c.matchFilter(doc, filter) {
			return doc, nil
		}
	}

	return nil, fmt.Errorf("document not found")
}

// Find finds all matching documents
func (c *Collection) Find(ctx context.Context, filter Document) ([]Document, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var results []Document
	for _, doc := range c.Documents {
		if filter == nil || c.matchFilter(doc, filter) {
			results = append(results, doc)
		}
	}

	return results, nil
}

// FindByID finds a document by ID
func (c *Collection) FindByID(ctx context.Context, id ObjectID) (Document, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if doc, ok := c.Documents[id]; ok {
		return doc, nil
	}

	return nil, fmt.Errorf("document not found")
}

// UpdateOne updates a single document
func (c *Collection) UpdateOne(ctx context.Context, filter, update Document) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for id, doc := range c.Documents {
		if c.matchFilter(doc, filter) {
			// Apply $set operator
			if set, ok := update["$set"].(Document); ok {
				for k, v := range set {
					doc[k] = v
				}
			} else {
				for k, v := range update {
					if !strings.HasPrefix(k, "$") {
						doc[k] = v
					}
				}
			}
			doc["_updatedAt"] = time.Now()
			c.Documents[id] = doc
			return nil
		}
	}

	return fmt.Errorf("document not found")
}

// UpdateMany updates all matching documents
func (c *Collection) UpdateMany(ctx context.Context, filter, update Document) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	count := 0
	for id, doc := range c.Documents {
		if c.matchFilter(doc, filter) {
			if set, ok := update["$set"].(Document); ok {
				for k, v := range set {
					doc[k] = v
				}
			}
			doc["_updatedAt"] = time.Now()
			c.Documents[id] = doc
			count++
		}
	}

	return count, nil
}

// DeleteOne deletes a single document
func (c *Collection) DeleteOne(ctx context.Context, filter Document) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for id, doc := range c.Documents {
		if c.matchFilter(doc, filter) {
			delete(c.Documents, id)
			return nil
		}
	}

	return fmt.Errorf("document not found")
}

// DeleteMany deletes all matching documents
func (c *Collection) DeleteMany(ctx context.Context, filter Document) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	count := 0
	for id, doc := range c.Documents {
		if c.matchFilter(doc, filter) {
			delete(c.Documents, id)
			count++
		}
	}

	return count, nil
}

// CountDocuments counts matching documents
func (c *Collection) CountDocuments(ctx context.Context, filter Document) int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	count := 0
	for _, doc := range c.Documents {
		if filter == nil || c.matchFilter(doc, filter) {
			count++
		}
	}

	return count
}

// CreateIndex creates an index on a field
func (c *Collection) CreateIndex(field string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Indexes[field] = make(map[interface{}][]ObjectID)

	// Index existing documents
	for id, doc := range c.Documents {
		if val, ok := doc[field]; ok {
			c.Indexes[field][val] = append(c.Indexes[field][val], id)
		}
	}
}

// Aggregate performs aggregation pipeline
func (c *Collection) Aggregate(ctx context.Context, pipeline []Document) ([]Document, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Get all documents
	results := make([]Document, 0, len(c.Documents))
	for _, doc := range c.Documents {
		results = append(results, doc)
	}

	// Apply pipeline stages
	for _, stage := range pipeline {
		if match, ok := stage["$match"].(Document); ok {
			filtered := []Document{}
			for _, doc := range results {
				if c.matchFilter(doc, match) {
					filtered = append(filtered, doc)
				}
			}
			results = filtered
		}

		if project, ok := stage["$project"].(Document); ok {
			projected := []Document{}
			for _, doc := range results {
				newDoc := Document{}
				for field, include := range project {
					if include == 1 || include == true {
						if val, ok := doc[field]; ok {
							newDoc[field] = val
						}
					}
				}
				projected = append(projected, newDoc)
			}
			results = projected
		}

		if limit, ok := stage["$limit"].(int); ok {
			if limit < len(results) {
				results = results[:limit]
			}
		}
	}

	return results, nil
}

// matchFilter checks if a document matches a filter
func (c *Collection) matchFilter(doc, filter Document) bool {
	for key, value := range filter {
		// Handle operators
		if opMap, ok := value.(Document); ok {
			docVal := doc[key]
			for op, opVal := range opMap {
				switch op {
				case "$eq":
					if !reflect.DeepEqual(docVal, opVal) {
						return false
					}
				case "$ne":
					if reflect.DeepEqual(docVal, opVal) {
						return false
					}
				case "$gt":
					if !compareGT(docVal, opVal) {
						return false
					}
				case "$gte":
					if !compareGTE(docVal, opVal) {
						return false
					}
				case "$lt":
					if !compareLT(docVal, opVal) {
						return false
					}
				case "$lte":
					if !compareLTE(docVal, opVal) {
						return false
					}
				case "$in":
					if arr, ok := opVal.([]interface{}); ok {
						found := false
						for _, v := range arr {
							if reflect.DeepEqual(docVal, v) {
								found = true
								break
							}
						}
						if !found {
							return false
						}
					}
				case "$regex":
					if str, ok := docVal.(string); ok {
						if pattern, ok := opVal.(string); ok {
							if !strings.Contains(str, pattern) {
								return false
							}
						}
					}
				}
			}
		} else {
			// Simple equality
			if !reflect.DeepEqual(doc[key], value) {
				return false
			}
		}
	}
	return true
}

func compareGT(a, b interface{}) bool {
	switch av := a.(type) {
	case int:
		if bv, ok := b.(int); ok {
			return av > bv
		}
	case float64:
		if bv, ok := b.(float64); ok {
			return av > bv
		}
	}
	return false
}

func compareGTE(a, b interface{}) bool {
	return reflect.DeepEqual(a, b) || compareGT(a, b)
}

func compareLT(a, b interface{}) bool {
	return !compareGTE(a, b)
}

func compareLTE(a, b interface{}) bool {
	return !compareGT(a, b)
}

// Server handles HTTP requests
type Server struct {
	client *Client
}

func NewServer(client *Client) *Server {
	return &Server{client: client}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	// Parse path: /api/:db/:collection/:id?
	path := strings.TrimPrefix(strings.TrimSuffix(r.URL.Path, "/"), "/api/")
	parts := strings.Split(path, "/")

	if len(parts) < 2 {
		if path == "" || path == "api" {
			s.handleHome(w, r)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid path"})
		return
	}

	dbName := parts[0]
	colName := parts[1]
	var docID string
	if len(parts) > 2 {
		docID = parts[2]
	}

	db := s.client.Database(dbName)
	col := db.Collection(colName)
	ctx := context.Background()

	switch r.Method {
	case "GET":
		if docID != "" {
			doc, err := col.FindByID(ctx, ObjectID(docID))
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
				return
			}
			json.NewEncoder(w).Encode(doc)
		} else {
			docs, _ := col.Find(ctx, nil)
			json.NewEncoder(w).Encode(docs)
		}

	case "POST":
		var input Document
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
			return
		}
		id, _ := col.InsertOne(ctx, input)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{"_id": id, "document": input})

	case "PUT":
		if docID == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Document ID required"})
			return
		}
		var input Document
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
			return
		}
		col.UpdateOne(ctx, Document{"_id": ObjectID(docID)}, Document{"$set": input})
		json.NewEncoder(w).Encode(map[string]string{"message": "Updated"})

	case "DELETE":
		if docID == "" {
			count, _ := col.DeleteMany(ctx, nil)
			json.NewEncoder(w).Encode(map[string]interface{}{"deleted": count})
		} else {
			col.DeleteOne(ctx, Document{"_id": ObjectID(docID)})
			json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
		}
	}
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go MongoDB Driver</title>
<style>
body{font-family:Arial;max-width:900px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#4db33d}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,textarea{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px;width:200px}
button{padding:10px 20px;background:#4db33d;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
pre{background:#0f3460;padding:15px;border-radius:8px;overflow-x:auto}
</style>
</head>
<body>
<h1>🍃 Go MongoDB Driver</h1>
<div class="card">
<h3>📝 Insert Document</h3>
<input id="db" placeholder="Database" value="test">
<input id="col" placeholder="Collection" value="users">
<textarea id="doc" placeholder='{"name":"John"}' style="width:100%;height:60px">{"name":"John","age":30,"city":"NYC"}</textarea>
<button onclick="insertDoc()">Insert</button>
</div>
<div class="card">
<h3>🔍 Find Documents</h3>
<button onclick="findDocs()">Find All</button>
<pre id="result">Click Find All to see documents</pre>
</div>
<script>
async function insertDoc(){
    const db=document.getElementById('db').value;
    const col=document.getElementById('col').value;
    const doc=JSON.parse(document.getElementById('doc').value);
    const res=await fetch('/api/'+db+'/'+col,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(doc)});
    document.getElementById('result').textContent=JSON.stringify(await res.json(),null,2);
}
async function findDocs(){
    const db=document.getElementById('db').value;
    const col=document.getElementById('col').value;
    const res=await fetch('/api/'+db+'/'+col);
    document.getElementById('result').textContent=JSON.stringify(await res.json(),null,2);
}
</script>
</body>
</html>`)
}

func main() {
	client := NewClient()
	server := NewServer(client)

	// Add demo data
	ctx := context.Background()
	users := client.Database("test").Collection("users")
	users.InsertOne(ctx, Document{"name": "John Doe", "email": "john@example.com", "age": 30})
	users.InsertOne(ctx, Document{"name": "Jane Smith", "email": "jane@example.com", "age": 25})
	users.InsertOne(ctx, Document{"name": "Bob Wilson", "email": "bob@example.com", "age": 35})

	addr := ":8080"
	fmt.Println("🍃 Go MongoDB Driver")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 API: /api/:database/:collection/:id")
	fmt.Println("   GET    - Find documents")
	fmt.Println("   POST   - Insert document")
	fmt.Println("   PUT    - Update document")
	fmt.Println("   DELETE - Delete document(s)")
	fmt.Println()
	fmt.Println("🖥️  Demo: http://localhost:8080")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
