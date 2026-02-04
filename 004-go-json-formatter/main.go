package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// JSONFormatter handles JSON formatting operations
type JSONFormatter struct {
	Indent      string
	SortKeys    bool
	Compact     bool
	ColorOutput bool
}

// Color codes for syntax highlighting
const (
	ColorReset  = "\033[0m"
	ColorKey    = "\033[36m"  // Cyan
	ColorString = "\033[32m"  // Green
	ColorNumber = "\033[33m"  // Yellow
	ColorBool   = "\033[35m"  // Magenta
	ColorNull   = "\033[31m"  // Red
	ColorBrace  = "\033[37m"  // White
)

// NewJSONFormatter creates a new JSON formatter
func NewJSONFormatter(indent string, sortKeys, compact, colorOutput bool) *JSONFormatter {
	return &JSONFormatter{
		Indent:      indent,
		SortKeys:    sortKeys,
		Compact:     compact,
		ColorOutput: colorOutput,
	}
}

// Format formats JSON data
func (jf *JSONFormatter) Format(data []byte) ([]byte, error) {
	// First, validate the JSON
	var parsed interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	// Sort keys if requested
	if jf.SortKeys {
		parsed = jf.sortKeys(parsed)
	}

	// Format the output
	var output []byte
	var err error

	if jf.Compact {
		output, err = json.Marshal(parsed)
	} else {
		output, err = json.MarshalIndent(parsed, "", jf.Indent)
	}

	if err != nil {
		return nil, err
	}

	// Apply color if requested
	if jf.ColorOutput && !jf.Compact {
		output = jf.colorize(output)
	}

	return output, nil
}

// sortKeys recursively sorts map keys
func (jf *JSONFormatter) sortKeys(v interface{}) interface{} {
	switch value := v.(type) {
	case map[string]interface{}:
		sorted := make(map[string]interface{})
		keys := make([]string, 0, len(value))
		for k := range value {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			sorted[k] = jf.sortKeys(value[k])
		}
		return sorted
	case []interface{}:
		for i, item := range value {
			value[i] = jf.sortKeys(item)
		}
		return value
	default:
		return v
	}
}

// colorize adds ANSI color codes to JSON output
func (jf *JSONFormatter) colorize(data []byte) []byte {
	var result bytes.Buffer
	inString := false
	isKey := true
	
	for i := 0; i < len(data); i++ {
		c := data[i]
		
		switch {
		case c == '"':
			if i > 0 && data[i-1] == '\\' {
				result.WriteByte(c)
				continue
			}
			
			if !inString {
				// Starting a string
				inString = true
				// Find end of string to determine if it's a value
				end := i + 1
				for end < len(data) && !(data[end] == '"' && data[end-1] != '\\') {
					end++
				}
				if isKey {
					result.WriteString(ColorKey)
				} else {
					result.WriteString(ColorString)
				}
				result.WriteByte(c)
			} else {
				// Ending a string
				result.WriteByte(c)
				result.WriteString(ColorReset)
				inString = false
			}
			
		case c == ':' && !inString:
			result.WriteByte(c)
			isKey = false
			
		case (c == ',' || c == '{' || c == '[') && !inString:
			if c == '{' || c == '[' {
				result.WriteString(ColorBrace)
			}
			result.WriteByte(c)
			if c == '{' || c == '[' {
				result.WriteString(ColorReset)
			}
			isKey = (c == ',' || c == '{')
			
		case (c == '}' || c == ']') && !inString:
			result.WriteString(ColorBrace)
			result.WriteByte(c)
			result.WriteString(ColorReset)
			
		case !inString && (c >= '0' && c <= '9' || c == '-' || c == '.'):
			// Number
			result.WriteString(ColorNumber)
			result.WriteByte(c)
			for i+1 < len(data) && (data[i+1] >= '0' && data[i+1] <= '9' || data[i+1] == '.' || data[i+1] == 'e' || data[i+1] == 'E' || data[i+1] == '+' || data[i+1] == '-') {
				i++
				result.WriteByte(data[i])
			}
			result.WriteString(ColorReset)
			
		case !inString && (c == 't' || c == 'f'):
			// Boolean
			result.WriteString(ColorBool)
			word := ""
			if c == 't' {
				word = "true"
			} else {
				word = "false"
			}
			result.WriteString(word)
			i += len(word) - 1
			result.WriteString(ColorReset)
			
		case !inString && c == 'n':
			// Null
			result.WriteString(ColorNull)
			result.WriteString("null")
			i += 3
			result.WriteString(ColorReset)
			
		default:
			result.WriteByte(c)
		}
	}
	
	return result.Bytes()
}

