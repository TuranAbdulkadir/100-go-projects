package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ScanType represents scan types
type ScanType string

const (
	ScanPortScan       ScanType = "port_scan"
	ScanServiceEnum    ScanType = "service_enum"
	ScanVulnScan       ScanType = "vuln_scan"
	ScanPasswordAudit  ScanType = "password_audit"
	ScanWebCrawl       ScanType = "web_crawl"
	ScanSSLAnalysis    ScanType = "ssl_analysis"
)

// Finding represents a security finding
type Finding struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Severity    string   `json:"severity"` // critical, high, medium, low, info
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Target      string   `json:"target"`
	Port        int      `json:"port,omitempty"`
	Service     string   `json:"service,omitempty"`
	Evidence    string   `json:"evidence,omitempty"`
	Remediation string   `json:"remediation,omitempty"`
	CVSS        float64  `json:"cvss,omitempty"`
	CVE         []string `json:"cve,omitempty"`
}

// ScanResult represents a scan result
type ScanResult struct {
	ID          string     `json:"id"`
	Target      string     `json:"target"`
	ScanType    ScanType   `json:"scan_type"`
	StartTime   time.Time  `json:"start_time"`
	EndTime     time.Time  `json:"end_time,omitempty"`
	Status      string     `json:"status"` // running, completed, failed
	Findings    []*Finding `json:"findings"`
	OpenPorts   []int      `json:"open_ports,omitempty"`
	Services    map[int]string `json:"services,omitempty"`
}

// PentestToolkit provides penetration testing tools
type PentestToolkit struct {
	scans    map[string]*ScanResult
	mu       sync.RWMutex
	scanID   int
	findingID int
}

// NewPentestToolkit creates a new toolkit
func NewPentestToolkit() *PentestToolkit {
	return &PentestToolkit{
		scans: make(map[string]*ScanResult),
	}
}

// PortScan performs a port scan
func (pt *PentestToolkit) PortScan(target string, portRange string) *ScanResult {
	pt.mu.Lock()
	pt.scanID++
	scan := &ScanResult{
		ID:        fmt.Sprintf("scan_%d", pt.scanID),
		Target:    target,
		ScanType:  ScanPortScan,
		StartTime: time.Now(),
		Status:    "running",
		Findings:  []*Finding{},
		OpenPorts: []int{},
		Services:  make(map[int]string),
	}
	pt.scans[scan.ID] = scan
	pt.mu.Unlock()

	// Simulate port scan
	go pt.runPortScan(scan)

	return scan
}

// runPortScan simulates port scanning
func (pt *PentestToolkit) runPortScan(scan *ScanResult) {
	commonPorts := map[int]string{
		22:   "SSH",
		80:   "HTTP",
		443:  "HTTPS",
		3306: "MySQL",
		5432: "PostgreSQL",
		6379: "Redis",
		8080: "HTTP-Alt",
		27017: "MongoDB",
	}

	time.Sleep(2 * time.Second)

	pt.mu.Lock()
	defer pt.mu.Unlock()

	// Simulate finding open ports
	for port, service := range commonPorts {
		if rand.Float32() > 0.5 {
			scan.OpenPorts = append(scan.OpenPorts, port)
			scan.Services[port] = service

			pt.findingID++
			scan.Findings = append(scan.Findings, &Finding{
				ID:          fmt.Sprintf("finding_%d", pt.findingID),
				Type:        "open_port",
				Severity:    "info",
				Title:       fmt.Sprintf("Open Port %d", port),
				Description: fmt.Sprintf("Port %d (%s) is open", port, service),
				Target:      scan.Target,
				Port:        port,
				Service:     service,
			})
		}
	}

	scan.Status = "completed"
	scan.EndTime = time.Now()
}

