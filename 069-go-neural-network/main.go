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

// ActivationType represents activation functions
type ActivationType string

const (
	ActivationSigmoid ActivationType = "sigmoid"
	ActivationReLU    ActivationType = "relu"
	ActivationTanh    ActivationType = "tanh"
	ActivationSoftmax ActivationType = "softmax"
)

// Layer represents a neural network layer
type Layer struct {
	ID         int            `json:"id"`
	Size       int            `json:"size"`
	Activation ActivationType `json:"activation"`
	Weights    [][]float64    `json:"-"` // Weights to next layer
	Biases     []float64      `json:"-"`
	Output     []float64      `json:"-"`
}

// Network represents a neural network
type Network struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Layers       []*Layer `json:"layers"`
	LearningRate float64  `json:"learning_rate"`
	Epochs       int      `json:"epochs"`
	TrainedOn    int      `json:"trained_on"` // number of samples
	Loss         float64  `json:"loss"`
	Accuracy     float64  `json:"accuracy"`
	Status       string   `json:"status"` // created, training, trained
	CreatedAt    time.Time `json:"created_at"`
}

// NeuralNetworkEngine manages neural networks
type NeuralNetworkEngine struct {
	networks   map[string]*Network
	mu         sync.RWMutex
	networkID  int
}

// NewNeuralNetworkEngine creates a new engine
func NewNeuralNetworkEngine() *NeuralNetworkEngine {
	return &NeuralNetworkEngine{
		networks: make(map[string]*Network),
	}
}

// CreateNetwork creates a new neural network
func (nn *NeuralNetworkEngine) CreateNetwork(name string, layers []int, activations []ActivationType, learningRate float64) *Network {
	nn.mu.Lock()
	defer nn.mu.Unlock()

	nn.networkID++

	network := &Network{
		ID:           fmt.Sprintf("net_%d", nn.networkID),
		Name:         name,
		Layers:       make([]*Layer, len(layers)),
		LearningRate: learningRate,
		Status:       "created",
		CreatedAt:    time.Now(),
	}

	// Initialize layers
	for i, size := range layers {
		activation := ActivationSigmoid
		if i < len(activations) {
			activation = activations[i]
		}

		layer := &Layer{
			ID:         i,
			Size:       size,
			Activation: activation,
			Output:     make([]float64, size),
			Biases:     make([]float64, size),
		}

		// Initialize weights to next layer
		if i < len(layers)-1 {
			nextSize := layers[i+1]
			layer.Weights = make([][]float64, size)
			for j := 0; j < size; j++ {
				layer.Weights[j] = make([]float64, nextSize)
				for k := 0; k < nextSize; k++ {
					// Xavier initialization
					layer.Weights[j][k] = rand.NormFloat64() * math.Sqrt(2.0/float64(size+nextSize))
				}
			}
		}

		// Initialize biases
		for j := 0; j < size; j++ {
			layer.Biases[j] = rand.NormFloat64() * 0.01
		}

		network.Layers[i] = layer
	}

	nn.networks[network.ID] = network
	return network
}

// Train trains the network on sample data
func (nn *NeuralNetworkEngine) Train(networkID string, inputs [][]float64, targets [][]float64, epochs int) error {
	nn.mu.Lock()
	network, ok := nn.networks[networkID]
	if !ok {
		nn.mu.Unlock()
		return fmt.Errorf("network not found")
	}

	network.Status = "training"
	network.Epochs = epochs
	nn.mu.Unlock()

	go nn.trainNetwork(network, inputs, targets, epochs)
	return nil
}

// trainNetwork performs training loop
func (nn *NeuralNetworkEngine) trainNetwork(network *Network, inputs, targets [][]float64, epochs int) {
	for epoch := 0; epoch < epochs; epoch++ {
		totalLoss := 0.0
		correct := 0

		for i, input := range inputs {
			// Forward pass
			output := nn.forward(network, input)

			// Calculate loss
			loss := nn.calculateLoss(output, targets[i])
			totalLoss += loss

			// Check accuracy (for classification)
			if nn.argmax(output) == nn.argmax(targets[i]) {
				correct++
			}

			// Backward pass
			nn.backward(network, targets[i])
		}

		nn.mu.Lock()
		network.Loss = totalLoss / float64(len(inputs))
		network.Accuracy = float64(correct) / float64(len(inputs))
		network.TrainedOn = len(inputs)
		nn.mu.Unlock()

		// Simulate training time
		time.Sleep(50 * time.Millisecond)
	}

	nn.mu.Lock()
	network.Status = "trained"
	nn.mu.Unlock()
}

