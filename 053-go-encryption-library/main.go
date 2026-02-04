package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/chacha20poly1305"
)

// Algorithm represents encryption algorithm
type Algorithm string

const (
	AlgAES256GCM   Algorithm = "aes-256-gcm"
	AlgChaCha20    Algorithm = "chacha20-poly1305"
	AlgRSA2048     Algorithm = "rsa-2048"
	AlgRSA4096     Algorithm = "rsa-4096"
)

// EncryptionResult holds encryption result
type EncryptionResult struct {
	Algorithm  Algorithm `json:"algorithm"`
	Ciphertext string    `json:"ciphertext"`
	Nonce      string    `json:"nonce,omitempty"`
	Tag        string    `json:"tag,omitempty"`
}

// KeyPair holds RSA key pair
type KeyPair struct {
	ID         string `json:"id"`
	PublicKey  string `json:"public_key"`
	PrivateKey string `json:"-"` // Never expose
}

// HashResult holds hash result
type HashResult struct {
	Algorithm string `json:"algorithm"`
	Hash      string `json:"hash"`
	Salt      string `json:"salt,omitempty"`
}

// EncryptionLibrary provides cryptographic operations
type EncryptionLibrary struct {
	keys      map[string]*KeyPair
	mu        sync.RWMutex
	keyID     int
}

// NewEncryptionLibrary creates a new encryption library
func NewEncryptionLibrary() *EncryptionLibrary {
	return &EncryptionLibrary{
		keys: make(map[string]*KeyPair),
	}
}