// VulnerabilityScan performs vulnerability scanning
func (pt *PentestToolkit) VulnerabilityScan(target string) *ScanResult {
	pt.mu.Lock()
	pt.scanID++
	scan := &ScanResult{
		ID:        fmt.Sprintf("scan_%d", pt.scanID),
		Target:    target,
		ScanType:  ScanVulnScan,
		StartTime: time.Now(),
		Status:    "running",
		Findings:  []*Finding{},
	}
	pt.scans[scan.ID] = scan
	pt.mu.Unlock()

	go pt.runVulnScan(scan)

	return scan
}

// runVulnScan simulates vulnerability scanning
func (pt *PentestToolkit) runVulnScan(scan *ScanResult) {
	time.Sleep(3 * time.Second)

	vulns := []struct {
		severity    string
		title       string
		description string
		remediation string
		cvss        float64
		cve         []string
	}{
		{"critical", "Remote Code Execution", "Unauthenticated RCE via input validation flaw", "Apply security patch", 9.8, []string{"CVE-2023-12345"}},
		{"high", "SQL Injection", "SQL injection in login form", "Use parameterized queries", 8.5, []string{"CVE-2023-11111"}},
		{"high", "Cross-Site Scripting", "Reflected XSS in search parameter", "Sanitize user input", 7.5, nil},
		{"medium", "Information Disclosure", "Server version exposed in headers", "Remove server banners", 5.3, nil},
		{"medium", "Missing Security Headers", "X-Frame-Options header not set", "Add security headers", 4.3, nil},
		{"low", "Outdated TLS Version", "TLS 1.0 supported", "Disable TLS 1.0/1.1", 3.7, nil},
		{"info", "HTTP Methods Allowed", "OPTIONS method enabled", "Disable unnecessary methods", 0, nil},
	}

	pt.mu.Lock()
	defer pt.mu.Unlock()

	// Simulate finding vulnerabilities
	for _, v := range vulns {
		if rand.Float32() > 0.4 {
			pt.findingID++
			scan.Findings = append(scan.Findings, &Finding{
				ID:          fmt.Sprintf("finding_%d", pt.findingID),
				Type:        "vulnerability",
				Severity:    v.severity,
				Title:       v.title,
				Description: v.description,
				Target:      scan.Target,
				Remediation: v.remediation,
				CVSS:        v.cvss,
				CVE:         v.cve,
			})
		}
	}

	scan.Status = "completed"
	scan.EndTime = time.Now()
}

// PasswordAudit audits password strength
func (pt *PentestToolkit) PasswordAudit(passwords []string) *ScanResult {
	pt.mu.Lock()
	pt.scanID++
	scan := &ScanResult{
		ID:        fmt.Sprintf("scan_%d", pt.scanID),
		Target:    "password_list",
		ScanType:  ScanPasswordAudit,
		StartTime: time.Now(),
		Status:    "running",
		Findings:  []*Finding{},
	}
	pt.scans[scan.ID] = scan
	pt.mu.Unlock()

	go pt.runPasswordAudit(scan, passwords)

	return scan
}

// runPasswordAudit analyzes passwords
func (pt *PentestToolkit) runPasswordAudit(scan *ScanResult, passwords []string) {
	weakPasswords := []string{"password", "123456", "admin", "root", "letmein", "welcome", "password123"}

	pt.mu.Lock()
	defer pt.mu.Unlock()

	for _, pwd := range passwords {
		hash := md5.Sum([]byte(pwd))
		hashStr := hex.EncodeToString(hash[:])

		severity := "info"
		title := "Password Analyzed"
		description := fmt.Sprintf("Password hash: %s...%s", hashStr[:8], hashStr[len(hashStr)-8:])

		// Check weakness
		for _, weak := range weakPasswords {
			if strings.ToLower(pwd) == weak {
				severity = "critical"
				title = "Weak Password Detected"
				description = "Common/weak password detected in wordlist"
				break
			}
		}

		if len(pwd) < 8 && severity == "info" {
			severity = "high"
			title = "Short Password"
			description = "Password is less than 8 characters"
		}

		pt.findingID++
		scan.Findings = append(scan.Findings, &Finding{
			ID:          fmt.Sprintf("finding_%d", pt.findingID),
			Type:        "password",
			Severity:    severity,
			Title:       title,
			Description: description,
			Remediation: "Use strong, unique passwords with 12+ characters",
		})
	}

	scan.Status = "completed"
	scan.EndTime = time.Now()
}

