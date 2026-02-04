# ⚡ Go Circuit Breaker

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

Implementation of the circuit breaker pattern for fault-tolerant microservices.

## ✨ Features

- 🔒 **Closed State** - Normal operation
- 🔓 **Open State** - Rejecting calls
- ⚡ **Half-Open** - Testing recovery
- 📊 **Configurable Thresholds**
- ⏱️ **Timeout Recovery**
- 📈 **Statistics Tracking**

## 🚀 Installation & Run

```bash
go build -o go-circuit-breaker main.go
./go-circuit-breaker
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/breakers` | List all |
| POST | `/api/breakers` | Create |
| GET | `/api/breakers/:name` | Get one |
| POST | `/api/call` | Simulate call |
| POST | `/api/reset` | Reset |

## 📝 Usage

```go
cb := NewCircuitBreaker("service", CircuitBreakerConfig{
    FailureThreshold: 5,
    SuccessThreshold: 2,
    Timeout:          30 * time.Second,
})

err := cb.Execute(func() error {
    // Call external service
    return callService()
})

if err == ErrCircuitOpen {
    // Circuit is open, fail fast
}
```

## 📄 License

MIT License
