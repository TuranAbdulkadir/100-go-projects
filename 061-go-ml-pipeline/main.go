package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ModelType represents ML model types
type ModelType string

const (
	ModelLinearRegression  ModelType = "linear_regression"
	ModelLogisticRegression ModelType = "logistic_regression"
	ModelKNN               ModelType = "knn"
	ModelRandomForest      ModelType = "random_forest"
)

// PipelineStage represents a stage in the ML pipeline
type PipelineStage string

const (
	StageDataIngestion  PipelineStage = "data_ingestion"
	StagePreprocessing  PipelineStage = "preprocessing"
	StageFeatureEng     PipelineStage = "feature_engineering"
	StageTraining       PipelineStage = "training"
	StageEvaluation     PipelineStage = "evaluation"
	StageDeployment     PipelineStage = "deployment"
)

// Dataset represents a training dataset
type Dataset struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Features []string    `json:"features"`
	Rows     int         `json:"rows"`
	Data     [][]float64 `json:"-"` // Actual data
	Labels   []float64   `json:"-"` // Labels for supervised
}

// Model represents a trained ML model
type Model struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Type       ModelType   `json:"type"`
	Version    string      `json:"version"`
	Weights    []float64   `json:"-"` // Model weights
	Metrics    *Metrics    `json:"metrics"`
	TrainedOn  string      `json:"trained_on"`
	CreatedAt  time.Time   `json:"created_at"`
	Status     string      `json:"status"` // training, ready, deployed
}

// Metrics holds model evaluation metrics
type Metrics struct {
	Accuracy  float64 `json:"accuracy,omitempty"`
	Precision float64 `json:"precision,omitempty"`
	Recall    float64 `json:"recall,omitempty"`
	F1Score   float64 `json:"f1_score,omitempty"`
	MSE       float64 `json:"mse,omitempty"`
	MAE       float64 `json:"mae,omitempty"`
	R2        float64 `json:"r2,omitempty"`
}

// Pipeline represents an ML pipeline
type Pipeline struct {
	ID          string                    `json:"id"`
	Name        string                    `json:"name"`
	Stages      []PipelineStage           `json:"stages"`
	CurrentStage PipelineStage            `json:"current_stage"`
	Status      string                    `json:"status"` // idle, running, completed, failed
	ModelID     string                    `json:"model_id,omitempty"`
	DatasetID   string                    `json:"dataset_id,omitempty"`
	StartedAt   time.Time                 `json:"started_at,omitempty"`
	CompletedAt time.Time                 `json:"completed_at,omitempty"`
	Logs        []string                  `json:"logs"`
}

// MLPipeline manages ML pipelines
type MLPipeline struct {
	datasets   map[string]*Dataset
	models     map[string]*Model
	pipelines  map[string]*Pipeline
	mu         sync.RWMutex
	datasetID  int
	modelID    int
	pipelineID int
}

// NewMLPipeline creates a new ML pipeline manager
func NewMLPipeline() *MLPipeline {
	return &MLPipeline{
		datasets:  make(map[string]*Dataset),
		models:    make(map[string]*Model),
		pipelines: make(map[string]*Pipeline),
	}
}

// CreateDataset creates a synthetic dataset
func (ml *MLPipeline) CreateDataset(name string, features []string, rows int) *Dataset {
	ml.mu.Lock()
	defer ml.mu.Unlock()

	ml.datasetID++

	// Generate synthetic data
	data := make([][]float64, rows)
	labels := make([]float64, rows)

	for i := 0; i < rows; i++ {
		row := make([]float64, len(features))
		for j := range row {
			row[j] = rand.Float64() * 100
		}
		data[i] = row
		// Simple linear combination for labels
		sum := 0.0
		for _, v := range row {
			sum += v
		}
		labels[i] = sum / float64(len(row))
	}

	dataset := &Dataset{
		ID:       fmt.Sprintf("dataset_%d", ml.datasetID),
		Name:     name,
		Features: features,
		Rows:     rows,
		Data:     data,
		Labels:   labels,
	}

	ml.datasets[dataset.ID] = dataset
	return dataset
}

