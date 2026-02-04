package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Faker provides fake data generation
type Faker struct {
	r *rand.Rand
}

// NewFaker creates a new faker
func NewFaker() *Faker {
	return &Faker{r: rand.New(rand.NewSource(time.Now().UnixNano()))}
}

var (
	firstNames = []string{"John", "Jane", "Bob", "Alice", "Charlie", "Diana", "Edward", "Fiona", "George", "Hannah", "Ivan", "Julia", "Kevin", "Laura", "Mike", "Nancy", "Oscar", "Patricia", "Quinn", "Rachel"}
	lastNames  = []string{"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis", "Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez", "Wilson", "Anderson", "Thomas", "Taylor", "Moore", "Jackson", "Martin"}
	domains    = []string{"gmail.com", "yahoo.com", "outlook.com", "example.com", "company.org", "mail.com"}
	streets    = []string{"Main St", "Oak Ave", "Elm Blvd", "Park Rd", "Cedar Ln", "Maple Dr", "Pine Way", "Lake View", "River Rd", "Hill St"}
	cities     = []string{"New York", "Los Angeles", "Chicago", "Houston", "Phoenix", "Philadelphia", "San Antonio", "San Diego", "Dallas", "San Jose"}
	countries  = []string{"USA", "Canada", "UK", "Germany", "France", "Spain", "Italy", "Australia", "Japan", "Brazil"}
	companies  = []string{"Tech Corp", "Global Inc", "Data Systems", "Cloud Solutions", "Digital Media", "Smart Tech", "Innovate Co", "Future Labs", "Web Services", "App Factory"}
	products   = []string{"Widget", "Gadget", "Device", "Tool", "System", "Platform", "Service", "Solution", "Component", "Module"}
	titles     = []string{"Manager", "Developer", "Designer", "Analyst", "Engineer", "Director", "Coordinator", "Specialist", "Consultant", "Administrator"}
	lorem      = []string{"Lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipiscing", "elit", "sed", "do", "eiusmod", "tempor", "incididunt", "ut", "labore", "et", "dolore", "magna", "aliqua"}
)

func (f *Faker) pick(arr []string) string {
	return arr[f.r.Intn(len(arr))]
}

func (f *Faker) FirstName() string  { return f.pick(firstNames) }
func (f *Faker) LastName() string   { return f.pick(lastNames) }
func (f *Faker) FullName() string   { return f.FirstName() + " " + f.LastName() }
func (f *Faker) Email() string      { return strings.ToLower(f.FirstName()) + "." + strings.ToLower(f.LastName()) + "@" + f.pick(domains) }
func (f *Faker) Phone() string      { return fmt.Sprintf("+1-%03d-%03d-%04d", f.r.Intn(1000), f.r.Intn(1000), f.r.Intn(10000)) }
func (f *Faker) Address() string    { return fmt.Sprintf("%d %s", f.r.Intn(9999)+1, f.pick(streets)) }
func (f *Faker) City() string       { return f.pick(cities) }
func (f *Faker) Country() string    { return f.pick(countries) }
func (f *Faker) Company() string    { return f.pick(companies) }
func (f *Faker) JobTitle() string   { return f.pick(titles) }
func (f *Faker) Product() string    { return f.pick(products) }
func (f *Faker) Int(min, max int) int { return f.r.Intn(max-min+1) + min }
func (f *Faker) Float(min, max float64) float64 { return min + f.r.Float64()*(max-min) }
func (f *Faker) Bool() bool { return f.r.Intn(2) == 1 }
func (f *Faker) UUID() string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		f.r.Uint32(), f.r.Uint32()&0xFFFF, f.r.Uint32()&0xFFFF, f.r.Uint32()&0xFFFF, f.r.Uint64()&0xFFFFFFFFFFFF)
}
func (f *Faker) Date(start, end time.Time) time.Time {
	delta := end.Sub(start)
	return start.Add(time.Duration(f.r.Int63n(int64(delta))))
}
func (f *Faker) Sentence(words int) string {
	s := []string{}
	for i := 0; i < words; i++ {
		s = append(s, f.pick(lorem))
	}
	result := strings.Join(s, " ")
	return strings.ToUpper(result[:1]) + result[1:] + "."
}
func (f *Faker) Paragraph(sentences int) string {
	p := []string{}
	for i := 0; i < sentences; i++ {
		p = append(p, f.Sentence(f.Int(5, 15)))
	}
	return strings.Join(p, " ")
}

