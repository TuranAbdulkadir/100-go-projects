package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

// CertificateType represents certificate types
type CertificateType string

const (
	TypeRootCA       CertificateType = "root_ca"
	TypeIntermediate CertificateType = "intermediate"
	TypeServer       CertificateType = "server"
	TypeClient       CertificateType = "client"
)

// Certificate represents a managed certificate
type Certificate struct {
	ID           string          `json:"id"`
	Type         CertificateType `json:"type"`
	CommonName   string          `json:"common_name"`
	Organization string          `json:"organization"`
	DNSNames     []string        `json:"dns_names,omitempty"`
	NotBefore    time.Time       `json:"not_before"`
	NotAfter     time.Time       `json:"not_after"`
	SerialNumber string          `json:"serial_number"`
	Issuer       string          `json:"issuer"`
	Status       string          `json:"status"` // valid, expired, revoked
	CreatedAt    time.Time       `json:"created_at"`
	CertPEM      string          `json:"cert_pem,omitempty"`
	KeyPEM       string          `json:"-"` // Never expose private key in JSON
}

// CertificateRequest represents a CSR
type CertificateRequest struct {
	CommonName   string   `json:"common_name"`
	Organization string   `json:"organization"`
	DNSNames     []string `json:"dns_names,omitempty"`
	ValidDays    int      `json:"valid_days"`
	Type         CertificateType `json:"type"`
}

// CRLEntry represents a revoked certificate
type CRLEntry struct {
	SerialNumber string    `json:"serial_number"`
	RevokedAt    time.Time `json:"revoked_at"`
	Reason       string    `json:"reason"`
}

// CertificateManager manages certificates
type CertificateManager struct {
	certificates map[string]*Certificate
	crl          map[string]*CRLEntry
	rootCA       *Certificate
	rootKey      *rsa.PrivateKey
	mu           sync.RWMutex
	serialNumber int64
}

// NewCertificateManager creates a new certificate manager
func NewCertificateManager() *CertificateManager {
	cm := &CertificateManager{
		certificates: make(map[string]*Certificate),
		crl:          make(map[string]*CRLEntry),
	}

	// Generate root CA
	cm.generateRootCA()

	return cm
}

// generateRootCA generates the root CA certificate
func (cm *CertificateManager) generateRootCA() {
	// Generate RSA key
	key, _ := rsa.GenerateKey(rand.Reader, 2048)

	// Create certificate template
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName:   "Go Certificate Manager Root CA",
			Organization: []string{"Go Security Labs"},
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().AddDate(10, 0, 0), // 10 years
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}

	// Self-sign
	certDER, _ := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)

	// Encode to PEM
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	cm.rootCA = &Certificate{
		ID:           "root_ca",
		Type:         TypeRootCA,
		CommonName:   "Go Certificate Manager Root CA",
		Organization: "Go Security Labs",
		NotBefore:    template.NotBefore,
		NotAfter:     template.NotAfter,
		SerialNumber: "1",
		Issuer:       "Self-Signed",
		Status:       "valid",
		CreatedAt:    time.Now(),
		CertPEM:      string(certPEM),
		KeyPEM:       string(keyPEM),
	}

	cm.rootKey = key
	cm.certificates["root_ca"] = cm.rootCA
}