// Validate checks if JSON is valid and returns stats
func (jf *JSONFormatter) Validate(data []byte) (bool, map[string]interface{}) {
	var parsed interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return false, map[string]interface{}{"error": err.Error()}
	}
	
	stats := jf.getStats(parsed)
	return true, stats
}

// getStats returns statistics about the JSON structure
func (jf *JSONFormatter) getStats(v interface{}) map[string]interface{} {
	stats := map[string]interface{}{
		"objects": 0,
		"arrays":  0,
		"strings": 0,
		"numbers": 0,
		"bools":   0,
		"nulls":   0,
		"depth":   0,
	}
	
	jf.countStats(v, stats, 0)
	return stats
}

func (jf *JSONFormatter) countStats(v interface{}, stats map[string]interface{}, depth int) {
	if depth > stats["depth"].(int) {
		stats["depth"] = depth
	}
	
	switch value := v.(type) {
	case map[string]interface{}:
		stats["objects"] = stats["objects"].(int) + 1
		for _, item := range value {
			jf.countStats(item, stats, depth+1)
		}
	case []interface{}:
		stats["arrays"] = stats["arrays"].(int) + 1
		for _, item := range value {
			jf.countStats(item, stats, depth+1)
		}
	case string:
		stats["strings"] = stats["strings"].(int) + 1
	case float64:
		stats["numbers"] = stats["numbers"].(int) + 1
	case bool:
		stats["bools"] = stats["bools"].(int) + 1
	case nil:
		stats["nulls"] = stats["nulls"].(int) + 1
	}
}

// Minify compresses JSON to minimum size
func (jf *JSONFormatter) Minify(data []byte) ([]byte, error) {
	var parsed interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}
	return json.Marshal(parsed)
}

func main() {
	// Command line flags
	indentSize := flag.Int("indent", 2, "Number of spaces for indentation")
	sortKeys := flag.Bool("sort", false, "Sort object keys alphabetically")
	compact := flag.Bool("compact", false, "Output compact JSON (minify)")
	color := flag.Bool("color", true, "Enable syntax highlighting")
	validate := flag.Bool("validate", false, "Validate JSON and show stats")
	inputFile := flag.String("file", "", "Input file (use - for stdin)")
	outputFile := flag.String("output", "", "Output file (default: stdout)")
	
	flag.Parse()
	
	// Read input
	var input []byte
	var err error
	
	if *inputFile == "" || *inputFile == "-" {
		// Check if there's piped input
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			input, err = io.ReadAll(os.Stdin)
		} else if flag.NArg() > 0 {
			// Try to parse remaining args as JSON
			input = []byte(strings.Join(flag.Args(), " "))
		} else {
			fmt.Println("Usage: go-json-formatter [options] <json>")
			fmt.Println("       go-json-formatter [options] -file <filename>")
			fmt.Println("       echo '{...}' | go-json-formatter [options]")
			fmt.Println()
			flag.PrintDefaults()
			os.Exit(1)
		}
	} else {
		input, err = os.ReadFile(*inputFile)
	}
	
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
	
	// Create formatter
	indent := strings.Repeat(" ", *indentSize)
	formatter := NewJSONFormatter(indent, *sortKeys, *compact, *color)
	
	// Validate mode
	if *validate {
		valid, stats := formatter.Validate(input)
		if valid {
			fmt.Println("✅ Valid JSON")
			fmt.Println("\n📊 Statistics:")
			fmt.Printf("   Objects: %d\n", stats["objects"])
			fmt.Printf("   Arrays:  %d\n", stats["arrays"])
			fmt.Printf("   Strings: %d\n", stats["strings"])
			fmt.Printf("   Numbers: %d\n", stats["numbers"])
			fmt.Printf("   Bools:   %d\n", stats["bools"])
			fmt.Printf("   Nulls:   %d\n", stats["nulls"])
			fmt.Printf("   Depth:   %d\n", stats["depth"])
		} else {
			fmt.Printf("❌ Invalid JSON: %v\n", stats["error"])
			os.Exit(1)
		}
		return
	}
	
	// Format the JSON
	output, err := formatter.Format(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	
	// Write output
	if *outputFile != "" {
		err = os.WriteFile(*outputFile, output, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✅ Formatted JSON written to %s\n", *outputFile)
	} else {
		fmt.Println(string(output))
	}
}