// SSLAnalysis analyzes SSL/TLS configuration
func (pt *PentestToolkit) SSLAnalysis(target string) *ScanResult {
	pt.mu.Lock()
	pt.scanID++
	scan := &ScanResult{
		ID:        fmt.Sprintf("scan_%d", pt.scanID),
		Target:    target,
		ScanType:  ScanSSLAnalysis,
		StartTime: time.Now(),
		Status:    "running",
		Findings:  []*Finding{},
	}
	pt.scans[scan.ID] = scan
	pt.mu.Unlock()

	go pt.runSSLAnalysis(scan)

	return scan
}

// runSSLAnalysis simulates SSL analysis
func (pt *PentestToolkit) runSSLAnalysis(scan *ScanResult) {
	time.Sleep(2 * time.Second)

	pt.mu.Lock()
	defer pt.mu.Unlock()

	// Simulate SSL findings
	sslFindings := []struct {
		severity    string
		title       string
		description string
	}{
		{"info", "TLS 1.3 Supported", "Modern TLS version is supported"},
		{"info", "Certificate Valid", "Certificate expires in 60 days"},
		{"low", "TLS 1.0 Supported", "Legacy TLS version still enabled"},
		{"medium", "Weak Cipher Suites", "Some weak cipher suites are enabled"},
		{"info", "HSTS Enabled", "HTTP Strict Transport Security is enabled"},
	}

	for _, f := range sslFindings {
		if rand.Float32() > 0.3 {
			pt.findingID++
			scan.Findings = append(scan.Findings, &Finding{
				ID:          fmt.Sprintf("finding_%d", pt.findingID),
				Type:        "ssl",
				Severity:    f.severity,
				Title:       f.title,
				Description: f.description,
				Target:      scan.Target,
			})
		}
	}

	scan.Status = "completed"
	scan.EndTime = time.Now()
}

// GetScan returns a scan by ID
func (pt *PentestToolkit) GetScan(id string) *ScanResult {
	pt.mu.RLock()
	defer pt.mu.RUnlock()
	return pt.scans[id]
}

// GetScans returns all scans
func (pt *PentestToolkit) GetScans() []*ScanResult {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	result := make([]*ScanResult, 0, len(pt.scans))
	for _, s := range pt.scans {
		result = append(result, s)
	}
	return result
}

// Server handles HTTP requests
type Server struct {
	toolkit *PentestToolkit
}

func NewServer(toolkit *PentestToolkit) *Server {
	return &Server{toolkit: toolkit}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/scan/ports" && r.Method == "POST":
		s.handlePortScan(w, r)
	case path == "/api/scan/vulns" && r.Method == "POST":
		s.handleVulnScan(w, r)
	case path == "/api/scan/passwords" && r.Method == "POST":
		s.handlePasswordAudit(w, r)
	case path == "/api/scan/ssl" && r.Method == "POST":
		s.handleSSLAnalysis(w, r)
	case strings.HasPrefix(path, "/api/scans/") && r.Method == "GET":
		s.handleGetScan(w, r)
	case path == "/api/scans" && r.Method == "GET":
		s.handleGetScans(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handlePortScan(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Target    string `json:"target"`
		PortRange string `json:"port_range"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.toolkit.PortScan(input.Target, input.PortRange))
}

func (s *Server) handleVulnScan(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Target string `json:"target"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.toolkit.VulnerabilityScan(input.Target))
}

func (s *Server) handlePasswordAudit(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Passwords []string `json:"passwords"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.toolkit.PasswordAudit(input.Passwords))
}

func (s *Server) handleSSLAnalysis(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Target string `json:"target"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.toolkit.SSLAnalysis(input.Target))
}

