package main

import (
	"flag"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"
)

// PortScanner scans ports on a target host
type PortScanner struct {
	Target      string
	Ports       []int
	Timeout     time.Duration
	Concurrency int
	Results     []PortResult
	mu          sync.Mutex
}

// PortResult stores scan result for a port
type PortResult struct {
	Port    int
	Open    bool
	Service string
	Banner  string
}

// Common port to service mapping
var commonPorts = map[int]string{
	20:    "FTP-DATA",
	21:    "FTP",
	22:    "SSH",
	23:    "Telnet",
	25:    "SMTP",
	53:    "DNS",
	80:    "HTTP",
	110:   "POP3",
	111:   "RPCbind",
	135:   "MSRPC",
	139:   "NetBIOS",
	143:   "IMAP",
	443:   "HTTPS",
	445:   "SMB",
	993:   "IMAPS",
	995:   "POP3S",
	1433:  "MSSQL",
	1521:  "Oracle",
	3306:  "MySQL",
	3389:  "RDP",
	5432:  "PostgreSQL",
	5900:  "VNC",
	6379:  "Redis",
	8080:  "HTTP-Proxy",
	8443:  "HTTPS-Alt",
	27017: "MongoDB",
}

// NewPortScanner creates a new port scanner
func NewPortScanner(target string, timeout time.Duration, concurrency int) *PortScanner {
	return &PortScanner{
		Target:      target,
		Timeout:     timeout,
		Concurrency: concurrency,
		Results:     []PortResult{},
	}
}

// SetPortRange sets the port range to scan
func (ps *PortScanner) SetPortRange(start, end int) {
	ps.Ports = []int{}
	for p := start; p <= end; p++ {
		ps.Ports = append(ps.Ports, p)
	}
}

// SetCommonPorts sets only common ports to scan
func (ps *PortScanner) SetCommonPorts() {
	ps.Ports = []int{}
	for port := range commonPorts {
		ps.Ports = append(ps.Ports, port)
	}
	sort.Ints(ps.Ports)
}

// SetSpecificPorts sets specific ports to scan
func (ps *PortScanner) SetSpecificPorts(ports []int) {
	ps.Ports = ports
}

// ScanPort scans a single port
func (ps *PortScanner) ScanPort(port int) PortResult {
	result := PortResult{
		Port:    port,
		Open:    false,
		Service: ps.getService(port),
	}

	address := fmt.Sprintf("%s:%d", ps.Target, port)
	conn, err := net.DialTimeout("tcp", address, ps.Timeout)

	if err == nil {
		result.Open = true

		// Try to grab banner
		conn.SetReadDeadline(time.Now().Add(time.Second * 2))
		buffer := make([]byte, 1024)
		n, _ := conn.Read(buffer)
		if n > 0 {
			result.Banner = strings.TrimSpace(string(buffer[:n]))
			// Limit banner length
			if len(result.Banner) > 50 {
				result.Banner = result.Banner[:50] + "..."
			}
		}
		conn.Close()
	}

	return result
}

// Scan performs the port scan
func (ps *PortScanner) Scan() {
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, ps.Concurrency)
	total := len(ps.Ports)
	scanned := 0

	fmt.Printf("🔍 Scanning %d ports on %s\n", total, ps.Target)
	fmt.Println()

	startTime := time.Now()

	for _, port := range ps.Ports {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			result := ps.ScanPort(p)

			ps.mu.Lock()
			scanned++
			if result.Open {
				ps.Results = append(ps.Results, result)
				fmt.Printf("   ✅ Port %d is OPEN (%s)\n", p, result.Service)
				if result.Banner != "" {
					fmt.Printf("      └── Banner: %s\n", result.Banner)
				}
			}
			// Progress indicator
			if scanned%100 == 0 || scanned == total {
				progress := float64(scanned) / float64(total) * 100
				fmt.Printf("\r   Progress: %.0f%% (%d/%d ports)", progress, scanned, total)
			}
			ps.mu.Unlock()
		}(port)
	}

	wg.Wait()
	duration := time.Since(startTime)
	fmt.Printf("\r   Completed in %s                    \n", duration.Round(time.Millisecond))
}

// getService returns the service name for a port
func (ps *PortScanner) getService(port int) string {
	if service, ok := commonPorts[port]; ok {
		return service
	}
	return "Unknown"
}