// Schema defines the data structure to seed
type Schema struct {
	Name   string                 `json:"name"`
	Count  int                    `json:"count"`
	Fields map[string]string      `json:"fields"` // field name -> type
}

// Seeder generates fake data
type Seeder struct {
	faker   *Faker
	schemas []Schema
	data    map[string][]map[string]interface{}
	mu      sync.RWMutex
}

// NewSeeder creates a new seeder
func NewSeeder() *Seeder {
	return &Seeder{
		faker:   NewFaker(),
		schemas: []Schema{},
		data:    make(map[string][]map[string]interface{}),
	}
}

// AddSchema adds a schema
func (s *Seeder) AddSchema(schema Schema) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.schemas = append(s.schemas, schema)
}

// Seed generates data for all schemas
func (s *Seeder) Seed() map[string][]map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data = make(map[string][]map[string]interface{})

	for _, schema := range s.schemas {
		records := []map[string]interface{}{}
		for i := 0; i < schema.Count; i++ {
			record := s.generateRecord(schema.Fields, i+1)
			records = append(records, record)
		}
		s.data[schema.Name] = records
	}

	return s.data
}

func (s *Seeder) generateRecord(fields map[string]string, id int) map[string]interface{} {
	record := make(map[string]interface{})

	for field, fieldType := range fields {
		record[field] = s.generateValue(fieldType, id)
	}

	return record
}

func (s *Seeder) generateValue(fieldType string, id int) interface{} {
	// Parse field type with optional parameters
	parts := strings.Split(fieldType, ":")
	typeName := parts[0]

	switch typeName {
	case "id":
		return id
	case "uuid":
		return s.faker.UUID()
	case "firstName":
		return s.faker.FirstName()
	case "lastName":
		return s.faker.LastName()
	case "fullName":
		return s.faker.FullName()
	case "email":
		return s.faker.Email()
	case "phone":
		return s.faker.Phone()
	case "address":
		return s.faker.Address()
	case "city":
		return s.faker.City()
	case "country":
		return s.faker.Country()
	case "company":
		return s.faker.Company()
	case "jobTitle":
		return s.faker.JobTitle()
	case "product":
		return s.faker.Product()
	case "int":
		min, max := 1, 100
		if len(parts) >= 3 {
			fmt.Sscanf(parts[1], "%d", &min)
			fmt.Sscanf(parts[2], "%d", &max)
		}
		return s.faker.Int(min, max)
	case "float":
		return s.faker.Float(0, 1000)
	case "price":
		return fmt.Sprintf("%.2f", s.faker.Float(1, 999))
	case "bool":
		return s.faker.Bool()
	case "date":
		start := time.Now().AddDate(-1, 0, 0)
		end := time.Now()
		return s.faker.Date(start, end).Format("2006-01-02")
	case "datetime":
		start := time.Now().AddDate(-1, 0, 0)
		end := time.Now()
		return s.faker.Date(start, end).Format(time.RFC3339)
	case "sentence":
		return s.faker.Sentence(8)
	case "paragraph":
		return s.faker.Paragraph(3)
	case "status":
		statuses := []string{"active", "inactive", "pending", "completed"}
		return s.faker.pick(statuses)
	default:
		return fieldType // Return as literal value
	}
}

// GetData returns generated data
func (s *Seeder) GetData() map[string][]map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data
}

// Server handles HTTP requests
type Server struct {
	seeder *Seeder
}

func NewServer(seeder *Seeder) *Server {
	return &Server{seeder: seeder}
}

