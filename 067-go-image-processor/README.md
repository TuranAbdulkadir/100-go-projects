# 🖼️ Go Image Processor

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

An image processing library with filters and transforms.

## ✨ Features

- 🎨 **Filters** - Grayscale, Sepia
- ☀️ **Adjustments** - Brightness, Contrast
- 🔄 **Transforms** - Flip, Resize
- 🌫️ **Effects** - Blur
- 📐 **Operations** - Crop
- 🎨 **Web Dashboard**

## 🚀 Installation & Run

```bash
go build -o go-image-processor main.go
./go-image-processor
```

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET/POST | `/api/images` | List/Create |
| POST | `/api/transform` | Apply transform |

## 📝 Transform Types

- `grayscale` - B&W conversion
- `sepia` - Vintage tone
- `blur` - Box blur
- `flip` - Horizontal/Vertical
- `brightness` - Adjust light
- `contrast` - Adjust contrast

## 📄 License

MIT License
