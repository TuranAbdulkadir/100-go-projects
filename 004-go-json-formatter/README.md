# 🎨 Go JSON Formatter

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A powerful JSON formatting tool with syntax highlighting, validation, and minification.

## ✨ Features

- 🎨 **Syntax Highlighting** - Color-coded output for easy reading
- ✅ **Validation** - Check if JSON is valid with detailed error messages
- 📊 **Statistics** - Analyze JSON structure (objects, arrays, depth)
- 📦 **Minification** - Compress JSON to minimum size
- 🔤 **Key Sorting** - Sort object keys alphabetically
- 📥 **Multiple Input** - File, stdin, or command line argument

## 🚀 Installation

```bash
go build -o go-json-formatter main.go
```

## 📖 Usage

```bash
# Format JSON from command line
./go-json-formatter '{"name":"John","age":30}'

# Format JSON from file
./go-json-formatter -file data.json

# Pipe JSON through stdin
cat data.json | ./go-json-formatter

# Minify JSON
./go-json-formatter -compact -file data.json

# Validate and show stats
./go-json-formatter -validate -file data.json

# Sort keys alphabetically
./go-json-formatter -sort -file data.json

# Save to file
./go-json-formatter -file input.json -output output.json
```

## 🛠️ Options

| Flag | Default | Description |
|------|---------|-------------|
| `-indent` | 2 | Number of spaces for indentation |
| `-sort` | false | Sort object keys alphabetically |
| `-compact` | false | Minify JSON output |
| `-color` | true | Enable syntax highlighting |
| `-validate` | false | Validate JSON and show statistics |
| `-file` | - | Input file path |
| `-output` | - | Output file path |

## 📝 Example Output

**Input:**
```json
{"name":"John","age":30,"active":true,"data":null}
```

**Formatted Output:**
```json
{
  "name": "John",
  "age": 30,
  "active": true,
  "data": null
}
```

**Validation Output:**
```
✅ Valid JSON

📊 Statistics:
   Objects: 1
   Arrays:  0
   Strings: 1
   Numbers: 1
   Bools:   1
   Nulls:   1
   Depth:   1
```

## 📄 License

MIT License