// PrintReport prints the scan results
func (ps *PortScanner) PrintReport() {
	fmt.Println("\n📊 Scan Results")
	fmt.Println(strings.Repeat("═", 60))

	// Sort results by port
	sort.Slice(ps.Results, func(i, j int) bool {
		return ps.Results[i].Port < ps.Results[j].Port
	})

	if len(ps.Results) == 0 {
		fmt.Println("   No open ports found.")
		return
	}

	fmt.Printf("\n🔓 Open Ports (%d found):\n", len(ps.Results))
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("   %-8s %-15s %s\n", "PORT", "SERVICE", "BANNER")
	fmt.Println(strings.Repeat("─", 60))

	for _, result := range ps.Results {
		banner := result.Banner
		if banner == "" {
			banner = "-"
		}
		fmt.Printf("   %-8d %-15s %s\n", result.Port, result.Service, banner)
	}

	// Security assessment
	fmt.Println("\n🛡️  Security Notes:")
	for _, result := range ps.Results {
		switch result.Port {
		case 21:
			fmt.Println("   ⚠️  FTP (21) - Consider using SFTP instead")
		case 23:
			fmt.Println("   ⚠️  Telnet (23) - Insecure, use SSH instead")
		case 3389:
			fmt.Println("   ⚠️  RDP (3389) - Ensure strong authentication")
		case 445:
			fmt.Println("   ⚠️  SMB (445) - Potential attack surface")
		}
	}
}

// ResolveHost resolves hostname to IP
func ResolveHost(host string) (string, error) {
	ips, err := net.LookupIP(host)
	if err != nil {
		return "", err
	}

	for _, ip := range ips {
		if ipv4 := ip.To4(); ipv4 != nil {
			return ipv4.String(), nil
		}
	}

	return "", fmt.Errorf("no IPv4 address found")
}

func main() {
	// Command line flags
	target := flag.String("target", "", "Target host to scan (required)")
	startPort := flag.Int("start", 1, "Start port")
	endPort := flag.Int("end", 1024, "End port")
	timeout := flag.Int("timeout", 500, "Connection timeout in milliseconds")
	concurrency := flag.Int("threads", 100, "Number of concurrent connections")
	commonOnly := flag.Bool("common", false, "Scan only common ports")
	ports := flag.String("ports", "", "Specific ports to scan (comma-separated)")
	flag.Parse()

	if *target == "" {
		fmt.Println("🔍 Go Port Scanner")
		fmt.Println()
		fmt.Println("Usage: go-port-scanner -target <host> [options]")
		fmt.Println()
		fmt.Println("Options:")
		fmt.Println("  -target string    Target host to scan (required)")
		fmt.Println("  -start int        Start port (default: 1)")
		fmt.Println("  -end int          End port (default: 1024)")
		fmt.Println("  -timeout int      Timeout in ms (default: 500)")
		fmt.Println("  -threads int      Concurrent connections (default: 100)")
		fmt.Println("  -common           Scan only common ports")
		fmt.Println("  -ports string     Specific ports (e.g., 22,80,443)")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  go-port-scanner -target localhost")
		fmt.Println("  go-port-scanner -target 192.168.1.1 -start 1 -end 65535")
		fmt.Println("  go-port-scanner -target example.com -common")
		fmt.Println("  go-port-scanner -target 10.0.0.1 -ports 22,80,443,8080")
		return
	}

	fmt.Println("🔍 Go Port Scanner")
	fmt.Println(strings.Repeat("═", 60))

	// Resolve hostname
	ip, err := ResolveHost(*target)
	if err != nil {
		fmt.Printf("❌ Error resolving host: %v\n", err)
		return
	}
	fmt.Printf("🎯 Target: %s (%s)\n", *target, ip)

	// Create scanner
	scanner := NewPortScanner(*target, time.Duration(*timeout)*time.Millisecond, *concurrency)

	// Set ports
	if *ports != "" {
		var portList []int
		for _, p := range strings.Split(*ports, ",") {
			var port int
			fmt.Sscanf(strings.TrimSpace(p), "%d", &port)
			if port > 0 && port <= 65535 {
				portList = append(portList, port)
			}
		}
		scanner.SetSpecificPorts(portList)
	} else if *commonOnly {
		scanner.SetCommonPorts()
	} else {
		scanner.SetPortRange(*startPort, *endPort)
	}

	// Run scan
	scanner.Scan()
	scanner.PrintReport()
}