// EncryptAESGCM encrypts using AES-256-GCM
func (el *EncryptionLibrary) EncryptAESGCM(plaintext string, key []byte) (*EncryptionResult, error) {
	// Ensure key is 32 bytes
	keyHash := sha256.Sum256(key)

	block, err := aes.NewCipher(keyHash[:])
	if err != nil {
		return nil, err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := aesGCM.Seal(nil, nonce, []byte(plaintext), nil)

	return &EncryptionResult{
		Algorithm:  AlgAES256GCM,
		Ciphertext: base64.StdEncoding.EncodeToString(ciphertext),
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
	}, nil
}

// DecryptAESGCM decrypts AES-256-GCM ciphertext
func (el *EncryptionLibrary) DecryptAESGCM(ciphertext, nonceB64 string, key []byte) (string, error) {
	keyHash := sha256.Sum256(key)

	block, err := aes.NewCipher(keyHash[:])
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	ciphertextBytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	nonce, err := base64.StdEncoding.DecodeString(nonceB64)
	if err != nil {
		return "", err
	}

	plaintext, err := aesGCM.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// EncryptChaCha20 encrypts using ChaCha20-Poly1305
func (el *EncryptionLibrary) EncryptChaCha20(plaintext string, key []byte) (*EncryptionResult, error) {
	keyHash := sha256.Sum256(key)

	aead, err := chacha20poly1305.New(keyHash[:])
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := aead.Seal(nil, nonce, []byte(plaintext), nil)

	return &EncryptionResult{
		Algorithm:  AlgChaCha20,
		Ciphertext: base64.StdEncoding.EncodeToString(ciphertext),
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
	}, nil
}

// DecryptChaCha20 decrypts ChaCha20-Poly1305 ciphertext
func (el *EncryptionLibrary) DecryptChaCha20(ciphertext, nonceB64 string, key []byte) (string, error) {
	keyHash := sha256.Sum256(key)

	aead, err := chacha20poly1305.New(keyHash[:])
	if err != nil {
		return "", err
	}

	ciphertextBytes, _ := base64.StdEncoding.DecodeString(ciphertext)
	nonce, _ := base64.StdEncoding.DecodeString(nonceB64)

	plaintext, err := aead.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// GenerateRSAKeyPair generates RSA key pair
func (el *EncryptionLibrary) GenerateRSAKeyPair(bits int) (*KeyPair, error) {
	el.mu.Lock()
	defer el.mu.Unlock()

	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, err
	}

	// Encode private key
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	// Encode public key
	publicKeyBytes, _ := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	el.keyID++
	keyPair := &KeyPair{
		ID:         fmt.Sprintf("key_%d", el.keyID),
		PublicKey:  string(publicKeyPEM),
		PrivateKey: string(privateKeyPEM),
	}

	el.keys[keyPair.ID] = keyPair
	return keyPair, nil
}

// EncryptRSA encrypts with RSA public key
func (el *EncryptionLibrary) EncryptRSA(plaintext, publicKeyPEM string) (string, error) {
	block, _ := pem.Decode([]byte(publicKeyPEM))
	if block == nil {
		return "", fmt.Errorf("invalid PEM")
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return "", err
	}

	rsaKey, ok := pub.(*rsa.PublicKey)
	if !ok {
		return "", fmt.Errorf("not RSA key")
	}

	ciphertext, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, rsaKey, []byte(plaintext), nil)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptRSA decrypts with RSA private key
func (el *EncryptionLibrary) DecryptRSA(ciphertext, privateKeyPEM string) (string, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		return "", fmt.Errorf("invalid PEM")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}

	ciphertextBytes, _ := base64.StdEncoding.DecodeString(ciphertext)

	plaintext, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, privateKey, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// HashSHA256 computes SHA256 hash
func (el *EncryptionLibrary) HashSHA256(data string) *HashResult {
	hash := sha256.Sum256([]byte(data))
	return &HashResult{
		Algorithm: "sha256",
		Hash:      hex.EncodeToString(hash[:]),
	}
}

// HashBcrypt computes bcrypt hash
func (el *EncryptionLibrary) HashBcrypt(password string) (*HashResult, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &HashResult{
		Algorithm: "bcrypt",
		Hash:      string(hash),
	}, nil
}

// VerifyBcrypt verifies bcrypt hash
func (el *EncryptionLibrary) VerifyBcrypt(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// GenerateRandomBytes generates random bytes
func (el *EncryptionLibrary) GenerateRandomBytes(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// GetKeyPair returns a key pair
func (el *EncryptionLibrary) GetKeyPair(id string) (*KeyPair, bool) {
	el.mu.RLock()
	defer el.mu.RUnlock()
	kp, ok := el.keys[id]
	return kp, ok
}

// Server handles HTTP requests
type Server struct {
	lib *EncryptionLibrary
}

func NewServer(lib *EncryptionLibrary) *Server {
	return &Server{lib: lib}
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
	case path == "/api/encrypt" && r.Method == "POST":
		s.handleEncrypt(w, r)
	case path == "/api/decrypt" && r.Method == "POST":
		s.handleDecrypt(w, r)
	case path == "/api/hash" && r.Method == "POST":
		s.handleHash(w, r)
	case path == "/api/keys" && r.Method == "POST":
		s.handleGenerateKey(w, r)
	case path == "/api/random" && r.Method == "GET":
		s.handleRandom(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleEncrypt(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Plaintext string    `json:"plaintext"`
		Key       string    `json:"key"`
		Algorithm Algorithm `json:"algorithm"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	var result *EncryptionResult
	var err error

	switch input.Algorithm {
	case AlgAES256GCM, "":
		result, err = s.lib.EncryptAESGCM(input.Plaintext, []byte(input.Key))
	case AlgChaCha20:
		result, err = s.lib.EncryptChaCha20(input.Plaintext, []byte(input.Key))
	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unknown algorithm"})
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(result)
}

func (s *Server) handleDecrypt(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Ciphertext string    `json:"ciphertext"`
		Nonce      string    `json:"nonce"`
		Key        string    `json:"key"`
		Algorithm  Algorithm `json:"algorithm"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	var plaintext string
	var err error

	switch input.Algorithm {
	case AlgAES256GCM, "":
		plaintext, err = s.lib.DecryptAESGCM(input.Ciphertext, input.Nonce, []byte(input.Key))
	case AlgChaCha20:
		plaintext, err = s.lib.DecryptChaCha20(input.Ciphertext, input.Nonce, []byte(input.Key))
	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unknown algorithm"})
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"plaintext": plaintext})
}

func (s *Server) handleHash(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Data      string `json:"data"`
		Algorithm string `json:"algorithm"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	switch input.Algorithm {
	case "bcrypt":
		result, err := s.lib.HashBcrypt(input.Data)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(result)
	default:
		json.NewEncoder(w).Encode(s.lib.HashSHA256(input.Data))
	}
}

func (s *Server) handleGenerateKey(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Bits int `json:"bits"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.Bits == 0 {
		input.Bits = 2048
	}

	keyPair, err := s.lib.GenerateRSAKeyPair(input.Bits)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(keyPair)
}

func (s *Server) handleRandom(w http.ResponseWriter, r *http.Request) {
	bytes, _ := s.lib.GenerateRandomBytes(32)
	json.NewEncoder(w).Encode(map[string]string{"random": bytes})
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Encryption Library</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#3498db}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,textarea,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px;width:200px}
textarea{width:95%%;height:80px}
button{padding:10px 20px;background:#3498db;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
pre{background:#0f3460;padding:15px;border-radius:5px;overflow-x:auto;font-size:12px}
.grid{display:grid;grid-template-columns:1fr 1fr;gap:20px}
</style>
</head>
<body>
<h1>🔒 Go Encryption Library</h1>
<div class="grid">
<div class="card">
<h3>🔐 Symmetric Encryption</h3>
<select id="algo"><option value="aes-256-gcm">AES-256-GCM</option><option value="chacha20-poly1305">ChaCha20-Poly1305</option></select>
<input id="key" placeholder="Encryption Key" value="my-secret-key">
<textarea id="plaintext" placeholder="Plaintext">Hello, World!</textarea>
<button onclick="encrypt()">Encrypt</button>
<button onclick="decrypt()">Decrypt</button>
<pre id="symResult"></pre>
</div>
<div class="card">
<h3>#️⃣ Hashing</h3>
<select id="hashAlgo"><option value="sha256">SHA-256</option><option value="bcrypt">Bcrypt</option></select>
<textarea id="hashInput" placeholder="Data to hash">password123</textarea>
<button onclick="hash()">Hash</button>
<pre id="hashResult"></pre>
</div>
</div>
<div class="card">
<h3>🔑 RSA Key Generation</h3>
<select id="bits"><option value="2048">2048 bits</option><option value="4096">4096 bits</option></select>
<button onclick="generateKey()">Generate</button>
<pre id="keyResult" style="max-height:200px;overflow:auto"></pre>
</div>
<script>
let lastResult={};
async function encrypt(){
    const res=await(await fetch('/api/encrypt',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        plaintext:document.getElementById('plaintext').value,key:document.getElementById('key').value,algorithm:document.getElementById('algo').value})})).json();
    lastResult=res;
    document.getElementById('symResult').textContent=JSON.stringify(res,null,2);
}
async function decrypt(){
    const res=await(await fetch('/api/decrypt',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        ciphertext:lastResult.ciphertext,nonce:lastResult.nonce,key:document.getElementById('key').value,algorithm:document.getElementById('algo').value})})).json();
    document.getElementById('symResult').textContent=JSON.stringify(res,null,2);
}
async function hash(){
    const res=await(await fetch('/api/hash',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        data:document.getElementById('hashInput').value,algorithm:document.getElementById('hashAlgo').value})})).json();
    document.getElementById('hashResult').textContent=JSON.stringify(res,null,2);
}
async function generateKey(){
    const res=await(await fetch('/api/keys',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({bits:parseInt(document.getElementById('bits').value)})})).json();
    document.getElementById('keyResult').textContent=JSON.stringify(res,null,2);
}
</script>
</body>
</html>`)
}

func main() {
	lib := NewEncryptionLibrary()
	server := NewServer(lib)

	addr := ":8080"
	fmt.Println("🔒 Go Encryption Library")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/encrypt - Encrypt data")
	fmt.Println("   POST /api/decrypt - Decrypt data")
	fmt.Println("   POST /api/hash    - Hash data")
	fmt.Println("   POST /api/keys    - Generate RSA keys")
	fmt.Println("   GET  /api/random  - Random bytes")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