// IssueCertificate issues a new certificate
func (cm *CertificateManager) IssueCertificate(req *CertificateRequest) (*Certificate, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if req.ValidDays == 0 {
		req.ValidDays = 365
	}

	// Generate key
	key, _ := rsa.GenerateKey(rand.Reader, 2048)

	cm.serialNumber++
	serialNumber := big.NewInt(cm.serialNumber)

	// Create template
	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:   req.CommonName,
			Organization: []string{req.Organization},
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().AddDate(0, 0, req.ValidDays),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		DNSNames:              req.DNSNames,
		BasicConstraintsValid: true,
	}

	// Parse root CA certificate
	block, _ := pem.Decode([]byte(cm.rootCA.CertPEM))
	rootCert, _ := x509.ParseCertificate(block.Bytes)

	// Sign with root CA
	certDER, _ := x509.CreateCertificate(rand.Reader, template, rootCert, &key.PublicKey, cm.rootKey)

	// Encode to PEM
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	cert := &Certificate{
		ID:           fmt.Sprintf("cert_%d", cm.serialNumber),
		Type:         req.Type,
		CommonName:   req.CommonName,
		Organization: req.Organization,
		DNSNames:     req.DNSNames,
		NotBefore:    template.NotBefore,
		NotAfter:     template.NotAfter,
		SerialNumber: serialNumber.String(),
		Issuer:       cm.rootCA.CommonName,
		Status:       "valid",
		CreatedAt:    time.Now(),
		CertPEM:      string(certPEM),
		KeyPEM:       string(keyPEM),
	}

	cm.certificates[cert.ID] = cert
	return cert, nil
}

// RevokeCertificate revokes a certificate
func (cm *CertificateManager) RevokeCertificate(id, reason string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cert, ok := cm.certificates[id]
	if !ok {
		return fmt.Errorf("certificate not found: %s", id)
	}

	if cert.Type == TypeRootCA {
		return fmt.Errorf("cannot revoke root CA")
	}

	cert.Status = "revoked"
	cm.crl[cert.SerialNumber] = &CRLEntry{
		SerialNumber: cert.SerialNumber,
		RevokedAt:    time.Now(),
		Reason:       reason,
	}

	return nil
}

// GetCertificate returns a certificate
func (cm *CertificateManager) GetCertificate(id string) (*Certificate, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	cert, ok := cm.certificates[id]
	return cert, ok
}

// ListCertificates lists all certificates
func (cm *CertificateManager) ListCertificates() []*Certificate {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	// Update status based on expiration
	now := time.Now()
	for _, cert := range cm.certificates {
		if cert.Status != "revoked" {
			if now.After(cert.NotAfter) {
				cert.Status = "expired"
			} else {
				cert.Status = "valid"
			}
		}
	}

	result := make([]*Certificate, 0, len(cm.certificates))
	for _, c := range cm.certificates {
		// Don't expose the actual PEM in list
		certCopy := *c
		certCopy.CertPEM = ""
		result = append(result, &certCopy)
	}
	return result
}

// DownloadCertificate returns the certificate and key PEM
func (cm *CertificateManager) DownloadCertificate(id string) (string, string, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	cert, ok := cm.certificates[id]
	if !ok {
		return "", "", fmt.Errorf("certificate not found")
	}

	return cert.CertPEM, cert.KeyPEM, nil
}

// GetStats returns manager statistics
func (cm *CertificateManager) GetStats() map[string]interface{} {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	valid := 0
	expired := 0
	revoked := 0
	now := time.Now()

	for _, cert := range cm.certificates {
		if cert.Status == "revoked" {
			revoked++
		} else if now.After(cert.NotAfter) {
			expired++
		} else {
			valid++
		}
	}

	return map[string]interface{}{
		"total":   len(cm.certificates),
		"valid":   valid,
		"expired": expired,
		"revoked": revoked,
	}
}

// Server handles HTTP requests
type Server struct {
	manager *CertificateManager
}

func NewServer(manager *CertificateManager) *Server {
	return &Server{manager: manager}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/certificates" && r.Method == "GET":
		s.handleList(w, r)
	case path == "/api/certificates" && r.Method == "POST":
		s.handleIssue(w, r)
	case strings.HasPrefix(path, "/api/certificates/") && strings.HasSuffix(path, "/download"):
		s.handleDownload(w, r)
	case strings.HasPrefix(path, "/api/certificates/") && r.Method == "DELETE":
		s.handleRevoke(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.manager.ListCertificates())
}

func (s *Server) handleIssue(w http.ResponseWriter, r *http.Request) {
	var req CertificateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if req.Type == "" {
		req.Type = TypeServer
	}

	cert, err := s.manager.IssueCertificate(&req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(cert)
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	id := parts[len(parts)-2]

	certPEM, keyPEM, err := s.manager.DownloadCertificate(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"certificate": certPEM,
		"private_key": keyPEM,
	})
}