// CreatePipeline creates a new ML pipeline
func (ml *MLPipeline) CreatePipeline(name string, datasetID string, modelType ModelType) *Pipeline {
	ml.mu.Lock()
	defer ml.mu.Unlock()

	ml.pipelineID++

	pipeline := &Pipeline{
		ID:        fmt.Sprintf("pipeline_%d", ml.pipelineID),
		Name:      name,
		DatasetID: datasetID,
		Stages: []PipelineStage{
			StageDataIngestion,
			StagePreprocessing,
			StageFeatureEng,
			StageTraining,
			StageEvaluation,
			StageDeployment,
		},
		Status: "idle",
		Logs:   []string{},
	}

	ml.pipelines[pipeline.ID] = pipeline
	return pipeline
}

// RunPipeline executes the ML pipeline
func (ml *MLPipeline) RunPipeline(pipelineID string, modelType ModelType) error {
	ml.mu.Lock()
	pipeline, ok := ml.pipelines[pipelineID]
	if !ok {
		ml.mu.Unlock()
		return fmt.Errorf("pipeline not found")
	}

	dataset, ok := ml.datasets[pipeline.DatasetID]
	if !ok {
		ml.mu.Unlock()
		return fmt.Errorf("dataset not found")
	}

	pipeline.Status = "running"
	pipeline.StartedAt = time.Now()
	ml.mu.Unlock()

	go ml.executePipeline(pipeline, dataset, modelType)
	return nil
}

// executePipeline runs pipeline stages
func (ml *MLPipeline) executePipeline(pipeline *Pipeline, dataset *Dataset, modelType ModelType) {
	for _, stage := range pipeline.Stages {
		ml.mu.Lock()
		pipeline.CurrentStage = stage
		pipeline.Logs = append(pipeline.Logs, fmt.Sprintf("[%s] Starting %s", time.Now().Format("15:04:05"), stage))
		ml.mu.Unlock()

		// Simulate stage execution
		time.Sleep(500 * time.Millisecond)

		ml.mu.Lock()
		pipeline.Logs = append(pipeline.Logs, fmt.Sprintf("[%s] Completed %s", time.Now().Format("15:04:05"), stage))
		ml.mu.Unlock()
	}

	// Create and train model
	model := ml.trainModel(dataset, modelType)

	ml.mu.Lock()
	pipeline.ModelID = model.ID
	pipeline.Status = "completed"
	pipeline.CompletedAt = time.Now()
	pipeline.Logs = append(pipeline.Logs, fmt.Sprintf("[%s] Pipeline completed. Model: %s", time.Now().Format("15:04:05"), model.ID))
	ml.mu.Unlock()
}

// trainModel simulates model training
func (ml *MLPipeline) trainModel(dataset *Dataset, modelType ModelType) *Model {
	ml.mu.Lock()
	defer ml.mu.Unlock()

	ml.modelID++

	// Simulate training
	weights := make([]float64, len(dataset.Features))
	for i := range weights {
		weights[i] = rand.Float64()
	}

	// Generate simulated metrics
	metrics := &Metrics{
		Accuracy:  0.85 + rand.Float64()*0.1,
		Precision: 0.82 + rand.Float64()*0.12,
		Recall:    0.80 + rand.Float64()*0.15,
		MSE:       rand.Float64() * 0.1,
		MAE:       rand.Float64() * 0.05,
		R2:        0.75 + rand.Float64()*0.2,
	}
	metrics.F1Score = 2 * (metrics.Precision * metrics.Recall) / (metrics.Precision + metrics.Recall)

	model := &Model{
		ID:        fmt.Sprintf("model_%d", ml.modelID),
		Name:      fmt.Sprintf("%s_model", modelType),
		Type:      modelType,
		Version:   "1.0.0",
		Weights:   weights,
		Metrics:   metrics,
		TrainedOn: dataset.ID,
		CreatedAt: time.Now(),
		Status:    "ready",
	}

	ml.models[model.ID] = model
	return model
}

