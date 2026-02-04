# ☸️ Go K8s Operator

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A Kubernetes operator simulation with CRD registration and reconciliation loop.

## ✨ Features

- 📦 **Resources** - CRUD operations
- 🔄 **Reconciliation** - Control loop
- 📋 **CRD Support** - Custom resources
- 📊 **Status Updates** - Resource status
- 🏷️ **Labels/Annotations**
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-k8s-operator main.go
./go-k8s-operator
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/resources` | Create |
| GET | `/api/resources` | List |
| GET | `/api/resources/:kind/:ns/:name` | Get |
| DELETE | `/api/resources/:kind/:ns/:name` | Delete |
| POST | `/api/crds` | Register CRD |

## 📝 Usage

```bash
# Create deployment
curl -X POST http://localhost:8080/api/resources \
  -d '{"apiVersion":"apps/v1","kind":"Deployment","metadata":{"name":"web","namespace":"default"},"spec":{"replicas":3}}'

# List deployments
curl "http://localhost:8080/api/resources?kind=Deployment"
```

## 📄 License

MIT License
