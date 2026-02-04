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

// TransformType represents transformation types
type TransformType string

const (
	TransformMap       TransformType = "map"
	TransformFilter    TransformType = "filter"
	TransformNormalize TransformType = "normalize"
	TransformFillNull  TransformType = "fill_null"
	TransformRename    TransformType = "rename"
	TransformDrop      TransformType = "drop"
	TransformAggregate TransformType = "aggregate"
	TransformSort      TransformType = "sort"
)

// DataRecord represents a data record
type DataRecord map[string]interface{}

// DataSet represents a dataset
type DataSet struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	Records   []DataRecord `json:"records"`
	Schema    []Column     `json:"schema"`
	RowCount  int          `json:"row_count"`
	CreatedAt time.Time    `json:"created_at"`
}

// Column represents a column schema
type Column struct {
	Name     string `json:"name"`
	Type     string `json:"type"` // string, number, boolean
	Nullable bool   `json:"nullable"`
}

// Transformation represents a data transformation
type Transformation struct {
	ID          string                 `json:"id"`
	Type        TransformType          `json:"type"`
	Config      map[string]interface{} `json:"config"`
	Description string                 `json:"description"`
}

// Pipeline represents a transformation pipeline
type Pipeline struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	InputID    string            `json:"input_id"`
	OutputID   string            `json:"output_id,omitempty"`
	Transforms []*Transformation `json:"transforms"`
	Status     string            `json:"status"` // pending, running, completed
	StartedAt  time.Time         `json:"started_at,omitempty"`
	CompletedAt time.Time        `json:"completed_at,omitempty"`
}

// DataTransformer manages data transformations
type DataTransformer struct {
	datasets      map[string]*DataSet
	pipelines     map[string]*Pipeline
	mu            sync.RWMutex
	datasetID     int
	pipelineID    int
	transformID   int
}

// NewDataTransformer creates a new data transformer
func NewDataTransformer() *DataTransformer {
	return &DataTransformer{
		datasets:  make(map[string]*DataSet),
		pipelines: make(map[string]*Pipeline),
	}
}

// CreateDataSet creates a new dataset
func (dt *DataTransformer) CreateDataSet(name string, records []DataRecord) *DataSet {
	dt.mu.Lock()
	defer dt.mu.Unlock()

	dt.datasetID++

	// Infer schema from first record
	schema := []Column{}
	if len(records) > 0 {
		for key, val := range records[0] {
			colType := "string"
			switch val.(type) {
			case float64, int:
				colType = "number"
			case bool:
				colType = "boolean"
			}
			schema = append(schema, Column{Name: key, Type: colType, Nullable: true})
		}
	}

	dataset := &DataSet{
		ID:        fmt.Sprintf("ds_%d", dt.datasetID),
		Name:      name,
		Records:   records,
		Schema:    schema,
		RowCount:  len(records),
		CreatedAt: time.Now(),
	}

	dt.datasets[dataset.ID] = dataset
	return dataset
}

// CreatePipeline creates a transformation pipeline
func (dt *DataTransformer) CreatePipeline(name, inputID string) *Pipeline {
	dt.mu.Lock()
	defer dt.mu.Unlock()

	dt.pipelineID++

	pipeline := &Pipeline{
		ID:         fmt.Sprintf("pipe_%d", dt.pipelineID),
		Name:       name,
		InputID:    inputID,
		Transforms: []*Transformation{},
		Status:     "pending",
	}

	dt.pipelines[pipeline.ID] = pipeline
	return pipeline
}

