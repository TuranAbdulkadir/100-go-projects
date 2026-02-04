# 📁 Go File Upload Server

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A file upload server with drag-drop interface, hash verification, and RESTful API.

## ✨ Features

- 📤 **Drag & Drop Upload** - Beautiful web interface
- 📥 **Download API** - Direct file downloads
- 🔐 **SHA256 Hashing** - File integrity verification
- 📊 **Storage Stats** - Track usage
- 🗑️ **Delete Files** - Remove uploaded files
- 📁 **Multi-file Upload** - Upload multiple files at once

## 🚀 Installation & Run

```bash
go build -o go-file-upload-server main.go
./go-file-upload-server
```

Open `http://localhost:8080` for the upload UI.

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/upload` | Upload file |
| GET | `/api/files` | List files |
| GET | `/api/stats` | Storage stats |
| DELETE | `/api/files/:id` | Delete file |
| GET | `/files/:id/:name` | Download |

## 📝 Usage

```bash
# Upload file
curl -X POST http://localhost:8080/api/upload \
  -F "file=@document.pdf"

# List files
curl http://localhost:8080/api/files

# Download file
curl http://localhost:8080/files/123/document.pdf -o doc.pdf

# Delete file
curl -X DELETE http://localhost:8080/api/files/123
```

## 📄 License

MIT License
