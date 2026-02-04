# 🧠 Go Neural Network

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A neural network implementation from scratch.

## ✨ Features

- 🔢 **Layers** - Configurable architecture
- ⚡ **Activations** - Sigmoid/ReLU/Tanh
- 📚 **Training** - Backpropagation
- 📈 **Metrics** - Loss & Accuracy
- 🎯 **Prediction** - Inference
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-neural-network main.go
./go-neural-network
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET/POST | `/api/networks` | List/Create |
| POST | `/api/train` | Train network |
| POST | `/api/predict` | Predict |

## 📝 Usage

```bash
# Create network
curl -X POST http://localhost:8080/api/networks \
  -d '{"name":"XOR","layers":[2,4,1],"learning_rate":0.5}'
```

## 📄 License

MIT License
