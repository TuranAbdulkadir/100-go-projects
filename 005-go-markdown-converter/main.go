package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// MarkdownConverter converts Markdown to HTML
type MarkdownConverter struct {
	Title      string
	CSS        string
	StandAlone bool
}

// NewMarkdownConverter creates a new converter
func NewMarkdownConverter(title string, standAlone bool) *MarkdownConverter {
	return &MarkdownConverter{
		Title:      title,
		StandAlone: standAlone,
		CSS:        defaultCSS,
	}
}

// Convert converts Markdown text to HTML
func (mc *MarkdownConverter) Convert(markdown string) string {
	html := markdown

	// Code blocks (must be first to prevent other transformations)
	html = mc.convertCodeBlocks(html)

	// Inline code
	html = regexp.MustCompile("`([^`]+)`").ReplaceAllString(html, "<code>$1</code>")

	// Headers
	html = regexp.MustCompile(`(?m)^###### (.+)$`).ReplaceAllString(html, "<h6>$1</h6>")
	html = regexp.MustCompile(`(?m)^##### (.+)$`).ReplaceAllString(html, "<h5>$1</h5>")
	html = regexp.MustCompile(`(?m)^#### (.+)$`).ReplaceAllString(html, "<h4>$1</h4>")
	html = regexp.MustCompile(`(?m)^### (.+)$`).ReplaceAllString(html, "<h3>$1</h3>")
	html = regexp.MustCompile(`(?m)^## (.+)$`).ReplaceAllString(html, "<h2>$1</h2>")
	html = regexp.MustCompile(`(?m)^# (.+)$`).ReplaceAllString(html, "<h1>$1</h1>")

	// Bold and italic
	html = regexp.MustCompile(`\*\*\*(.+?)\*\*\*`).ReplaceAllString(html, "<strong><em>$1</em></strong>")
	html = regexp.MustCompile(`\*\*(.+?)\*\*`).ReplaceAllString(html, "<strong>$1</strong>")
	html = regexp.MustCompile(`\*(.+?)\*`).ReplaceAllString(html, "<em>$1</em>")
	html = regexp.MustCompile(`__(.+?)__`).ReplaceAllString(html, "<strong>$1</strong>")
	html = regexp.MustCompile(`_(.+?)_`).ReplaceAllString(html, "<em>$1</em>")

	// Strikethrough
	html = regexp.MustCompile(`~~(.+?)~~`).ReplaceAllString(html, "<del>$1</del>")

	// Links and images
	html = regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`).ReplaceAllString(html, `<img src="$2" alt="$1">`)
	html = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`).ReplaceAllString(html, `<a href="$2">$1</a>`)

	// Blockquotes
	html = mc.convertBlockquotes(html)

	// Horizontal rules
	html = regexp.MustCompile(`(?m)^(-{3,}|\*{3,}|_{3,})$`).ReplaceAllString(html, "<hr>")

	// Lists
	html = mc.convertLists(html)

	// Tables
	html = mc.convertTables(html)

	// Paragraphs
	html = mc.convertParagraphs(html)

	// Wrap in HTML document if standalone
	if mc.StandAlone {
		html = mc.wrapInHTML(html)
	}

	return html
}

// convertCodeBlocks converts fenced code blocks
func (mc *MarkdownConverter) convertCodeBlocks(text string) string {
	re := regexp.MustCompile("(?s)```(\\w*)\\n(.*?)```")
	return re.ReplaceAllStringFunc(text, func(match string) string {
		parts := re.FindStringSubmatch(match)
		lang := parts[1]
		code := template.HTMLEscapeString(parts[2])
		if lang != "" {
			return fmt.Sprintf(`<pre><code class="language-%s">%s</code></pre>`, lang, code)
		}
		return fmt.Sprintf("<pre><code>%s</code></pre>", code)
	})
}

// convertBlockquotes converts blockquote syntax
func (mc *MarkdownConverter) convertBlockquotes(text string) string {
	lines := strings.Split(text, "\n")
	var result []string
	inBlockquote := false

	for _, line := range lines {
		if strings.HasPrefix(line, "> ") {
			content := strings.TrimPrefix(line, "> ")
			if !inBlockquote {
				result = append(result, "<blockquote>")
				inBlockquote = true
			}
			result = append(result, content)
		} else {
			if inBlockquote {
				result = append(result, "</blockquote>")
				inBlockquote = false
			}
			result = append(result, line)
		}
	}

	if inBlockquote {
		result = append(result, "</blockquote>")
	}

	return strings.Join(result, "\n")
}

// convertLists converts unordered and ordered lists
func (mc *MarkdownConverter) convertLists(text string) string {
	lines := strings.Split(text, "\n")
	var result []string
	inList := ""

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Unordered list
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			content := trimmed[2:]
			if inList != "ul" {
				if inList != "" {
					result = append(result, "</"+inList+">")
				}
				result = append(result, "<ul>")
				inList = "ul"
			}
			result = append(result, "<li>"+content+"</li>")
			continue
		}

		// Ordered list
		if matched, _ := regexp.MatchString(`^\d+\. `, trimmed); matched {
			content := regexp.MustCompile(`^\d+\. `).ReplaceAllString(trimmed, "")
			if inList != "ol" {
				if inList != "" {
					result = append(result, "</"+inList+">")
				}
				result = append(result, "<ol>")
				inList = "ol"
			}
			result = append(result, "<li>"+content+"</li>")
			continue
		}

		// End list
		if inList != "" && trimmed == "" {
			result = append(result, "</"+inList+">")
			inList = ""
		}
		result = append(result, line)
	}

	if inList != "" {
		result = append(result, "</"+inList+">")
	}

	return strings.Join(result, "\n")
}

