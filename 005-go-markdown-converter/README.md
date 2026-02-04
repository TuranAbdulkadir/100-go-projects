# 📝 Go Markdown Converter

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A feature-rich Markdown to HTML converter with beautiful styling and syntax highlighting.

## ✨ Features

- 📄 **Full Markdown Support** - Headers, bold, italic, strikethrough, links, images
- 💻 **Code Blocks** - Fenced code blocks with language classes
- 📊 **Tables** - Full table support with headers
- 📋 **Lists** - Ordered and unordered lists
- 💬 **Blockquotes** - Nested blockquote support
- 🎨 **Beautiful CSS** - Built-in modern styling
- 📁 **File I/O** - Read from file or stdin

## 🚀 Installation

```bash
go build -o go-markdown-converter main.go
```

## 📖 Usage

```bash
# Convert a Markdown file
./go-markdown-converter -file README.md

# Specify output file
./go-markdown-converter -file input.md -output output.html

# Custom title
./go-markdown-converter -file doc.md -title "My Document"

# Fragment only (no HTML wrapper)
./go-markdown-converter -file doc.md -standalone=false

# From stdin
cat README.md | ./go-markdown-converter
```

## 🛠️ Options

| Flag | Default | Description |
|------|---------|-------------|
| `-file` | - | Input Markdown file |
| `-output` | - | Output HTML file |
| `-title` | "Markdown Document" | HTML document title |
| `-standalone` | true | Generate full HTML document |

## 📝 Supported Syntax

```markdown
# Headers (h1-h6)
**bold** and *italic*
~~strikethrough~~
`inline code`
[links](url) and ![images](url)
> blockquotes
- unordered lists
1. ordered lists
| tables | supported |

​```language
code blocks
​```
```

## 📄 License

MIT License
