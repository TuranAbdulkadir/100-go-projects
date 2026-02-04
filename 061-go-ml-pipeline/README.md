# 🤖 Go ML Pipeline

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A machine learning pipeline manager with training and prediction.

## ✨ Features

- 📊 **Datasets** - Synthetic data
- 🔧 **Pipelines** - Multi-stage
- 🧠 **Training** - Model training
- 📈 **Metrics** - Accuracy/F1/R2
- 🔮 **Predict** - Inference
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-ml-pipeline main.go
./go-ml-pipeline
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/datasets` | Create dataset |
| POST | `/api/pipelines` | Create pipeline |
| POST | `/api/pipelines/run` | Run pipeline |
| POST | `/api/predict` | Predict |

## 📝 Usage

```bash
# Create dataset
curl -X POST http://localhost:8080/api/datasets \
  -d '{"name":"sales","features":["age","income"],"rows":1000}'
```

## 📄 License

MIT License
