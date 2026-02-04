package main

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// FileInfo stores file information for duplicate detection
type FileInfo struct {
	Path    string
	Size    int64
	Hash    string
	ModTime int64
}

// DuplicateFinder finds duplicate files
type DuplicateFinder struct {
	Root         string
	MinSize      int64
	UseFullHash  bool
	IgnoreHidden bool
	Extensions   []string
	FilesBySize  map[int64][]string
	Duplicates   map[string][]string
	TotalFiles   int
	TotalSize    int64
	DupSize      int64
	mu           sync.Mutex
	wg           sync.WaitGroup
	semaphore    chan struct{}
}

// NewDuplicateFinder creates a new duplicate finder
func NewDuplicateFinder(root string, minSize int64, useFullHash, ignoreHidden bool, extensions []string) *DuplicateFinder {
	return &DuplicateFinder{
		Root:         root,
		MinSize:      minSize,
		UseFullHash:  useFullHash,
		IgnoreHidden: ignoreHidden,
		Extensions:   extensions,
		FilesBySize:  make(map[int64][]string),
		Duplicates:   make(map[string][]string),
		semaphore:    make(chan struct{}, 10), // Limit concurrent file operations
	}
}

// Scan scans for duplicate files
func (df *DuplicateFinder) Scan() error {
	// First pass: group files by size
	fmt.Println("📂 Scanning files...")
	err := filepath.Walk(df.Root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		// Skip directories
		if info.IsDir() {
			if df.IgnoreHidden && strings.HasPrefix(info.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip hidden files
		if df.IgnoreHidden && strings.HasPrefix(info.Name(), ".") {
			return nil
		}

		// Check size
		if info.Size() < df.MinSize {
			return nil
		}

		// Check extension filter
		if len(df.Extensions) > 0 {
			ext := strings.ToLower(filepath.Ext(path))
			matched := false
			for _, e := range df.Extensions {
				if ext == "."+strings.ToLower(e) {
					matched = true
					break
				}
			}
			if !matched {
				return nil
			}
		}

		df.TotalFiles++
		df.TotalSize += info.Size()
		df.FilesBySize[info.Size()] = append(df.FilesBySize[info.Size()], path)

		return nil
	})

	if err != nil {
		return err
	}

	// Second pass: hash files with same size
	fmt.Println("🔍 Calculating hashes for potential duplicates...")
	potentialDups := 0
	for _, files := range df.FilesBySize {
		if len(files) > 1 {
			potentialDups += len(files)
		}
	}

	processed := 0
	for size, files := range df.FilesBySize {
		if len(files) < 2 {
			continue
		}

		// Hash all files with same size
		hashGroups := make(map[string][]string)

		for _, path := range files {
			df.wg.Add(1)
			go func(p string, s int64) {
				defer df.wg.Done()
				df.semaphore <- struct{}{}
				defer func() { <-df.semaphore }()

				hash, err := df.hashFile(p)
				if err != nil {
					return
				}

				df.mu.Lock()
				hashGroups[hash] = append(hashGroups[hash], p)
				processed++
				if processed%100 == 0 {
					fmt.Printf("\r   Processed: %d/%d files", processed, potentialDups)
				}
				df.mu.Unlock()
			}(path, size)
		}
		df.wg.Wait()

		// Add duplicates to result
		for hash, paths := range hashGroups {
			if len(paths) > 1 {
				df.Duplicates[hash] = paths
				df.DupSize += size * int64(len(paths)-1)
			}
		}
	}
	fmt.Println()

	return nil
}

// hashFile calculates file hash
func (df *DuplicateFinder) hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	if df.UseFullHash {
		// Full SHA256 hash
		hasher := sha256.New()
		if _, err := io.Copy(hasher, file); err != nil {
			return "", err
		}
		return hex.EncodeToString(hasher.Sum(nil)), nil
	}

	// Quick hash: first and last 4KB + size
	hasher := md5.New()
	buf := make([]byte, 4096)

	// Read first 4KB
	n, _ := file.Read(buf)
	hasher.Write(buf[:n])

	// Seek to end and read last 4KB
	info, _ := file.Stat()
	if info.Size() > 8192 {
		file.Seek(-4096, io.SeekEnd)
		n, _ = file.Read(buf)
		hasher.Write(buf[:n])
	}

	// Add size to hash
	hasher.Write([]byte(fmt.Sprintf("%d", info.Size())))

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// PrintReport prints the duplicate report
func (df *DuplicateFinder) PrintReport(showPaths bool) {
	fmt.Println("\n📊 Duplicate Finder Report")
	fmt.Println(strings.Repeat("═", 60))

	fmt.Printf("\n📈 Summary:\n")
	fmt.Printf("   Total Files Scanned: %d\n", df.TotalFiles)
	fmt.Printf("   Total Size:          %s\n", formatBytes(df.TotalSize))
	fmt.Printf("   Duplicate Groups:    %d\n", len(df.Duplicates))

	totalDupFiles := 0
	for _, files := range df.Duplicates {
		totalDupFiles += len(files) - 1 // Don't count the original
	}
	fmt.Printf("   Duplicate Files:     %d\n", totalDupFiles)
	fmt.Printf("   Wasted Space:        %s\n", formatBytes(df.DupSize))

	if len(df.Duplicates) == 0 {
		fmt.Println("\n✅ No duplicates found!")
		return
	}

	if showPaths {
		fmt.Println("\n📁 Duplicate Groups:")
		fmt.Println(strings.Repeat("─", 60))

		// Sort by number of duplicates (descending)
		type dupGroup struct {
			hash  string
			files []string
		}
		var groups []dupGroup
		for hash, files := range df.Duplicates {
			groups = append(groups, dupGroup{hash, files})
		}
		sort.Slice(groups, func(i, j int) bool {
			return len(groups[i].files) > len(groups[j].files)
		})

		for i, group := range groups {
			info, _ := os.Stat(group.files[0])
			size := int64(0)
			if info != nil {
				size = info.Size()
			}

			fmt.Printf("\n🔹 Group %d (%d files, %s each):\n", i+1, len(group.files), formatBytes(size))
			for j, path := range group.files {
				marker := "├──"
				if j == len(group.files)-1 {
					marker = "└──"
				}
				fmt.Printf("   %s %s\n", marker, path)
			}
		}
	}

	// Recommendations
	fmt.Printf("\n💡 Recommendations:\n")
	fmt.Printf("   You can save %s by removing duplicate files.\n", formatBytes(df.DupSize))
	fmt.Printf("   Review the groups above to decide which copies to keep.\n")
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func main() {
	// Command line flags
	minSize := flag.Int64("min", 1024, "Minimum file size in bytes")
	fullHash := flag.Bool("full", false, "Use full file hash (slower but more accurate)")
	showPaths := flag.Bool("show", true, "Show paths of duplicate files")
	ignoreHidden := flag.Bool("no-hidden", true, "Ignore hidden files and directories")
	extensions := flag.String("ext", "", "Comma-separated list of extensions to check (e.g., jpg,png,mp3)")
	flag.Parse()

	root := "."
	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}

	// Parse extensions
	var extList []string
	if *extensions != "" {
		extList = strings.Split(*extensions, ",")
	}

	fmt.Println("🔍 Go Duplicate Finder")
	fmt.Println(strings.Repeat("═", 60))
	fmt.Printf("📂 Scanning: %s\n", root)
	fmt.Printf("   Min Size: %s\n", formatBytes(*minSize))
	if len(extList) > 0 {
		fmt.Printf("   Extensions: %s\n", strings.Join(extList, ", "))
	}
	fmt.Println()

	finder := NewDuplicateFinder(root, *minSize, *fullHash, *ignoreHidden, extList)

	if err := finder.Scan(); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
		os.Exit(1)
	}

	finder.PrintReport(*showPaths)
}
