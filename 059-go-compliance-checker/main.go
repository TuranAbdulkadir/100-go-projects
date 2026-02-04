package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ComplianceFramework represents a compliance framework
type ComplianceFramework string

const (
	FrameworkGDPR    ComplianceFramework = "GDPR"
	FrameworkHIPAA   ComplianceFramework = "HIPAA"
	FrameworkPCIDSS  ComplianceFramework = "PCI-DSS"
	FrameworkSOC2    ComplianceFramework = "SOC2"
	FrameworkISO27001 ComplianceFramework = "ISO27001"
)

// CheckStatus represents check result status
type CheckStatus string

const (
	StatusPassed    CheckStatus = "passed"
	StatusFailed    CheckStatus = "failed"
	StatusWarning   CheckStatus = "warning"
	StatusNotApplicable CheckStatus = "not_applicable"
)

// ComplianceCheck represents a compliance requirement check
type ComplianceCheck struct {
	ID          string              `json:"id"`
	Framework   ComplianceFramework `json:"framework"`
	Category    string              `json:"category"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Requirement string              `json:"requirement"`
	Status      CheckStatus         `json:"status"`
	Evidence    string              `json:"evidence,omitempty"`
	Remediation string              `json:"remediation,omitempty"`
	LastChecked time.Time           `json:"last_checked"`
}

// ComplianceReport represents a compliance audit report
type ComplianceReport struct {
	ID          string              `json:"id"`
	Framework   ComplianceFramework `json:"framework"`
	Timestamp   time.Time           `json:"timestamp"`
	Checks      []*ComplianceCheck  `json:"checks"`
	Summary     *ComplianceSummary  `json:"summary"`
	Score       float64             `json:"score"` // 0-100
}

// ComplianceSummary contains compliance check summary
type ComplianceSummary struct {
	Total          int `json:"total"`
	Passed         int `json:"passed"`
	Failed         int `json:"failed"`
	Warnings       int `json:"warnings"`
	NotApplicable  int `json:"not_applicable"`
}

// ComplianceChecker performs compliance checks
type ComplianceChecker struct {
	checks   map[string][]*ComplianceCheck // framework -> checks
	reports  []*ComplianceReport
	mu       sync.RWMutex
	reportID int
}

// NewComplianceChecker creates a new compliance checker
func NewComplianceChecker() *ComplianceChecker {
	cc := &ComplianceChecker{
		checks:  make(map[string][]*ComplianceCheck),
		reports: []*ComplianceReport{},
	}

	// Initialize framework checks
	cc.initGDPRChecks()
	cc.initPCIChecks()
	cc.initSOC2Checks()

	return cc
}

// initGDPRChecks initializes GDPR compliance checks
func (cc *ComplianceChecker) initGDPRChecks() {
	checks := []*ComplianceCheck{
		{ID: "gdpr_1", Framework: FrameworkGDPR, Category: "Data Protection", Name: "Lawful Basis", Description: "Processing has lawful basis", Requirement: "Article 6"},
		{ID: "gdpr_2", Framework: FrameworkGDPR, Category: "Consent", Name: "Consent Management", Description: "Consent is freely given and documented", Requirement: "Article 7"},
		{ID: "gdpr_3", Framework: FrameworkGDPR, Category: "Rights", Name: "Right to Access", Description: "Individuals can access their data", Requirement: "Article 15"},
		{ID: "gdpr_4", Framework: FrameworkGDPR, Category: "Rights", Name: "Right to Erasure", Description: "Individuals can request data deletion", Requirement: "Article 17"},
		{ID: "gdpr_5", Framework: FrameworkGDPR, Category: "Rights", Name: "Data Portability", Description: "Data can be exported", Requirement: "Article 20"},
		{ID: "gdpr_6", Framework: FrameworkGDPR, Category: "Security", Name: "Encryption", Description: "Data is encrypted at rest and in transit", Requirement: "Article 32"},
		{ID: "gdpr_7", Framework: FrameworkGDPR, Category: "Security", Name: "Access Controls", Description: "Appropriate access controls in place", Requirement: "Article 32"},
		{ID: "gdpr_8", Framework: FrameworkGDPR, Category: "Breach", Name: "Breach Notification", Description: "72-hour breach notification process", Requirement: "Article 33"},
		{ID: "gdpr_9", Framework: FrameworkGDPR, Category: "DPO", Name: "Data Protection Officer", Description: "DPO appointed if required", Requirement: "Article 37"},
		{ID: "gdpr_10", Framework: FrameworkGDPR, Category: "Records", Name: "Processing Records", Description: "Records of processing activities", Requirement: "Article 30"},
	}
	cc.checks[string(FrameworkGDPR)] = checks
}

// initPCIChecks initializes PCI-DSS compliance checks
func (cc *ComplianceChecker) initPCIChecks() {
	checks := []*ComplianceCheck{
		{ID: "pci_1", Framework: FrameworkPCIDSS, Category: "Network", Name: "Firewall Configuration", Description: "Install and maintain firewall", Requirement: "Req 1"},
		{ID: "pci_2", Framework: FrameworkPCIDSS, Category: "Defaults", Name: "Change Defaults", Description: "Don't use vendor defaults", Requirement: "Req 2"},
		{ID: "pci_3", Framework: FrameworkPCIDSS, Category: "Data", Name: "Protect Stored Data", Description: "Protect stored cardholder data", Requirement: "Req 3"},
		{ID: "pci_4", Framework: FrameworkPCIDSS, Category: "Encryption", Name: "Encrypt Transmission", Description: "Encrypt transmission of cardholder data", Requirement: "Req 4"},
		{ID: "pci_5", Framework: FrameworkPCIDSS, Category: "Malware", Name: "Anti-virus", Description: "Use and update anti-virus software", Requirement: "Req 5"},
		{ID: "pci_6", Framework: FrameworkPCIDSS, Category: "Systems", Name: "Secure Systems", Description: "Develop and maintain secure systems", Requirement: "Req 6"},
		{ID: "pci_7", Framework: FrameworkPCIDSS, Category: "Access", Name: "Restrict Access", Description: "Restrict access to cardholder data", Requirement: "Req 7"},
		{ID: "pci_8", Framework: FrameworkPCIDSS, Category: "Authentication", Name: "Unique IDs", Description: "Assign unique IDs to each person", Requirement: "Req 8"},
		{ID: "pci_9", Framework: FrameworkPCIDSS, Category: "Physical", Name: "Physical Access", Description: "Restrict physical access", Requirement: "Req 9"},
		{ID: "pci_10", Framework: FrameworkPCIDSS, Category: "Monitoring", Name: "Track Access", Description: "Track and monitor all access", Requirement: "Req 10"},
	}
	cc.checks[string(FrameworkPCIDSS)] = checks
}

// initSOC2Checks initializes SOC2 compliance checks
func (cc *ComplianceChecker) initSOC2Checks() {
	checks := []*ComplianceCheck{
		{ID: "soc2_1", Framework: FrameworkSOC2, Category: "Security", Name: "Access Control", Description: "Logical and physical access controls", Requirement: "CC6.1"},
		{ID: "soc2_2", Framework: FrameworkSOC2, Category: "Security", Name: "System Operations", Description: "System operation monitoring", Requirement: "CC7.1"},
		{ID: "soc2_3", Framework: FrameworkSOC2, Category: "Security", Name: "Change Management", Description: "Change management controls", Requirement: "CC8.1"},
		{ID: "soc2_4", Framework: FrameworkSOC2, Category: "Availability", Name: "Capacity Planning", Description: "Capacity planning and monitoring", Requirement: "A1.1"},
		{ID: "soc2_5", Framework: FrameworkSOC2, Category: "Availability", Name: "Backup & Recovery", Description: "Backup and recovery procedures", Requirement: "A1.2"},
		{ID: "soc2_6", Framework: FrameworkSOC2, Category: "Confidentiality", Name: "Data Classification", Description: "Information classification", Requirement: "C1.1"},
		{ID: "soc2_7", Framework: FrameworkSOC2, Category: "Confidentiality", Name: "Data Protection", Description: "Protection of confidential info", Requirement: "C1.2"},
		{ID: "soc2_8", Framework: FrameworkSOC2, Category: "Privacy", Name: "Privacy Notice", Description: "Privacy notice provided", Requirement: "P1.1"},
		{ID: "soc2_9", Framework: FrameworkSOC2, Category: "Privacy", Name: "Consent", Description: "Consent obtained", Requirement: "P2.1"},
		{ID: "soc2_10", Framework: FrameworkSOC2, Category: "Privacy", Name: "Data Retention", Description: "Data retention policies", Requirement: "P4.1"},
	}
	cc.checks[string(FrameworkSOC2)] = checks
}

// RunAudit runs a compliance audit
func (cc *ComplianceChecker) RunAudit(framework ComplianceFramework) *ComplianceReport {
	cc.mu.Lock()
	defer cc.mu.Unlock()

	checks, ok := cc.checks[string(framework)]
	if !ok {
		return nil
	}

	// Simulate running checks
	auditedChecks := []*ComplianceCheck{}
	for _, c := range checks {
		check := *c
		check.LastChecked = time.Now()

		// Simulate check result (in production, would run actual checks)
		r := time.Now().UnixNano() % 100
		if r < 70 {
			check.Status = StatusPassed
			check.Evidence = "Automated verification passed"
		} else if r < 85 {
			check.Status = StatusWarning
			check.Evidence = "Partial compliance detected"
			check.Remediation = "Review and strengthen controls"
		} else {
			check.Status = StatusFailed
			check.Evidence = "Compliance gap identified"
			check.Remediation = "Immediate action required to address gap"
		}

		auditedChecks = append(auditedChecks, &check)
	}

	// Calculate summary
	summary := &ComplianceSummary{Total: len(auditedChecks)}
	for _, c := range auditedChecks {
		switch c.Status {
		case StatusPassed:
			summary.Passed++
		case StatusFailed:
			summary.Failed++
		case StatusWarning:
			summary.Warnings++
		case StatusNotApplicable:
			summary.NotApplicable++
		}
	}

	// Calculate score
	applicable := summary.Total - summary.NotApplicable
	score := float64(0)
	if applicable > 0 {
		score = float64(summary.Passed*100+summary.Warnings*50) / float64(applicable)
	}

	cc.reportID++
	report := &ComplianceReport{
		ID:        fmt.Sprintf("report_%d", cc.reportID),
		Framework: framework,
		Timestamp: time.Now(),
		Checks:    auditedChecks,
		Summary:   summary,
		Score:     score,
	}

	cc.reports = append(cc.reports, report)
	return report
}

// GetReports returns all reports
func (cc *ComplianceChecker) GetReports() []*ComplianceReport {
	cc.mu.RLock()
	defer cc.mu.RUnlock()
	return cc.reports
}

// GetFrameworks returns available frameworks
func (cc *ComplianceChecker) GetFrameworks() []ComplianceFramework {
	return []ComplianceFramework{FrameworkGDPR, FrameworkPCIDSS, FrameworkSOC2, FrameworkHIPAA, FrameworkISO27001}
}

// Server handles HTTP requests
type Server struct {
	checker *ComplianceChecker
}

func NewServer(checker *ComplianceChecker) *Server {
	return &Server{checker: checker}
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
	case path == "/api/frameworks" && r.Method == "GET":
		s.handleGetFrameworks(w, r)
	case path == "/api/audit" && r.Method == "POST":
		s.handleRunAudit(w, r)
	case path == "/api/reports" && r.Method == "GET":
		s.handleGetReports(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleGetFrameworks(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.checker.GetFrameworks())
}

func (s *Server) handleRunAudit(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Framework ComplianceFramework `json:"framework"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	report := s.checker.RunAudit(input.Framework)
	if report == nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unknown framework"})
		return
	}

	json.NewEncoder(w).Encode(report)
}

