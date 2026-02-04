# 📋 Go Log Analyzer

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A powerful log file analyzer with pattern detection, level filtering, and hourly distribution analysis.

## ✨ Features

- 📊 **Multi-Format Support** - Apache, Syslog, ISO timestamp, and standard formats
- 🔍 **Pattern Detection** - Automatically identifies recurring error patterns
- ⏰ **Hourly Distribution** - Visualize log activity by hour
- 🎨 **Level Analysis** - Color-coded level distribution (ERROR, WARN, INFO, DEBUG)
- 🔎 **Search & Filter** - Filter by level or search text
- 📈 **Statistics** - Parse rate, source distribution, and more

## 🚀 Installation

```bash
go build -o go-log-analyzer main.go
```

## 📖 Usage

```bash
# Analyze a log file
./go-log-analyzer app.log

# Filter by level
./go-log-analyzer -level ERROR app.log

# Search for text
./go-log-analyzer -search "connection" app.log

# Show last 10 entries
./go-log-analyzer -level ERROR -last 10 -show app.log
```

## 🛠️ Options

| Flag | Description |
|------|-------------|
| `-level` | Filter by log level (ERROR, WARN, INFO, DEBUG) |
| `-search` | Search for text in messages |
| `-last` | Show only last N entries |
| `-show` | Display filtered log entries |

## 📝 Supported Formats

- Apache/Nginx combined log format
- Syslog format
- ISO timestamp format (2024-01-01T12:00:00)
- Standard application logs ([LEVEL] message)

## 📊 Example Output

```
📊 Log Analysis Report
════════════════════════════════════════════════════════════

📈 Summary:
   Total Lines:    10000
   Parsed Entries: 9856
   Parse Rate:     98.6%

📊 Log Levels:
   ERROR   234 ████
   WARN    567 ████████
   INFO   8234 ████████████████████████████████████
   DEBUG   821 ██████████

🔍 Top Error/Warning Patterns:
   1. [45] Connection refused to <IP>:<N>
   2. [32] Timeout after <N>ms
   3. [28] Invalid request from <IP>
```

## 📄 License

MIT License
