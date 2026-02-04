# 🔍 Go Duplicate Finder

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A fast, concurrent duplicate file finder that uses hash-based detection to identify duplicate files.

## ✨ Features

- ⚡ **Fast Scanning** - Concurrent file hashing with goroutines
- 🎯 **Accurate Detection** - SHA256 or quick MD5 hash options
- 📊 **Detailed Reports** - File groups, sizes, and wasted space
- 🔧 **Flexible Filtering** - By size, extension, or hidden files
- 💾 **Space Savings** - Shows recoverable disk space

## 🚀 Installation

```bash
go build -o go-duplicate-finder main.go
```

## 📖 Usage

```bash
# Scan current directory
./go-duplicate-finder

# Scan specific directory
./go-duplicate-finder /path/to/scan

# Scan only images
./go-duplicate-finder -ext jpg,png,gif ~/Photos

# Use full hash (more accurate)
./go-duplicate-finder -full /path

# Set minimum file size (10KB)
./go-duplicate-finder -min 10240
```

## 🛠️ Options

| Flag | Default | Description |
|------|---------|-------------|
| `-min` | 1024 | Minimum file size in bytes |
| `-full` | false | Use full SHA256 hash (slower, more accurate) |
| `-show` | true | Show paths of duplicate files |
| `-no-hidden` | true | Ignore hidden files and directories |
| `-ext` | - | Comma-separated list of extensions |

## 📝 Example Output

```
🔍 Go Duplicate Finder
════════════════════════════════════════════════════════════
📂 Scanning: ./Documents
   Min Size: 1.0 KiB

📂 Scanning files...
🔍 Calculating hashes for potential duplicates...

📊 Duplicate Finder Report
════════════════════════════════════════════════════════════

📈 Summary:
   Total Files Scanned: 1234
   Total Size:          2.5 GiB
   Duplicate Groups:    15
   Duplicate Files:     42
   Wasted Space:        156.3 MiB

📁 Duplicate Groups:
────────────────────────────────────────────────────────────

🔹 Group 1 (3 files, 15.2 MiB each):
   ├── ./Documents/backup/video.mp4
   ├── ./Documents/old/video.mp4
   └── ./Documents/video.mp4

💡 Recommendations:
   You can save 156.3 MiB by removing duplicate files.
```

## 📄 License

MIT License