func (s *Server) handleGetReports(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.checker.GetReports())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Compliance Checker</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#4caf50}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
select,button{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px;cursor:pointer}
button{background:#4caf50}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px}
.passed h3{color:#4caf50}.failed h3{color:#e74c3c}.warning h3{color:#f39c12}
.score{font-size:48px;font-weight:bold;text-align:center;padding:20px}
.check{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0}
.check.passed{border-left:4px solid #4caf50}.check.failed{border-left:4px solid #e74c3c}.check.warning{border-left:4px solid #f39c12}
</style>
</head>
<body>
<h1>✅ Go Compliance Checker</h1>
<div class="card">
<h3>🔍 Run Compliance Audit</h3>
<select id="framework">
<option value="GDPR">GDPR</option>
<option value="PCI-DSS">PCI-DSS</option>
<option value="SOC2">SOC2</option>
</select>
<button onclick="runAudit()">Run Audit</button>
</div>
<div class="card" id="results" style="display:none">
<h3>📊 Audit Results</h3>
<div class="score" id="score"></div>
<div class="stats" id="stats"></div>
<h4>Checks:</h4>
<div id="checks"></div>
</div>
<script>
async function runAudit(){
    const fw=document.getElementById('framework').value;
    const report=await(await fetch('/api/audit',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({framework:fw})})).json();
    document.getElementById('results').style.display='block';
    document.getElementById('score').innerHTML='<span style="color:'+(report.score>=80?'#4caf50':report.score>=60?'#f39c12':'#e74c3c')+'">'+report.score.toFixed(1)+'%%</span><br><small>Compliance Score</small>';
    const s=report.summary;
    document.getElementById('stats').innerHTML=
        '<div class="stat passed"><h3>'+s.passed+'</h3>Passed</div>'+
        '<div class="stat failed"><h3>'+s.failed+'</h3>Failed</div>'+
        '<div class="stat warning"><h3>'+s.warnings+'</h3>Warnings</div>'+
        '<div class="stat"><h3>'+s.total+'</h3>Total</div>';
    document.getElementById('checks').innerHTML=(report.checks||[]).map(c=>
        '<div class="check '+c.status+'"><strong>['+c.requirement+']</strong> '+c.name+' - '+c.description+'<br><small>'+c.status.toUpperCase()+(c.remediation?' | '+c.remediation:'')+'</small></div>'
    ).join('');
}
</script>
</body>
</html>`)
}

func main() {
	checker := NewComplianceChecker()
	server := NewServer(checker)

	addr := ":8080"
	fmt.Println("✅ Go Compliance Checker")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Supported Frameworks:")
	fmt.Println("   • GDPR (EU Data Protection)")
	fmt.Println("   • PCI-DSS (Payment Card Industry)")
	fmt.Println("   • SOC2 (Service Organization)")
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/frameworks - List frameworks")
	fmt.Println("   POST /api/audit      - Run audit")
	fmt.Println("   GET  /api/reports    - Get reports")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
