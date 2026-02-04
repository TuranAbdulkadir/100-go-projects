# 🗂️ Go File Organizer

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Platform](https://img.shields.io/badge/Platform-Cross--Platform-blue?style=for-the-badge)

A powerful CLI tool that automatically organizes files in a directory by their extension into categorized folders.

## ✨ Features

- 📁 **Smart Categorization** - Automatically sorts files into Images, Documents, Videos, Audio, Archives, Code, Data, and more
- 🔍 **Dry Run Mode** - Preview changes before applying them
- 📊 **Statistics** - View organization summary after completion
- ⚡ **Fast** - Uses efficient file operations with rename fallback to copy
- 🌍 **Cross-Platform** - Works on Windows, macOS, and Linux

## 🚀 Installation

```bash
go build -o go-file-organizer main.go
```

## 📖 Usage

```bash
# Organize current directory
./go-file-organizer

# Organize a specific directory
./go-file-organizer ~/Downloads

# Preview changes without moving files
./go-file-organizer --dry-run

# Quiet mode (less output)
./go-file-organizer -q
```

## 📂 Supported Categories

| Category | Extensions |
|----------|------------|
| Images | jpg, jpeg, png, gif, bmp, svg, webp, ico |
| Documents | pdf, doc, docx, xls, xlsx, ppt, pptx, txt, rtf |
| Videos | mp4, avi, mkv, mov, wmv, flv, webm |
| Audio | mp3, wav, flac, aac, ogg, wma, m4a |
| Archives | zip, rar, 7z, tar, gz, bz2 |
| Code | go, py, js, ts, html, css, java, cpp, c, rs, rb |
| Data | json, xml, csv, yaml, yml, sql |
| Executables | exe, msi, dmg, app, deb, rpm |
| Others | All other file types |

## 🛠️ Options

| Flag | Description |
|------|-------------|
| `-d, --dry-run` | Show what would be moved without actually moving |
| `-q, --quiet` | Suppress verbose output |
| `-h, --help` | Show help message |

## 📝 Example Output

```
🗂️  Go File Organizer
========================================
📂 Target Directory: ./Downloads

Moving: photo.jpg -> Images/
Moving: report.pdf -> Documents/
Moving: song.mp3 -> Audio/

✅ Successfully organized 3 files!

📊 Organization Statistics:
------------------------------
  📁 Images         : 1 files
  📁 Documents      : 1 files
  📁 Audio          : 1 files
```

## 📄 License

MIT License - feel free to use in your projects!