// Predict makes a prediction using a model
func (ml *MLPipeline) Predict(modelID string, features []float64) (float64, error) {
	ml.mu.RLock()
	defer ml.mu.RUnlock()

	model, ok := ml.models[modelID]
	if !ok {
		return 0, fmt.Errorf("model not found")
	}

	if len(features) != len(model.Weights) {
		return 0, fmt.Errorf("feature count mismatch")
	}

	// Simple dot product prediction
	prediction := 0.0
	for i, f := range features {
		prediction += f * model.Weights[i]
	}

	return math.Round(prediction*100) / 100, nil
}

// GetStats returns pipeline statistics
func (ml *MLPipeline) GetStats() map[string]interface{} {
	ml.mu.RLock()
	defer ml.mu.RUnlock()

	running := 0
	completed := 0
	for _, p := range ml.pipelines {
		if p.Status == "running" {
			running++
		} else if p.Status == "completed" {
			completed++
		}
	}

	return map[string]interface{}{
		"total_datasets":  len(ml.datasets),
		"total_models":    len(ml.models),
		"total_pipelines": len(ml.pipelines),
		"running":         running,
		"completed":       completed,
	}
}

// GetAll returns all data for dashboard
func (ml *MLPipeline) GetAll() map[string]interface{} {
	ml.mu.RLock()
	defer ml.mu.RUnlock()

	datasets := make([]*Dataset, 0)
	for _, d := range ml.datasets {
		datasets = append(datasets, d)
	}

	models := make([]*Model, 0)
	for _, m := range ml.models {
		models = append(models, m)
	}

	pipelines := make([]*Pipeline, 0)
	for _, p := range ml.pipelines {
		pipelines = append(pipelines, p)
	}

	return map[string]interface{}{
		"datasets":  datasets,
		"models":    models,
		"pipelines": pipelines,
	}
}

// Server handles HTTP requests
type Server struct {
	ml *MLPipeline
}