// convertTables converts markdown tables to HTML
func (mc *MarkdownConverter) convertTables(text string) string {
	lines := strings.Split(text, "\n")
	var result []string
	inTable := false
	headerDone := false

	for i, line := range lines {
		if strings.Contains(line, "|") && strings.Count(line, "|") >= 2 {
			// Check if next line is separator
			if !inTable {
				if i+1 < len(lines) && regexp.MustCompile(`^\|?[\s\-:|]+\|?$`).MatchString(lines[i+1]) {
					result = append(result, "<table>")
					inTable = true
					headerDone = false
				}
			}

			if inTable {
				// Skip separator line
				if regexp.MustCompile(`^\|?[\s\-:|]+\|?$`).MatchString(line) {
					headerDone = true
					continue
				}

				cells := strings.Split(strings.Trim(line, "|"), "|")
				if !headerDone {
					result = append(result, "<thead><tr>")
					for _, cell := range cells {
						result = append(result, "<th>"+strings.TrimSpace(cell)+"</th>")
					}
					result = append(result, "</tr></thead><tbody>")
				} else {
					result = append(result, "<tr>")
					for _, cell := range cells {
						result = append(result, "<td>"+strings.TrimSpace(cell)+"</td>")
					}
					result = append(result, "</tr>")
				}
				continue
			}
		} else if inTable {
			result = append(result, "</tbody></table>")
			inTable = false
		}
		result = append(result, line)
	}

	if inTable {
		result = append(result, "</tbody></table>")
	}

	return strings.Join(result, "\n")
}

// convertParagraphs wraps text blocks in paragraph tags
func (mc *MarkdownConverter) convertParagraphs(text string) string {
	lines := strings.Split(text, "\n")
	var result []string
	var paragraph []string

	flushParagraph := func() {
		if len(paragraph) > 0 {
			content := strings.Join(paragraph, " ")
			if content != "" && !strings.HasPrefix(content, "<") {
				result = append(result, "<p>"+content+"</p>")
			} else {
				result = append(result, content)
			}
			paragraph = nil
		}
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Skip if it's already HTML
		if strings.HasPrefix(trimmed, "<") || trimmed == "" {
			flushParagraph()
			result = append(result, line)
			continue
		}

		paragraph = append(paragraph, trimmed)
	}

	flushParagraph()
	return strings.Join(result, "\n")
}

// wrapInHTML wraps content in a full HTML document
func (mc *MarkdownConverter) wrapInHTML(content string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>%s</title>
    <style>%s</style>
</head>
<body>
    <div class="container">
%s
    </div>
</body>
</html>`, mc.Title, mc.CSS, content)
}

const defaultCSS = `
body {
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
    line-height: 1.6;
    color: #333;
    max-width: 800px;
    margin: 0 auto;
    padding: 20px;
    background: #f5f5f5;
}
.container {
    background: white;
    padding: 40px;
    border-radius: 8px;
    box-shadow: 0 2px 10px rgba(0,0,0,0.1);
}
h1, h2, h3, h4, h5, h6 { color: #2c3e50; margin-top: 24px; }
h1 { border-bottom: 2px solid #3498db; padding-bottom: 10px; }
code { background: #f4f4f4; padding: 2px 6px; border-radius: 3px; font-family: monospace; }
pre { background: #2d2d2d; color: #f8f8f2; padding: 16px; border-radius: 6px; overflow-x: auto; }
pre code { background: none; color: inherit; }
blockquote { border-left: 4px solid #3498db; margin: 0; padding-left: 20px; color: #666; }
table { border-collapse: collapse; width: 100%; margin: 20px 0; }
th, td { border: 1px solid #ddd; padding: 12px; text-align: left; }
th { background: #3498db; color: white; }
tr:nth-child(even) { background: #f9f9f9; }
a { color: #3498db; }
img { max-width: 100%; height: auto; }
hr { border: none; border-top: 2px solid #eee; margin: 30px 0; }
`

func main() {
	inputFile := flag.String("file", "", "Input Markdown file")
	outputFile := flag.String("output", "", "Output HTML file")
	title := flag.String("title", "Markdown Document", "HTML document title")
	standalone := flag.Bool("standalone", true, "Generate standalone HTML document")
	flag.Parse()

	var input []byte
	var err error

	if *inputFile != "" {
		input, err = os.ReadFile(*inputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Read from stdin
		scanner := bufio.Scanner(os.Stdin)
		var buffer bytes.Buffer
		for scanner.Scan() {
			buffer.WriteString(scanner.Text() + "\n")
		}
		input = buffer.Bytes()
	}

	converter := NewMarkdownConverter(*title, *standalone)
	html := converter.Convert(string(input))

	if *outputFile != "" {
		err = os.WriteFile(*outputFile, []byte(html), 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✅ Converted to %s\n", *outputFile)
	} else {
		// Auto-generate output filename
		if *inputFile != "" {
			base := strings.TrimSuffix(filepath.Base(*inputFile), filepath.Ext(*inputFile))
			outPath := base + ".html"
			os.WriteFile(outPath, []byte(html), 0644)
			fmt.Printf("✅ Converted to %s\n", outPath)
		} else {
			fmt.Println(html)
		}
	}
}