func (s *Server) handleGetScan(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/scans/")
	scan := s.toolkit.GetScan(id)
	if scan == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
		return
	}
	json.NewEncoder(w).Encode(scan)
}

func (s *Server) handleGetScans(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.toolkit.GetScans())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Penetration Toolkit</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#e91e63}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px;width:200px}
button{padding:10px 20px;background:#e91e63;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.tools{display:grid;grid-template-columns:repeat(2,1fr);gap:15px}
.finding{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0;font-size:13px}
.critical{border-left:4px solid #9b59b6}.high{border-left:4px solid #e74c3c}.medium{border-left:4px solid #f39c12}.low{border-left:4px solid #3498db}.info{border-left:4px solid #95a5a6}
</style>
</head>
<body>
<h1>🔓 Go Penetration Toolkit</h1>
<div class="tools">
<div class="card">
<h3>🔍 Port Scanner</h3>
<input id="portTarget" placeholder="Target IP/Host" value="192.168.1.1">
<button onclick="portScan()">Scan</button>
</div>
<div class="card">
<h3>🐛 Vulnerability Scanner</h3>
<input id="vulnTarget" placeholder="Target URL" value="https://example.com">
<button onclick="vulnScan()">Scan</button>
</div>
<div class="card">
<h3>🔐 Password Audit</h3>
<input id="passwords" placeholder="Passwords (comma-sep)" value="admin,password123,secure@Pass1">
<button onclick="pwdAudit()">Audit</button>
</div>
<div class="card">
<h3>🔒 SSL Analysis</h3>
<input id="sslTarget" placeholder="Target Host" value="google.com">
<button onclick="sslScan()">Analyze</button>
</div>
</div>
<div class="card">
<h3>📋 Results</h3>
<div id="results"></div>
</div>
<script>
let currentScan=null;
async function portScan(){
    const res=await(await fetch('/api/scan/ports',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({target:document.getElementById('portTarget').value})})).json();
    currentScan=res.id;pollResults();
}
async function vulnScan(){
    const res=await(await fetch('/api/scan/vulns',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({target:document.getElementById('vulnTarget').value})})).json();
    currentScan=res.id;pollResults();
}
async function pwdAudit(){
    const res=await(await fetch('/api/scan/passwords',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({passwords:document.getElementById('passwords').value.split(',')})})).json();
    currentScan=res.id;pollResults();
}
async function sslScan(){
    const res=await(await fetch('/api/scan/ssl',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({target:document.getElementById('sslTarget').value})})).json();
    currentScan=res.id;pollResults();
}
async function pollResults(){
    if(!currentScan)return;
    const scan=await(await fetch('/api/scans/'+currentScan)).json();
    document.getElementById('results').innerHTML='<p><strong>'+scan.scan_type+'</strong> - '+scan.status+'</p>'+
        (scan.findings||[]).map(f=>'<div class="finding '+f.severity+'"><strong>'+f.title+'</strong> ('+f.severity+')<br>'+f.description+(f.remediation?'<br><em>Fix: '+f.remediation+'</em>':'')+'</div>').join('');
    if(scan.status==='running')setTimeout(pollResults,1000);
}
</script>
</body>
</html>`)
}

func main() {
	toolkit := NewPentestToolkit()
	server := NewServer(toolkit)

	addr := ":8080"
	fmt.Println("🔓 Go Penetration Toolkit")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("⚠️  FOR EDUCATIONAL/AUTHORIZED USE ONLY")
	fmt.Println()
	fmt.Println("📚 Tools:")
	fmt.Println("   POST /api/scan/ports     - Port scan")
	fmt.Println("   POST /api/scan/vulns     - Vuln scan")
	fmt.Println("   POST /api/scan/passwords - Password audit")
	fmt.Println("   POST /api/scan/ssl       - SSL analysis")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