// forward performs forward propagation
func (nn *NeuralNetworkEngine) forward(network *Network, input []float64) []float64 {
	// Set input layer
	for i := 0; i < len(input) && i < len(network.Layers[0].Output); i++ {
		network.Layers[0].Output[i] = input[i]
	}

	// Forward through layers
	for l := 0; l < len(network.Layers)-1; l++ {
		layer := network.Layers[l]
		nextLayer := network.Layers[l+1]

		for j := 0; j < nextLayer.Size; j++ {
			sum := nextLayer.Biases[j]
			for i := 0; i < layer.Size; i++ {
				sum += layer.Output[i] * layer.Weights[i][j]
			}
			nextLayer.Output[j] = nn.activate(sum, nextLayer.Activation)
		}
	}

	return network.Layers[len(network.Layers)-1].Output
}

// backward performs backpropagation
func (nn *NeuralNetworkEngine) backward(network *Network, target []float64) {
	outputLayer := network.Layers[len(network.Layers)-1]

	// Calculate output layer deltas
	deltas := make([][]float64, len(network.Layers))
	deltas[len(network.Layers)-1] = make([]float64, outputLayer.Size)

	for i := 0; i < outputLayer.Size; i++ {
		error := target[i] - outputLayer.Output[i]
		deltas[len(network.Layers)-1][i] = error * nn.activateDerivative(outputLayer.Output[i], outputLayer.Activation)
	}

	// Backpropagate through hidden layers
	for l := len(network.Layers) - 2; l >= 0; l-- {
		layer := network.Layers[l]
		nextLayer := network.Layers[l+1]
		deltas[l] = make([]float64, layer.Size)

		for i := 0; i < layer.Size; i++ {
			error := 0.0
			for j := 0; j < nextLayer.Size; j++ {
				error += deltas[l+1][j] * layer.Weights[i][j]
			}
			deltas[l][i] = error * nn.activateDerivative(layer.Output[i], layer.Activation)
		}
	}

	// Update weights and biases
	for l := 0; l < len(network.Layers)-1; l++ {
		layer := network.Layers[l]
		nextLayer := network.Layers[l+1]

		for i := 0; i < layer.Size; i++ {
			for j := 0; j < nextLayer.Size; j++ {
				layer.Weights[i][j] += network.LearningRate * deltas[l+1][j] * layer.Output[i]
			}
		}

		for j := 0; j < nextLayer.Size; j++ {
			nextLayer.Biases[j] += network.LearningRate * deltas[l+1][j]
		}
	}
}

// Predict makes a prediction
func (nn *NeuralNetworkEngine) Predict(networkID string, input []float64) ([]float64, error) {
	nn.mu.RLock()
	defer nn.mu.RUnlock()

	network, ok := nn.networks[networkID]
	if !ok {
		return nil, fmt.Errorf("network not found")
	}

	output := nn.forward(network, input)
	result := make([]float64, len(output))
	copy(result, output)
	return result, nil
}

// activate applies activation function
func (nn *NeuralNetworkEngine) activate(x float64, activation ActivationType) float64 {
	switch activation {
	case ActivationSigmoid:
		return 1 / (1 + math.Exp(-x))
	case ActivationReLU:
		if x > 0 {
			return x
		}
		return 0
	case ActivationTanh:
		return math.Tanh(x)
	default:
		return x
	}
}

// activateDerivative calculates derivative
func (nn *NeuralNetworkEngine) activateDerivative(x float64, activation ActivationType) float64 {
	switch activation {
	case ActivationSigmoid:
		return x * (1 - x)
	case ActivationReLU:
		if x > 0 {
			return 1
		}
		return 0
	case ActivationTanh:
		return 1 - x*x
	default:
		return 1
	}
}

// calculateLoss calculates mean squared error
func (nn *NeuralNetworkEngine) calculateLoss(output, target []float64) float64 {
	sum := 0.0
	for i := 0; i < len(output) && i < len(target); i++ {
		diff := target[i] - output[i]
		sum += diff * diff
	}
	return sum / float64(len(output))
}

// argmax returns index of maximum value
func (nn *NeuralNetworkEngine) argmax(arr []float64) int {
	maxIdx := 0
	maxVal := arr[0]
	for i, v := range arr {
		if v > maxVal {
			maxVal = v
			maxIdx = i
		}
	}
	return maxIdx
}

// ListNetworks returns all networks
func (nn *NeuralNetworkEngine) ListNetworks() []*Network {
	nn.mu.RLock()
	defer nn.mu.RUnlock()

	result := make([]*Network, 0, len(nn.networks))
	for _, n := range nn.networks {
		result = append(result, n)
	}
	return result
}

// Server handles HTTP requests
type Server struct {
	engine *NeuralNetworkEngine
}

