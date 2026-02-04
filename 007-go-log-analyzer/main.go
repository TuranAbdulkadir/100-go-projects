package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// LogEntry represents a parsed log entry
type LogEntry struct {
	Timestamp  string
	Level      string
	Message    string
	Source     string
	LineNumber int
	Raw        string
}

// LogAnalyzer analyzes log files
type LogAnalyzer struct {
	Entries      []LogEntry
	LevelCounts  map[string]int
	SourceCounts map[string]int
	HourCounts   map[int]int
	Patterns     map[string]int
	TotalLines   int
}

// NewLogAnalyzer creates a new log analyzer
func NewLogAnalyzer() *LogAnalyzer {
	return &LogAnalyzer{
		Entries:      []LogEntry{},
		LevelCounts:  make(map[string]int),
		SourceCounts: make(map[string]int),
		HourCounts:   make(map[int]int),
		Patterns:     make(map[string]int),
	}
}

// Common log patterns
var logPatterns = []struct {
	Name   string
	Regex  *regexp.Regexp
	Parser func([]string) LogEntry
}{
	// Apache/Nginx combined log format
	{
		Name:  "apache",
		Regex: regexp.MustCompile(`^(\S+) \S+ \S+ \[([^\]]+)\] "([^"]+)" (\d+) (\d+)`),
		Parser: func(m []string) LogEntry {
			return LogEntry{
				Source:    m[1],
				Timestamp: m[2],
				Message:   m[3],
				Level:     httpStatusToLevel(m[4]),
			}
		},
	},
	// Syslog format
	{
		Name:  "syslog",
		Regex: regexp.MustCompile(`^(\w+\s+\d+\s+[\d:]+)\s+(\S+)\s+(\S+):\s+(.+)`),
		Parser: func(m []string) LogEntry {
			return LogEntry{
				Timestamp: m[1],
				Source:    m[2] + "/" + m[3],
				Message:   m[4],
				Level:     "INFO",
			}
		},
	},
	// Common application log format: [LEVEL] timestamp message
	{
		Name:  "standard",
		Regex: regexp.MustCompile(`^\[?(ERROR|WARN|INFO|DEBUG|TRACE)\]?\s*(?:\[([^\]]+)\])?\s*(.+)`),
		Parser: func(m []string) LogEntry {
			return LogEntry{
				Level:     m[1],
				Timestamp: m[2],
				Message:   m[3],
			}
		},
	},
	// ISO timestamp format: 2024-01-01T12:00:00 [LEVEL] message
	{
		Name:  "iso",
		Regex: regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}[T\s]\d{2}:\d{2}:\d{2})\s*\[?(ERROR|WARN|INFO|DEBUG|TRACE)\]?\s*(.+)`),
		Parser: func(m []string) LogEntry {
			return LogEntry{
				Timestamp: m[1],
				Level:     m[2],
				Message:   m[3],
			}
		},
	},
}

func httpStatusToLevel(status string) string {
	code, _ := strconv.Atoi(status)
	switch {
	case code >= 500:
		return "ERROR"
	case code >= 400:
		return "WARN"
	default:
		return "INFO"
	}
}

// ParseFile parses a log file
func (la *LogAnalyzer) ParseFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		la.TotalLines++

		entry := la.parseLine(line, lineNum)
		if entry.Level != "" {
			la.Entries = append(la.Entries, entry)
			la.LevelCounts[entry.Level]++

			if entry.Source != "" {
				la.SourceCounts[entry.Source]++
			}

			// Parse hour from timestamp
			if entry.Timestamp != "" {
				if h := extractHour(entry.Timestamp); h >= 0 {
					la.HourCounts[h]++
				}
			}

			// Count error patterns
			if entry.Level == "ERROR" || entry.Level == "WARN" {
				pattern := extractPattern(entry.Message)
				la.Patterns[pattern]++
			}
		}
	}

	return scanner.Err()
}

// parseLine attempts to parse a log line using various patterns
func (la *LogAnalyzer) parseLine(line string, lineNum int) LogEntry {
	for _, pattern := range logPatterns {
		if matches := pattern.Regex.FindStringSubmatch(line); matches != nil {
			entry := pattern.Parser(matches)
			entry.LineNumber = lineNum
			entry.Raw = line
			return entry
		}
	}
	return LogEntry{Raw: line, LineNumber: lineNum}
}

func extractHour(timestamp string) int {
	// Try various time formats
	formats := []string{
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"02/Jan/2006:15:04:05",
		"Jan 02 15:04:05",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timestamp[:min(len(timestamp), len(format))]); err == nil {
			return t.Hour()
		}
	}
	return -1
}

func extractPattern(message string) string {
	// Remove specific values to find patterns
	pattern := message
	// Remove IPs
	pattern = regexp.MustCompile(`\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}`).ReplaceAllString(pattern, "<IP>")
	// Remove numbers
	pattern = regexp.MustCompile(`\d+`).ReplaceAllString(pattern, "<N>")
	// Remove UUIDs
	pattern = regexp.MustCompile(`[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}`).ReplaceAllString(pattern, "<UUID>")
	// Remove quoted strings
	pattern = regexp.MustCompile(`"[^"]*"`).ReplaceAllString(pattern, `"<STR>"`)

	// Truncate for pattern grouping
	if len(pattern) > 80 {
		pattern = pattern[:80] + "..."
	}
	return pattern
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Filter filters entries by criteria
func (la *LogAnalyzer) Filter(level, search string, lastN int) []LogEntry {
	var filtered []LogEntry

	for _, entry := range la.Entries {
		if level != "" && entry.Level != strings.ToUpper(level) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(entry.Message), strings.ToLower(search)) {
			continue
		}
		filtered = append(filtered, entry)
	}

	if lastN > 0 && len(filtered) > lastN {
		filtered = filtered[len(filtered)-lastN:]
	}

	return filtered
}