func NewServer(ml *MLPipeline) *Server {
	return &Server{ml: ml}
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
	case path == "/api/pipelines" && r.Method == "POST":
		s.handleCreatePipeline(w, r)
	case path == "/api/pipelines/run" && r.Method == "POST":
		s.handleRunPipeline(w, r)
	case path == "/api/predict" && r.Method == "POST":
		s.handlePredict(w, r)
	case path == "/api/all" && r.Method == "GET":
		s.handleGetAll(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleCreateDataset(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string   `json:"name"`
		Features []string `json:"features"`
		Rows     int      `json:"rows"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.Rows == 0 {
		input.Rows = 1000
	}

	dataset := s.ml.CreateDataset(input.Name, input.Features, input.Rows)
	json.NewEncoder(w).Encode(dataset)
}

func (s *Server) handleCreatePipeline(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name      string    `json:"name"`
		DatasetID string    `json:"dataset_id"`
		ModelType ModelType `json:"model_type"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	pipeline := s.ml.CreatePipeline(input.Name, input.DatasetID, input.ModelType)
	json.NewEncoder(w).Encode(pipeline)
}

func (s *Server) handleRunPipeline(w http.ResponseWriter, r *http.Request) {
	var input struct {
		PipelineID string    `json:"pipeline_id"`
		ModelType  ModelType `json:"model_type"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.ModelType == "" {
		input.ModelType = ModelLinearRegression
	}

	if err := s.ml.RunPipeline(input.PipelineID, input.ModelType); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Pipeline started"})
}

func (s *Server) handlePredict(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ModelID  string    `json:"model_id"`
		Features []float64 `json:"features"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	prediction, err := s.ml.Predict(input.ModelID, input.Features)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]float64{"prediction": prediction})
}

func (s *Server) handleGetAll(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.ml.GetAll())
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.ml.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go ML Pipeline</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#673ab7}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#673ab7;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#673ab7}
.pipeline{background:#0f3460;padding:15px;border-radius:8px;margin:10px 0}
.running{border-left:4px solid #f39c12}.completed{border-left:4px solid #27ae60}
</style>
</head>
<body>
<h1>🤖 Go ML Pipeline</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>📊 Create Dataset</h3>
<input id="dsName" placeholder="Dataset name" value="sales_data">
<input id="dsFeatures" placeholder="Features (comma-sep)" value="age,income,score">
<input id="dsRows" type="number" placeholder="Rows" value="1000">
<button onclick="createDataset()">Create</button>
</div>
<div class="card">
<h3>🔧 Create & Run Pipeline</h3>
<select id="dsSelect"></select>
<select id="modelType"><option value="linear_regression">Linear Regression</option><option value="logistic_regression">Logistic Regression</option><option value="knn">KNN</option></select>
<button onclick="runPipeline()">Create & Run</button>
</div>
<div class="card">
<h3>📋 Pipelines & Models</h3>
<div id="pipelines"></div>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total_datasets+'</h3>Datasets</div>'+
        '<div class="stat"><h3>'+stats.total_models+'</h3>Models</div>'+
        '<div class="stat"><h3>'+stats.running+'</h3>Running</div>'+
        '<div class="stat"><h3>'+stats.completed+'</h3>Completed</div>';
    const all=await(await fetch('/api/all')).json();
    document.getElementById('dsSelect').innerHTML=(all.datasets||[]).map(d=>'<option value="'+d.id+'">'+d.name+'</option>').join('');
    document.getElementById('pipelines').innerHTML=(all.pipelines||[]).map(p=>
        '<div class="pipeline '+p.status+'"><strong>'+p.name+'</strong> - '+p.status+' ('+(p.current_stage||'idle')+')'+
        (p.model_id?' | Model: '+p.model_id:'')+'</div>'
    ).join('')+(all.models||[]).map(m=>
        '<div class="pipeline completed"><strong>'+m.name+'</strong> ('+m.type+') Accuracy: '+(m.metrics.accuracy*100).toFixed(1)+'%%</div>'
    ).join('')||'<p>No pipelines</p>';
}
async function createDataset(){
    await fetch('/api/datasets',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('dsName').value,features:document.getElementById('dsFeatures').value.split(','),rows:parseInt(document.getElementById('dsRows').value)})});loadData();
}
async function runPipeline(){
    const dsId=document.getElementById('dsSelect').value;
    const modelType=document.getElementById('modelType').value;
    const pipe=await(await fetch('/api/pipelines',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:'Pipeline_'+Date.now(),dataset_id:dsId,model_type:modelType})})).json();
    await fetch('/api/pipelines/run',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({pipeline_id:pipe.id,model_type:modelType})});
    loadData();
}
loadData();setInterval(loadData,2000);
</script>
</body>
</html>`)
}

func main() {
	ml := NewMLPipeline()

	// Create demo dataset
	ds := ml.CreateDataset("demo_dataset", []string{"feature1", "feature2", "feature3"}, 500)
	pipe := ml.CreatePipeline("Demo Pipeline", ds.ID, ModelLinearRegression)
	ml.RunPipeline(pipe.ID, ModelLinearRegression)

	server := NewServer(ml)

	addr := ":8080"
	fmt.Println("🤖 Go ML Pipeline")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/datasets       - Create dataset")
	fmt.Println("   POST /api/pipelines      - Create pipeline")
	fmt.Println("   POST /api/pipelines/run  - Run pipeline")
	fmt.Println("   POST /api/predict        - Make prediction")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
