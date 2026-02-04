# 🚀 Go CI/CD Runner

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A CI/CD pipeline runner with step execution and parallel workers.

## ✨ Features

- 🔄 **Pipelines** - Multi-step workflows
- 👷 **Worker Pool** - Parallel execution
- 📊 **Step Tracking** - Progress & logs
- 📝 **Configs** - Reusable definitions
- ⏹️ **Cancelation** - Stop running
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-cicd-runner main.go
./go-cicd-runner
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/pipelines` | List all |
| POST | `/api/pipelines` | Trigger |
| GET | `/api/pipelines/:id` | Get details |
| POST | `/api/pipelines/:id/cancel` | Cancel |
| POST | `/api/configs` | Register config |

## 📝 Usage

```bash
# Trigger pipeline
curl -X POST http://localhost:8080/api/pipelines \
  -d '{"config":"build-test","branch":"main"}'

# Get pipeline status
curl http://localhost:8080/api/pipelines/run_1
```

## 📄 License

MIT License
