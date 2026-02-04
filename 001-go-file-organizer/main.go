package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// FileOrganizer organizes files in a directory by their extension
type FileOrganizer struct {
	SourceDir string
	DryRun    bool
	Verbose   bool
}

// ExtensionCategories maps file extensions to folder names
var ExtensionCategories = map[string]string{
	// Images
	".jpg": "Images", ".jpeg": "Images", ".png": "Images", ".gif": "Images",
	".bmp": "Images", ".svg": "Images", ".webp": "Images", ".ico": "Images",
	// Documents
	".pdf": "Documents", ".doc": "Documents", ".docx": "Documents",
	".xls": "Documents", ".xlsx": "Documents", ".ppt": "Documents",
	".pptx": "Documents", ".txt": "Documents", ".rtf": "Documents",
	// Videos
	".mp4": "Videos", ".avi": "Videos", ".mkv": "Videos", ".mov": "Videos",
	".wmv": "Videos", ".flv": "Videos", ".webm": "Videos",
	// Audio
	".mp3": "Audio", ".wav": "Audio", ".flac": "Audio", ".aac": "Audio",
	".ogg": "Audio", ".wma": "Audio", ".m4a": "Audio",
	// Archives
	".zip": "Archives", ".rar": "Archives", ".7z": "Archives",
	".tar": "Archives", ".gz": "Archives", ".bz2": "Archives",
	// Code
	".go": "Code", ".py": "Code", ".js": "Code", ".ts": "Code",
	".html": "Code", ".css": "Code", ".java": "Code", ".cpp": "Code",
	".c": "Code", ".h": "Code", ".rs": "Code", ".rb": "Code",
	// Data
	".json": "Data", ".xml": "Data", ".csv": "Data", ".yaml": "Data",
	".yml": "Data", ".sql": "Data",
	// Executables
	".exe": "Executables", ".msi": "Executables", ".dmg": "Executables",
	".app": "Executables", ".deb": "Executables", ".rpm": "Executables",
}

// NewFileOrganizer creates a new FileOrganizer instance
func NewFileOrganizer(sourceDir string, dryRun, verbose bool) *FileOrganizer {
	return &FileOrganizer{
		SourceDir: sourceDir,
		DryRun:    dryRun,
		Verbose:   verbose,
	}
}

// GetCategory returns the category folder for a given file extension
func (fo *FileOrganizer) GetCategory(ext string) string {
	ext = strings.ToLower(ext)
	if category, exists := ExtensionCategories[ext]; exists {
		return category
	}
	return "Others"
}

// Organize performs the file organization
func (fo *FileOrganizer) Organize() (int, error) {
	files, err := os.ReadDir(fo.SourceDir)
	if err != nil {
		return 0, fmt.Errorf("failed to read directory: %w", err)
	}

	movedCount := 0

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		ext := filepath.Ext(file.Name())
		if ext == "" {
			continue
		}

		category := fo.GetCategory(ext)
		targetDir := filepath.Join(fo.SourceDir, category)
		sourcePath := filepath.Join(fo.SourceDir, file.Name())
		targetPath := filepath.Join(targetDir, file.Name())

		if fo.Verbose {
			fmt.Printf("Moving: %s -> %s/\n", file.Name(), category)
		}

		if fo.DryRun {
			movedCount++
			continue
		}

		// Create target directory if it doesn't exist
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return movedCount, fmt.Errorf("failed to create directory %s: %w", targetDir, err)
		}

		// Move the file
		if err := fo.moveFile(sourcePath, targetPath); err != nil {
			return movedCount, fmt.Errorf("failed to move %s: %w", file.Name(), err)
		}

		movedCount++
	}

	return movedCount, nil
}

// moveFile moves a file from source to destination
func (fo *FileOrganizer) moveFile(src, dst string) error {
	// Try rename first (faster, works on same filesystem)
	if err := os.Rename(src, dst); err == nil {
		return nil
	}

	// If rename fails, copy and delete
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return err
	}

	return os.Remove(src)
}

// PrintStats prints organization statistics
func (fo *FileOrganizer) PrintStats() {
	categories := make(map[string]int)

	files, _ := os.ReadDir(fo.SourceDir)
	for _, file := range files {
		if file.IsDir() {
			subFiles, _ := os.ReadDir(filepath.Join(fo.SourceDir, file.Name()))
			categories[file.Name()] = len(subFiles)
		}
	}

	fmt.Println("\n📊 Organization Statistics:")
	fmt.Println(strings.Repeat("-", 30))
	for category, count := range categories {
		fmt.Printf("  📁 %-15s: %d files\n", category, count)
	}
}

func main() {
	// Default to current directory
	targetDir := "."
	dryRun := false
	verbose := true

	// Parse command line arguments
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-d", "--dry-run":
			dryRun = true
		case "-q", "--quiet":
			verbose = false
		case "-h", "--help":
			printHelp()
			return
		default:
			if !strings.HasPrefix(args[i], "-") {
				targetDir = args[i]
			}
		}
	}

	fmt.Println("🗂️  Go File Organizer")
	fmt.Println(strings.Repeat("=", 40))
	fmt.Printf("📂 Target Directory: %s\n", targetDir)

	if dryRun {
		fmt.Println("⚠️  DRY RUN MODE - No files will be moved")
	}
	fmt.Println()

	organizer := NewFileOrganizer(targetDir, dryRun, verbose)
	count, err := organizer.Organize()

	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n✅ Successfully organized %d files!\n", count)

	if !dryRun {
		organizer.PrintStats()
	}
}

func printHelp() {
	fmt.Println(`Go File Organizer - Automatically organize files by extension

Usage:
  go-file-organizer [directory] [options]

Options:
  -d, --dry-run   Show what would be moved without actually moving
  -q, --quiet     Suppress verbose output
  -h, --help      Show this help message

Examples:
  go-file-organizer                    # Organize current directory
  go-file-organizer ~/Downloads        # Organize Downloads folder
  go-file-organizer . --dry-run        # Preview changes`)
}
