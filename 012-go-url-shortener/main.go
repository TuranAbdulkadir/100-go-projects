package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	ShortCodeLength = 6
	BaseURL         = "http://localhost:8080"
)

// URL represents a shortened URL entry
type URL struct {
	ShortCode   string    `json:"short_code"`
	OriginalURL string    `json:"original_url"`
	ShortURL    string    `json:"short_url"`
	Clicks      int64     `json:"clicks"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// URLStore manages URL mappings
type URLStore struct {
	urls map[string]*URL
	mu   sync.RWMutex
}

// NewURLStore creates a new URL store
func NewURLStore() *URLStore {
	return &URLStore{
		urls: make(map[string]*URL),
	}
}

// generateShortCode generates a random short code
func generateShortCode() (string, error) {
	bytes := make([]byte, ShortCodeLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	// Use URL-safe base64 and take first N characters
	encoded := base64.URLEncoding.EncodeToString(bytes)
	// Remove non-alphanumeric characters
	var result []rune
	for _, r := range encoded {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			result = append(result, r)
			if len(result) >= ShortCodeLength {
				break
			}
		}
	}
	return string(result), nil
}

// Create creates a new short URL
func (s *URLStore) Create(originalURL string, expiresIn time.Duration) (*URL, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if URL already exists
	for _, url := range s.urls {
		if url.OriginalURL == originalURL {
			return url, nil
		}
	}

	// Generate unique short code
	var shortCode string
	for {
		code, err := generateShortCode()
		if err != nil {
			return nil, err
		}
		if _, exists := s.urls[code]; !exists {
			shortCode = code
			break
		}
	}

	var expiresAt *time.Time
	if expiresIn > 0 {
		t := time.Now().Add(expiresIn)
		expiresAt = &t
	}

	url := &URL{
		ShortCode:   shortCode,
		OriginalURL: originalURL,
		ShortURL:    fmt.Sprintf("%s/s/%s", BaseURL, shortCode),
		Clicks:      0,
		CreatedAt:   time.Now(),
		ExpiresAt:   expiresAt,
	}

	s.urls[shortCode] = url
	return url, nil
}

// Get retrieves a URL by short code
func (s *URLStore) Get(shortCode string) *URL {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.urls[shortCode]
}

// IncrementClicks increments the click counter
func (s *URLStore) IncrementClicks(shortCode string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if url, exists := s.urls[shortCode]; exists {
		url.Clicks++
	}
}

// GetAll returns all URLs
func (s *URLStore) GetAll() []*URL {
	s.mu.RLock()
	defer s.mu.RUnlock()

	urls := make([]*URL, 0, len(s.urls))
	for _, url := range s.urls {
		urls = append(urls, url)
	}
	return urls
}

// Delete removes a URL
func (s *URLStore) Delete(shortCode string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.urls[shortCode]; !exists {
		return false
	}
	delete(s.urls, shortCode)
	return true
}

// GetStats returns statistics
func (s *URLStore) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	totalClicks := int64(0)
	for _, url := range s.urls {
		totalClicks += url.Clicks
	}

	return map[string]interface{}{
		"total_urls":   len(s.urls),
		"total_clicks": totalClicks,
	}
}

// Server handles HTTP requests
type Server struct {
	store *URLStore
}

// NewServer creates a new server
func NewServer(store *URLStore) *Server {
	return &Server{store: store}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/shorten" && r.Method == "POST":
		s.handleShorten(w, r)
	case path == "/api/urls" && r.Method == "GET":
		s.handleList(w, r)
	case path == "/api/stats" && r.Method == "GET":
		s.handleStats(w, r)
	case strings.HasPrefix(path, "/api/urls/") && r.Method == "DELETE":
		s.handleDelete(w, r)
	case strings.HasPrefix(path, "/s/"):
		s.handleRedirect(w, r)
	case path == "" || path == "/":
		s.handleHome(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
    <title>Go URL Shortener</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 600px; margin: 50px auto; padding: 20px; }
        input { width: 100%%; padding: 10px; margin: 10px 0; box-sizing: border-box; }
        button { background: #3498db; color: white; padding: 10px 20px; border: none; cursor: pointer; }
        button:hover { background: #2980b9; }
        .result { margin-top: 20px; padding: 20px; background: #f0f0f0; }
        a { color: #3498db; }
    </style>
</head>
<body>
    <h1>🔗 Go URL Shortener</h1>
    <form id="form">
        <input type="url" id="url" placeholder="Enter URL to shorten..." required>
        <button type="submit">Shorten</button>
    </form>
    <div id="result" class="result" style="display:none"></div>
    <script>
        document.getElementById('form').onsubmit = async (e) => {
            e.preventDefault();
            const url = document.getElementById('url').value;
            const res = await fetch('/api/shorten', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({url: url})
            });
            const data = await res.json();
            document.getElementById('result').style.display = 'block';
            document.getElementById('result').innerHTML = 
                '<p>Short URL: <a href="' + data.short_url + '">' + data.short_url + '</a></p>' +
                '<p>Original: ' + data.original_url + '</p>';
        };
    </script>
</body>
</html>`)
}

func (s *Server) handleShorten(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var input struct {
		URL       string `json:"url"`
		ExpiresIn int    `json:"expires_in"` // hours
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}

	if input.URL == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "URL is required"})
		return
	}

	// Validate URL
	if !strings.HasPrefix(input.URL, "http://") && !strings.HasPrefix(input.URL, "https://") {
		input.URL = "https://" + input.URL
	}

	var expiresIn time.Duration
	if input.ExpiresIn > 0 {
		expiresIn = time.Duration(input.ExpiresIn) * time.Hour
	}

	url, err := s.store.Create(input.URL, expiresIn)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to create short URL"})
		return
	}

	json.NewEncoder(w).Encode(url)
}

func (s *Server) handleRedirect(w http.ResponseWriter, r *http.Request) {
	shortCode := strings.TrimPrefix(r.URL.Path, "/s/")

	url := s.store.Get(shortCode)
	if url == nil {
		http.NotFound(w, r)
		return
	}

	// Check expiration
	if url.ExpiresAt != nil && time.Now().After(*url.ExpiresAt) {
		http.Error(w, "Link has expired", http.StatusGone)
		return
	}

	s.store.IncrementClicks(shortCode)
	http.Redirect(w, r, url.OriginalURL, http.StatusMovedPermanently)
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.store.GetAll())
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.store.GetStats())
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	shortCode := strings.TrimPrefix(r.URL.Path, "/api/urls/")

	if s.store.Delete(shortCode) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func main() {
	store := NewURLStore()
	server := NewServer(store)

	addr := ":8080"
	fmt.Println("🔗 Go URL Shortener")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 API Endpoints:")
	fmt.Println("   POST   /api/shorten      - Shorten a URL")
	fmt.Println("   GET    /api/urls         - List all URLs")
	fmt.Println("   GET    /api/stats        - Get statistics")
	fmt.Println("   DELETE /api/urls/:code   - Delete a URL")
	fmt.Println("   GET    /s/:code          - Redirect to original")
	fmt.Println()
	fmt.Println("🖥️  Web UI: http://localhost:8080")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