// AddTransform adds a transformation to pipeline
func (dt *DataTransformer) AddTransform(pipelineID string, transformType TransformType, config map[string]interface{}) (*Transformation, error) {
	dt.mu.Lock()
	defer dt.mu.Unlock()

	pipeline, ok := dt.pipelines[pipelineID]
	if !ok {
		return nil, fmt.Errorf("pipeline not found")
	}

	dt.transformID++

	descriptions := map[TransformType]string{
		TransformMap:       "Apply mapping function to column",
		TransformFilter:    "Filter rows by condition",
		TransformNormalize: "Normalize numeric column",
		TransformFillNull:  "Fill null values",
		TransformRename:    "Rename columns",
		TransformDrop:      "Drop columns",
		TransformAggregate: "Aggregate data",
		TransformSort:      "Sort by column",
	}

	transform := &Transformation{
		ID:          fmt.Sprintf("tr_%d", dt.transformID),
		Type:        transformType,
		Config:      config,
		Description: descriptions[transformType],
	}

	pipeline.Transforms = append(pipeline.Transforms, transform)
	return transform, nil
}

// ExecutePipeline executes the transformation pipeline
func (dt *DataTransformer) ExecutePipeline(pipelineID string) (*DataSet, error) {
	dt.mu.Lock()
	pipeline, ok := dt.pipelines[pipelineID]
	if !ok {
		dt.mu.Unlock()
		return nil, fmt.Errorf("pipeline not found")
	}

	input, ok := dt.datasets[pipeline.InputID]
	if !ok {
		dt.mu.Unlock()
		return nil, fmt.Errorf("input dataset not found")
	}

	pipeline.Status = "running"
	pipeline.StartedAt = time.Now()
	dt.mu.Unlock()

	// Deep copy records
	records := make([]DataRecord, len(input.Records))
	for i, r := range input.Records {
		records[i] = make(DataRecord)
		for k, v := range r {
			records[i][k] = v
		}
	}

	// Apply transformations
	for _, transform := range pipeline.Transforms {
		records = dt.applyTransform(records, transform)
	}

	// Create output dataset
	dt.mu.Lock()
	dt.datasetID++
	output := &DataSet{
		ID:        fmt.Sprintf("ds_%d", dt.datasetID),
		Name:      fmt.Sprintf("%s_transformed", input.Name),
		Records:   records,
		RowCount:  len(records),
		CreatedAt: time.Now(),
	}

	// Infer schema
	if len(records) > 0 {
		for key, val := range records[0] {
			colType := "string"
			switch val.(type) {
			case float64, int:
				colType = "number"
			case bool:
				colType = "boolean"
			}
			output.Schema = append(output.Schema, Column{Name: key, Type: colType, Nullable: true})
		}
	}

	dt.datasets[output.ID] = output
	pipeline.OutputID = output.ID
	pipeline.Status = "completed"
	pipeline.CompletedAt = time.Now()
	dt.mu.Unlock()

	return output, nil
}

// applyTransform applies a single transformation
func (dt *DataTransformer) applyTransform(records []DataRecord, t *Transformation) []DataRecord {
	switch t.Type {
	case TransformFilter:
		return dt.transformFilter(records, t.Config)
	case TransformNormalize:
		return dt.transformNormalize(records, t.Config)
	case TransformFillNull:
		return dt.transformFillNull(records, t.Config)
	case TransformRename:
		return dt.transformRename(records, t.Config)
	case TransformDrop:
		return dt.transformDrop(records, t.Config)
	case TransformSort:
		return dt.transformSort(records, t.Config)
	}
	return records
}

func (dt *DataTransformer) transformFilter(records []DataRecord, config map[string]interface{}) []DataRecord {
	column, _ := config["column"].(string)
	operator, _ := config["operator"].(string)
	value := config["value"]

	result := []DataRecord{}
	for _, r := range records {
		if val, ok := r[column]; ok {
			match := false
			switch operator {
			case "eq":
				match = val == value
			case "gt":
				if v1, ok := val.(float64); ok {
					if v2, ok := value.(float64); ok {
						match = v1 > v2
					}
				}
			case "lt":
				if v1, ok := val.(float64); ok {
					if v2, ok := value.(float64); ok {
						match = v1 < v2
					}
				}
			case "contains":
				if v1, ok := val.(string); ok {
					if v2, ok := value.(string); ok {
						match = strings.Contains(v1, v2)
					}
				}
			}
			if match {
				result = append(result, r)
			}
		}
	}
	return result
}