func (s *Server) handleRevoke(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/certificates/")

	if err := s.manager.RevokeCertificate(id, "User requested"); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Revoked"})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.manager.GetStats())
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Certificate Manager</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#27ae60}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#27ae60;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.danger{background:#e74c3c}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#27ae60}
table{width:100%%;border-collapse:collapse;font-size:13px}th,td{padding:8px;text-align:left;border-bottom:1px solid #0f3460}
.valid{color:#27ae60}.expired{color:#f39c12}.revoked{color:#e74c3c}
</style>
</head>
<body>
<h1>🔐 Go Certificate Manager</h1>
<div class="stats" id="stats"></div>
<div class="card">
<h3>➕ Issue Certificate</h3>
<input id="cn" placeholder="Common Name" value="example.com">
<input id="org" placeholder="Organization" value="Example Inc">
<input id="dns" placeholder="DNS Names (comma-sep)" value="example.com,www.example.com">
<input id="days" type="number" placeholder="Valid Days" value="365" style="width:100px">
<button onclick="issueCert()">Issue</button>
</div>
<div class="card">
<h3>📋 Certificates</h3>
<table id="certs"><tr><th>ID</th><th>Common Name</th><th>Type</th><th>Expires</th><th>Status</th><th>Actions</th></tr></table>
</div>
<script>
async function loadData(){
    const stats=await(await fetch('/api/stats')).json();
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+stats.total+'</h3>Total</div>'+
        '<div class="stat"><h3>'+stats.valid+'</h3>Valid</div>'+
        '<div class="stat"><h3>'+stats.expired+'</h3>Expired</div>'+
        '<div class="stat"><h3>'+stats.revoked+'</h3>Revoked</div>';
    const certs=await(await fetch('/api/certificates')).json();
    document.getElementById('certs').innerHTML='<tr><th>ID</th><th>Common Name</th><th>Type</th><th>Expires</th><th>Status</th><th>Actions</th></tr>'+
        (certs||[]).map(c=>'<tr><td>'+c.id+'</td><td>'+c.common_name+'</td><td>'+c.type+'</td><td>'+new Date(c.not_after).toLocaleDateString()+'</td><td class="'+c.status+'">'+c.status+'</td><td>'+(c.type!=='root_ca'?'<button onclick="download(\''+c.id+'\')">Download</button><button class="danger" onclick="revoke(\''+c.id+'\')">Revoke</button>':'Root CA')+'</td></tr>').join('');
}
async function issueCert(){
    await fetch('/api/certificates',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        common_name:document.getElementById('cn').value,organization:document.getElementById('org').value,
        dns_names:document.getElementById('dns').value.split(','),valid_days:parseInt(document.getElementById('days').value),type:'server'})});loadData();
}
async function download(id){
    const data=await(await fetch('/api/certificates/'+id+'/download')).json();
    console.log('Certificate:',data.certificate);console.log('Private Key:',data.private_key);
    alert('Certificate and key logged to console');
}
async function revoke(id){await fetch('/api/certificates/'+id,{method:'DELETE'});loadData();}
loadData();
</script>
</body>
</html>`)
}

func main() {
	manager := NewCertificateManager()

	// Issue demo certificates
	manager.IssueCertificate(&CertificateRequest{
		CommonName:   "api.example.com",
		Organization: "Example Inc",
		DNSNames:     []string{"api.example.com"},
		ValidDays:    365,
		Type:         TypeServer,
	})

	manager.IssueCertificate(&CertificateRequest{
		CommonName:   "*.internal.local",
		Organization: "Internal Services",
		DNSNames:     []string{"*.internal.local"},
		ValidDays:    90,
		Type:         TypeServer,
	})

	server := NewServer(manager)

	addr := ":8080"
	fmt.Println("🔐 Go Certificate Manager")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET    /api/certificates - List")
	fmt.Println("   POST   /api/certificates - Issue")
	fmt.Println("   DELETE /api/certificates/:id - Revoke")
	fmt.Println("   GET    /api/certificates/:id/download - Download")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
