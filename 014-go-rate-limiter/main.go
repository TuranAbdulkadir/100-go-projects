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

// RateLimiter implements token bucket algorithm
type RateLimiter struct {
	buckets    map[string]*Bucket
	rate       int           // tokens per interval
	interval   time.Duration // refill interval
	bucketSize int           // max tokens
	mu         sync.RWMutex
}

// Bucket represents a token bucket for a client
type Bucket struct {
	Tokens     int
	LastRefill time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(rate int, interval time.Duration, bucketSize int) *RateLimiter {
	rl := &RateLimiter{
		buckets:    make(map[string]*Bucket),
		rate:       rate,
		interval:   interval,
		bucketSize: bucketSize,
	}

	// Cleanup old buckets periodically
	go rl.cleanup()

	return rl
}

// Allow checks if a request is allowed
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	bucket, exists := rl.buckets[key]
	if !exists {
		bucket = &Bucket{
			Tokens:     rl.bucketSize,
			LastRefill: time.Now(),
		}
		rl.buckets[key] = bucket
	}

	// Refill tokens based on elapsed time
	now := time.Now()
	elapsed := now.Sub(bucket.LastRefill)
	tokensToAdd := int(elapsed / rl.interval) * rl.rate

	if tokensToAdd > 0 {
		bucket.Tokens = min(bucket.Tokens+tokensToAdd, rl.bucketSize)
		bucket.LastRefill = now
	}

	// Check if request is allowed
	if bucket.Tokens > 0 {
		bucket.Tokens--
		return true
	}

	return false
}

// GetStatus returns the current status for a key
func (rl *RateLimiter) GetStatus(key string) (int, time.Duration) {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	bucket, exists := rl.buckets[key]
	if !exists {
		return rl.bucketSize, 0
	}

	// Calculate time until next token
	elapsed := time.Since(bucket.LastRefill)
	nextToken := rl.interval - (elapsed % rl.interval)

	return bucket.Tokens, nextToken
}

// cleanup removes old buckets
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for key, bucket := range rl.buckets {
			if now.Sub(bucket.LastRefill) > time.Hour {
				delete(rl.buckets, key)
			}
		}
		rl.mu.Unlock()
	}
}

// GetStats returns limiter statistics
func (rl *RateLimiter) GetStats() map[string]interface{} {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	totalTokens := 0
	for _, bucket := range rl.buckets {
		totalTokens += bucket.Tokens
	}

	return map[string]interface{}{
		"active_clients":  len(rl.buckets),
		"total_tokens":    totalTokens,
		"rate":            rl.rate,
		"interval":        rl.interval.String(),
		"bucket_size":     rl.bucketSize,
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Middleware wraps an http.Handler with rate limiting
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get client identifier (IP or API key)
		clientIP := getClientIP(r)
		
		// Check rate limit
		if !rl.Allow(clientIP) {
			remaining, resetIn := rl.GetStatus(clientIP)
			
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rl.bucketSize))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
			w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", int(resetIn.Seconds())))
			w.Header().Set("Retry-After", fmt.Sprintf("%d", int(resetIn.Seconds())+1))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":       "Too many requests",
				"retry_after": int(resetIn.Seconds()) + 1,
			})
			return
		}

		// Add rate limit headers
		remaining, _ := rl.GetStatus(clientIP)
		w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rl.bucketSize))
		w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		next.ServeHTTP(w, r)
	})
}

func getClientIP(r *http.Request) string {
	// Check for forwarded IP
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		parts := strings.Split(ip, ",")
		return strings.TrimSpace(parts[0])
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	// Fall back to remote address
	parts := strings.Split(r.RemoteAddr, ":")
	return parts[0]
}

// Server handles HTTP requests
type Server struct {
	limiter *RateLimiter
}

// NewServer creates a new server
func NewServer(limiter *RateLimiter) *Server {
	return &Server{limiter: limiter}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case path == "/api/test":
		s.handleTest(w, r)
	case path == "/api/stats":
		s.handleStats(w, r)
	case path == "/api/health":
		s.handleHealth(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleTest(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"message":   "Request succeeded!",
		"timestamp": time.Now().Format(time.RFC3339),
		"ip":        getClientIP(r),
	})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.limiter.GetStats())
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
	})
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
    <title>Go Rate Limiter</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        button { background: #3498db; color: white; padding: 15px 30px; border: none; cursor: pointer; font-size: 18px; margin: 10px; }
        button:hover { background: #2980b9; }
        button:disabled { background: #bdc3c7; cursor: not-allowed; }
        #result { margin-top: 20px; padding: 20px; background: #f0f0f0; white-space: pre-wrap; }
        .success { background: #2ecc71 !important; color: white; }
        .error { background: #e74c3c !important; color: white; }
        .stats { background: #ecf0f1; padding: 20px; margin-top: 20px; }
    </style>
</head>
<body>
    <h1>🚦 Go Rate Limiter Demo</h1>
    <p>Click the button to test the rate limiter. You get 10 requests per minute.</p>
    
    <button onclick="testAPI()">Test API</button>
    <button onclick="spamAPI()">Spam API (10x)</button>
    <button onclick="getStats()">Get Stats</button>
    
    <div id="result"></div>
    <div id="stats" class="stats"></div>
    
    <script>
        async function testAPI() {
            try {
                const res = await fetch('/api/test');
                const data = await res.json();
                const resultDiv = document.getElementById('result');
                resultDiv.className = res.ok ? 'success' : 'error';
                resultDiv.innerHTML = 'Status: ' + res.status + '\n' +
                    'Remaining: ' + res.headers.get('X-RateLimit-Remaining') + '/' +
                    res.headers.get('X-RateLimit-Limit') + '\n\n' +
                    JSON.stringify(data, null, 2);
            } catch(e) {
                document.getElementById('result').innerHTML = 'Error: ' + e.message;
            }
        }
        
        async function spamAPI() {
            for(let i = 0; i < 10; i++) {
                await testAPI();
                await new Promise(r => setTimeout(r, 100));
            }
        }
        
        async function getStats() {
            const res = await fetch('/api/stats');
            const data = await res.json();
            document.getElementById('stats').innerHTML = 
                '<h3>📊 Rate Limiter Stats</h3><pre>' + 
                JSON.stringify(data, null, 2) + '</pre>';
        }
        
        getStats();
    </script>
</body>
</html>`)
}

func main() {
	// Create rate limiter: 10 requests per minute, bucket size 10
	limiter := NewRateLimiter(10, time.Minute, 10)
	server := NewServer(limiter)

	// Wrap with rate limiting middleware
	handler := limiter.Middleware(server)

	addr := ":8080"
	fmt.Println("🚦 Go Rate Limiter")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("⚙️  Configuration:")
	fmt.Println("   Rate: 10 requests/minute")
	fmt.Println("   Bucket Size: 10 tokens")
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET /api/test   - Test endpoint (rate limited)")
	fmt.Println("   GET /api/stats  - View statistics")
	fmt.Println("   GET /api/health - Health check")
	fmt.Println()
	fmt.Println("🖥️  Demo: http://localhost:8080")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, handler))
}