func (dt *DataTransformer) transformNormalize(records []DataRecord, config map[string]interface{}) []DataRecord {
	column, _ := config["column"].(string)

	// Find min/max
	min, max := float64(1e18), float64(-1e18)
	for _, r := range records {
		if val, ok := r[column].(float64); ok {
			if val < min {
				min = val
			}
			if val > max {
				max = val
			}
		}
	}

	// Normalize
	for _, r := range records {
		if val, ok := r[column].(float64); ok && max != min {
			r[column] = (val - min) / (max - min)
		}
	}
	return records
}

func (dt *DataTransformer) transformFillNull(records []DataRecord, config map[string]interface{}) []DataRecord {
	column, _ := config["column"].(string)
	fillValue := config["value"]

	for _, r := range records {
		if r[column] == nil {
			r[column] = fillValue
		}
	}
	return records
}

func (dt *DataTransformer) transformRename(records []DataRecord, config map[string]interface{}) []DataRecord {
	oldName, _ := config["from"].(string)
	newName, _ := config["to"].(string)

	for _, r := range records {
		if val, ok := r[oldName]; ok {
			r[newName] = val
			delete(r, oldName)
		}
	}
	return records
}

func (dt *DataTransformer) transformDrop(records []DataRecord, config map[string]interface{}) []DataRecord {
	columns, _ := config["columns"].([]interface{})

	for _, r := range records {
		for _, col := range columns {
			if colName, ok := col.(string); ok {
				delete(r, colName)
			}
		}
	}
	return records
}

func (dt *DataTransformer) transformSort(records []DataRecord, config map[string]interface{}) []DataRecord {
	// Simple bubble sort for demo
	column, _ := config["column"].(string)
	ascending, _ := config["ascending"].(bool)

	for i := 0; i < len(records)-1; i++ {
		for j := 0; j < len(records)-i-1; j++ {
			v1, ok1 := records[j][column].(float64)
			v2, ok2 := records[j+1][column].(float64)
			if ok1 && ok2 {
				swap := (ascending && v1 > v2) || (!ascending && v1 < v2)
				if swap {
					records[j], records[j+1] = records[j+1], records[j]
				}
			}
		}
	}
	return records
}

// GetDataSet returns a dataset
func (dt *DataTransformer) GetDataSet(id string) *DataSet {
	dt.mu.RLock()
	defer dt.mu.RUnlock()
	return dt.datasets[id]
}

// GetAll returns all data
func (dt *DataTransformer) GetAll() map[string]interface{} {
	dt.mu.RLock()
	defer dt.mu.RUnlock()

	datasets := make([]*DataSet, 0)
	for _, d := range dt.datasets {
		// Don't include full records in list
		ds := *d
		ds.Records = nil
		datasets = append(datasets, &ds)
	}

	pipelines := make([]*Pipeline, 0)
	for _, p := range dt.pipelines {
		pipelines = append(pipelines, p)
	}

	return map[string]interface{}{
		"datasets":  datasets,
		"pipelines": pipelines,
	}
}

// Server handles HTTP requests
type Server struct {
	transformer *DataTransformer
}

