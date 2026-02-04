# ☁️ Go Cloud Storage

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

An S3-compatible object storage with buckets and file management.

## ✨ Features

- 🪣 **Buckets** - Organize objects
- 📤 **Upload** - Store files
- 📥 **Download** - Retrieve files
- 🏷️ **ETags** - Content hashing
- 📋 **Listing** - Browse objects
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-cloud-storage main.go
./go-cloud-storage
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/buckets` | List buckets |
| POST | `/api/buckets` | Create bucket |
| DELETE | `/api/buckets/:name` | Delete bucket |
| POST | `/api/objects` | Upload object |
| GET | `/api/objects/:bucket/:key` | Download |
| DELETE | `/api/objects/:bucket/:key` | Delete |

## 📝 Usage

```bash
# Create bucket
curl -X POST http://localhost:8080/api/buckets \
  -d '{"name":"my-bucket"}'

# Upload file
curl -X POST "http://localhost:8080/api/objects?bucket=my-bucket&key=file.txt" \
  -d "Hello World"
```

## 📄 License

MIT License