func NewServer(engine *NeuralNetworkEngine) *Server {
	return &Server{engine: engine}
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
	case path == "/api/networks" && r.Method == "GET":
		s.handleListNetworks(w, r)
	case path == "/api/networks" && r.Method == "POST":
		s.handleCreateNetwork(w, r)
	case path == "/api/train" && r.Method == "POST":
		s.handleTrain(w, r)
	case path == "/api/predict" && r.Method == "POST":
		s.handlePredict(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListNetworks(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.engine.ListNetworks())
}

func (s *Server) handleCreateNetwork(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name         string           `json:"name"`
		Layers       []int            `json:"layers"`
		Activations  []ActivationType `json:"activations"`
		LearningRate float64          `json:"learning_rate"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.LearningRate == 0 {
		input.LearningRate = 0.1
	}

	json.NewEncoder(w).Encode(s.engine.CreateNetwork(input.Name, input.Layers, input.Activations, input.LearningRate))
}

func (s *Server) handleTrain(w http.ResponseWriter, r *http.Request) {
	var input struct {
		NetworkID string       `json:"network_id"`
		Inputs    [][]float64  `json:"inputs"`
		Targets   [][]float64  `json:"targets"`
		Epochs    int          `json:"epochs"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.Epochs == 0 {
		input.Epochs = 100
	}

	if err := s.engine.Train(input.NetworkID, input.Inputs, input.Targets, input.Epochs); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Training started"})
}

func (s *Server) handlePredict(w http.ResponseWriter, r *http.Request) {
	var input struct {
		NetworkID string    `json:"network_id"`
		Input     []float64 `json:"input"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	output, err := s.engine.Predict(input.NetworkID, input.Input)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"output": output})
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Neural Network</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#e91e63}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#e91e63;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.network{background:#0f3460;padding:15px;border-radius:8px;margin:10px 0}
.stats{display:grid;grid-template-columns:repeat(3,1fr);gap:10px;margin-top:10px}
.stat{background:#16213e;padding:10px;border-radius:5px;text-align:center}
.stat h3{margin:0;color:#e91e63}
</style>
</head>
<body>
<h1>🧠 Go Neural Network</h1>
<div class="card">
<h3>➕ Create Network</h3>
<input id="netName" placeholder="Name" value="XOR Network">
<input id="netLayers" placeholder="Layers (comma sep)" value="2,4,1">
<input id="netLR" type="number" step="0.01" placeholder="Learning Rate" value="0.5">
<button onclick="createNetwork()">Create</button>
</div>
<div class="card">
<h3>🎯 Train XOR</h3>
<select id="netSelect"></select>
<button onclick="trainXOR()">Train XOR Problem</button>
</div>
<div class="card">
<h3>📋 Networks</h3>
<div id="networks"></div>
</div>
<script>
async function loadData(){
    const nets=await(await fetch('/api/networks')).json();
    document.getElementById('networks').innerHTML=(nets||[]).map(n=>
        '<div class="network"><strong>'+n.name+'</strong> ('+n.layers.map(l=>l.size).join(' → ')+') - '+n.status+
        '<div class="stats"><div class="stat"><h3>'+(n.accuracy*100).toFixed(1)+'%%</h3>Accuracy</div>'+
        '<div class="stat"><h3>'+n.loss.toFixed(4)+'</h3>Loss</div>'+
        '<div class="stat"><h3>'+n.epochs+'</h3>Epochs</div></div></div>'
    ).join('')||'<p>No networks</p>';
    document.getElementById('netSelect').innerHTML=(nets||[]).map(n=>'<option value="'+n.id+'">'+n.name+'</option>').join('');
}
async function createNetwork(){
    const layers=document.getElementById('netLayers').value.split(',').map(x=>parseInt(x.trim()));
    await fetch('/api/networks',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('netName').value,layers:layers,learning_rate:parseFloat(document.getElementById('netLR').value)
    })});loadData();
}
async function trainXOR(){
    const netId=document.getElementById('netSelect').value;
    const inputs=[[0,0],[0,1],[1,0],[1,1]];
    const targets=[[0],[1],[1],[0]];
    await fetch('/api/train',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        network_id:netId,inputs:inputs,targets:targets,epochs:500
    })});loadData();
}
loadData();setInterval(loadData,1000);
</script>
</body>
</html>`)
}

func main() {
	engine := NewNeuralNetworkEngine()

	// Create demo network
	engine.CreateNetwork("Demo Network", []int{2, 4, 1}, []ActivationType{ActivationSigmoid, ActivationSigmoid, ActivationSigmoid}, 0.5)

	server := NewServer(engine)

	addr := ":8080"
	fmt.Println("🧠 Go Neural Network")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET/POST /api/networks  - List/Create")
	fmt.Println("   POST /api/train         - Train network")
	fmt.Println("   POST /api/predict       - Make prediction")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