func (srv *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/seed" && r.Method == "POST":
		srv.handleSeed(w, r)
	case path == "/api/data" && r.Method == "GET":
		srv.handleGetData(w, r)
	case path == "/api/types" && r.Method == "GET":
		srv.handleTypes(w, r)
	case path == "/api/quick" && r.Method == "GET":
		srv.handleQuickGenerate(w, r)
	case path == "":
		srv.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (srv *Server) handleSeed(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Schemas []Schema `json:"schemas"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	// Reset and add schemas
	srv.seeder.schemas = []Schema{}
	for _, schema := range input.Schemas {
		srv.seeder.AddSchema(schema)
	}

	data := srv.seeder.Seed()

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Data seeded successfully",
		"data":    data,
	})
}

func (srv *Server) handleGetData(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(srv.seeder.GetData())
}

func (srv *Server) handleTypes(w http.ResponseWriter, r *http.Request) {
	types := []map[string]string{
		{"type": "id", "description": "Auto-incrementing ID"},
		{"type": "uuid", "description": "UUID v4"},
		{"type": "firstName", "description": "First name"},
		{"type": "lastName", "description": "Last name"},
		{"type": "fullName", "description": "Full name"},
		{"type": "email", "description": "Email address"},
		{"type": "phone", "description": "Phone number"},
		{"type": "address", "description": "Street address"},
		{"type": "city", "description": "City name"},
		{"type": "country", "description": "Country name"},
		{"type": "company", "description": "Company name"},
		{"type": "jobTitle", "description": "Job title"},
		{"type": "int:min:max", "description": "Integer in range"},
		{"type": "float", "description": "Float number"},
		{"type": "price", "description": "Price format"},
		{"type": "bool", "description": "Boolean"},
		{"type": "date", "description": "Date (YYYY-MM-DD)"},
		{"type": "datetime", "description": "DateTime (ISO 8601)"},
		{"type": "sentence", "description": "Lorem sentence"},
		{"type": "paragraph", "description": "Lorem paragraph"},
		{"type": "status", "description": "Random status"},
	}
	json.NewEncoder(w).Encode(types)
}

func (srv *Server) handleQuickGenerate(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	if table == "" {
		table = "users"
	}

	count := 10
	if c := r.URL.Query().Get("count"); c != "" {
		fmt.Sscanf(c, "%d", &count)
	}

	schema := Schema{
		Name:  table,
		Count: count,
		Fields: map[string]string{
			"id":         "id",
			"name":       "fullName",
			"email":      "email",
			"phone":      "phone",
			"company":    "company",
			"job_title":  "jobTitle",
			"city":       "city",
			"status":     "status",
			"created_at": "datetime",
		},
	}

	srv.seeder.schemas = []Schema{schema}
	data := srv.seeder.Seed()

	json.NewEncoder(w).Encode(data[table])
}

func (srv *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Data Seeder</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#1abc9c}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#1abc9c;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
table{width:100%%;border-collapse:collapse;margin-top:15px}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460;font-size:12px}
pre{background:#0f3460;padding:15px;border-radius:8px;overflow-x:auto;max-height:400px}
</style>
</head>
<body>
<h1>🌱 Go Data Seeder</h1>
<div class="card">
<h3>⚡ Quick Generate</h3>
<input id="table" placeholder="Table name" value="users">
<input id="count" type="number" placeholder="Count" value="10">
<button onclick="quickGenerate()">Generate</button>
</div>
<div class="card">
<h3>📊 Generated Data</h3>
<pre id="result">Click Generate to see data</pre>
</div>
<div class="card">
<h3>📋 Available Types</h3>
<table id="types"><tr><th>Type</th><th>Description</th></tr></table>
</div>
<script>
async function quickGenerate(){
    const table=document.getElementById('table').value;
    const count=document.getElementById('count').value;
    const res=await fetch('/api/quick?table='+table+'&count='+count);
    document.getElementById('result').textContent=JSON.stringify(await res.json(),null,2);
}
async function loadTypes(){
    const types=await(await fetch('/api/types')).json();
    document.getElementById('types').innerHTML='<tr><th>Type</th><th>Description</th></tr>'+
        types.map(t=>'<tr><td><code>'+t.type+'</code></td><td>'+t.description+'</td></tr>').join('');
}
loadTypes();
</script>
</body>
</html>`)
}

func main() {
	seeder := NewSeeder()

	// Add default schemas
	seeder.AddSchema(Schema{
		Name:  "users",
		Count: 10,
		Fields: map[string]string{
			"id":         "id",
			"name":       "fullName",
			"email":      "email",
			"phone":      "phone",
			"company":    "company",
			"city":       "city",
			"status":     "status",
			"created_at": "datetime",
		},
	})

	seeder.Seed()

	server := NewServer(seeder)

	addr := ":8080"
	fmt.Println("🌱 Go Data Seeder")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/seed   - Seed with schemas")
	fmt.Println("   GET  /api/data   - Get seeded data")
	fmt.Println("   GET  /api/types  - Available types")
	fmt.Println("   GET  /api/quick  - Quick generate")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