// PrintReport prints analysis report
func (la *LogAnalyzer) PrintReport() {
	fmt.Println("\n📊 Log Analysis Report")
	fmt.Println(strings.Repeat("═", 60))

	// Summary
	fmt.Printf("\n📈 Summary:\n")
	fmt.Printf("   Total Lines:    %d\n", la.TotalLines)
	fmt.Printf("   Parsed Entries: %d\n", len(la.Entries))
	fmt.Printf("   Parse Rate:     %.1f%%\n", float64(len(la.Entries))/float64(la.TotalLines)*100)

	// Level distribution
	fmt.Printf("\n📊 Log Levels:\n")
	levelOrder := []string{"ERROR", "WARN", "INFO", "DEBUG", "TRACE"}
	for _, level := range levelOrder {
		if count, ok := la.LevelCounts[level]; ok {
			bar := strings.Repeat("█", min(count*50/la.TotalLines, 40))
			fmt.Printf("   %s%-5s%s %5d %s\n", levelColor(level), level, "\033[0m", count, bar)
		}
	}

	// Top patterns (for errors/warnings)
	if len(la.Patterns) > 0 {
		fmt.Printf("\n🔍 Top Error/Warning Patterns:\n")
		patterns := sortedPatterns(la.Patterns)
		for i, p := range patterns[:min(5, len(patterns))] {
			fmt.Printf("   %d. [%d] %s\n", i+1, p.count, truncate(p.pattern, 60))
		}
	}

	// Hourly distribution
	if len(la.HourCounts) > 0 {
		fmt.Printf("\n⏰ Hourly Distribution:\n")
		maxCount := 0
		for _, c := range la.HourCounts {
			if c > maxCount {
				maxCount = c
			}
		}
		for h := 0; h < 24; h++ {
			count := la.HourCounts[h]
			bar := strings.Repeat("█", count*30/max(maxCount, 1))
			fmt.Printf("   %02d:00 %s %d\n", h, bar, count)
		}
	}

	// Top sources
	if len(la.SourceCounts) > 0 {
		fmt.Printf("\n🖥️  Top Sources:\n")
		sources := sortedPatterns(la.SourceCounts)
		for i, s := range sources[:min(5, len(sources))] {
			fmt.Printf("   %d. %-30s %d\n", i+1, truncate(s.pattern, 30), s.count)
		}
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func levelColor(level string) string {
	switch level {
	case "ERROR":
		return "\033[31m" // Red
	case "WARN":
		return "\033[33m" // Yellow
	case "INFO":
		return "\033[32m" // Green
	case "DEBUG":
		return "\033[36m" // Cyan
	case "TRACE":
		return "\033[37m" // White
	default:
		return ""
	}
}

type patternCount struct {
	pattern string
	count   int
}

func sortedPatterns(m map[string]int) []patternCount {
	var result []patternCount
	for k, v := range m {
		result = append(result, patternCount{k, v})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].count > result[j].count
	})
	return result
}

func truncate(s string, maxLen int) string {
	if len(s) > maxLen {
		return s[:maxLen-3] + "..."
	}
	return s
}

func main() {
	// Command line flags
	level := flag.String("level", "", "Filter by log level (ERROR, WARN, INFO, DEBUG)")
	search := flag.String("search", "", "Search for text in messages")
	lastN := flag.Int("last", 0, "Show only last N entries")
	showEntries := flag.Bool("show", false, "Show filtered log entries")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Println("📋 Go Log Analyzer")
		fmt.Println()
		fmt.Println("Usage: go-log-analyzer [options] <logfile>")
		fmt.Println()
		fmt.Println("Options:")
		fmt.Println("  -level string    Filter by log level (ERROR, WARN, INFO, DEBUG)")
		fmt.Println("  -search string   Search for text in messages")
		fmt.Println("  -last int        Show only last N entries")
		fmt.Println("  -show            Show filtered log entries")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  go-log-analyzer app.log")
		fmt.Println("  go-log-analyzer -level ERROR -last 10 app.log")
		fmt.Println("  go-log-analyzer -search \"connection\" -show app.log")
		os.Exit(1)
	}

	filename := flag.Arg(0)
	analyzer := NewLogAnalyzer()

	fmt.Printf("📂 Analyzing: %s\n", filename)

	if err := analyzer.ParseFile(filename); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
		os.Exit(1)
	}

	// Print report
	analyzer.PrintReport()

	// Show filtered entries if requested
	if *showEntries || *level != "" || *search != "" {
		filtered := analyzer.Filter(*level, *search, *lastN)
		if len(filtered) > 0 {
			fmt.Printf("\n📜 Filtered Log Entries (%d):\n", len(filtered))
			fmt.Println(strings.Repeat("─", 60))
			for _, entry := range filtered {
				fmt.Printf("%s[%s]%s L%d: %s\n",
					levelColor(entry.Level), entry.Level, "\033[0m",
					entry.LineNumber, truncate(entry.Message, 70))
			}
		}
	}
}