func NewServer(transformer *DataTransformer) *Server {
	return &Server{transformer: transformer}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/datasets" && r.Method == "POST":
		s.handleCreateDataset(w, r)
	case strings.HasPrefix(path, "/api/datasets/") && r.Method == "GET":
		s.handleGetDataset(w, r)
	case path == "/api/pipelines" && r.Method == "POST":
		s.handleCreatePipeline(w, r)
	case path == "/api/transforms" && r.Method == "POST":
		s.handleAddTransform(w, r)
	case path == "/api/execute" && r.Method == "POST":
		s.handleExecute(w, r)
	case path == "/api/all" && r.Method == "GET":
		s.handleGetAll(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleCreateDataset(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name    string       `json:"name"`
		Records []DataRecord `json:"records"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.transformer.CreateDataSet(input.Name, input.Records))
}

func (s *Server) handleGetDataset(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/datasets/")
	ds := s.transformer.GetDataSet(id)
	if ds == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
		return
	}
	json.NewEncoder(w).Encode(ds)
}

func (s *Server) handleCreatePipeline(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name    string `json:"name"`
		InputID string `json:"input_id"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.transformer.CreatePipeline(input.Name, input.InputID))
}

func (s *Server) handleAddTransform(w http.ResponseWriter, r *http.Request) {
	var input struct {
		PipelineID string                 `json:"pipeline_id"`
		Type       TransformType          `json:"type"`
		Config     map[string]interface{} `json:"config"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	transform, err := s.transformer.AddTransform(input.PipelineID, input.Type, input.Config)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(transform)
}

func (s *Server) handleExecute(w http.ResponseWriter, r *http.Request) {
	var input struct {
		PipelineID string `json:"pipeline_id"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	output, err := s.transformer.ExecutePipeline(input.PipelineID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(output)
}

func (s *Server) handleGetAll(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.transformer.GetAll())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Data Transformer</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#00bcd4}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select,textarea{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#00bcd4;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
table{width:100%%;border-collapse:collapse}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460}
.pipeline{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0}
</style>
</head>
<body>
<h1>🔄 Go Data Transformer</h1>
<div class="card">
<h3>📊 Load Sample Data</h3>
<button onclick="loadSample()">Load Sample Dataset</button>
</div>
<div class="card">
<h3>🔧 Pipelines</h3>
<div id="pipelines"></div>
</div>
<div class="card">
<h3>📋 Datasets</h3>
<div id="datasets"></div>
</div>
<script>
async function loadData(){
    const all=await(await fetch('/api/all')).json();
    document.getElementById('datasets').innerHTML=(all.datasets||[]).map(d=>
        '<div class="pipeline"><strong>'+d.name+'</strong> ('+d.row_count+' rows)</div>'
    ).join('')||'<p>No datasets</p>';
    document.getElementById('pipelines').innerHTML=(all.pipelines||[]).map(p=>
        '<div class="pipeline"><strong>'+p.name+'</strong> - '+p.status+' ('+(p.transforms||[]).length+' transforms) '+(p.output_id?'→ '+p.output_id:'')+'</div>'
    ).join('')||'<p>No pipelines</p>';
}
async function loadSample(){
    const records=[{name:'Alice',age:30,salary:50000},{name:'Bob',age:25,salary:45000},{name:'Charlie',age:35,salary:60000},{name:'Diana',age:28,salary:55000},{name:'Eve',age:32,salary:52000}];
    const ds=await(await fetch('/api/datasets',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:'employees',records})})).json();
    const pipe=await(await fetch('/api/pipelines',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:'Employee Pipeline',input_id:ds.id})})).json();
    await fetch('/api/transforms',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({pipeline_id:pipe.id,type:'filter',config:{column:'age',operator:'gt',value:27}})});
    await fetch('/api/transforms',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({pipeline_id:pipe.id,type:'normalize',config:{column:'salary'}})});
    await fetch('/api/execute',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({pipeline_id:pipe.id})});
    loadData();
}
loadData();
</script>
</body>
</html>`)
}

func main() {
	transformer := NewDataTransformer()
	server := NewServer(transformer)

	addr := ":8080"
	fmt.Println("🔄 Go Data Transformer")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/datasets    - Create dataset")
	fmt.Println("   POST /api/pipelines   - Create pipeline")
	fmt.Println("   POST /api/transforms  - Add transform")
	fmt.Println("   POST /api/execute     - Execute pipeline")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}

func init() {
	// Helper to parse strings to numbers if needed
	_ = strconv.Atoi
}
