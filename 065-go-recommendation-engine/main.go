package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// Item represents a recommendable item
type Item struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Category    string            `json:"category"`
	Tags        []string          `json:"tags"`
	Features    map[string]float64 `json:"features"`
	Popularity  float64           `json:"popularity"`
	AvgRating   float64           `json:"avg_rating"`
	RatingCount int               `json:"rating_count"`
}

// User represents a user
type User struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Preferences map[string]float64 `json:"preferences"` // category -> weight
	History     []string           `json:"history"`     // item IDs
}

// Rating represents a user rating
type Rating struct {
	UserID    string    `json:"user_id"`
	ItemID    string    `json:"item_id"`
	Score     float64   `json:"score"` // 1-5
	Timestamp time.Time `json:"timestamp"`
}

// Recommendation represents a recommendation
type Recommendation struct {
	ItemID     string  `json:"item_id"`
	ItemName   string  `json:"item_name"`
	Score      float64 `json:"score"`
	Reason     string  `json:"reason"`
}

// RecommendationEngine provides recommendations
type RecommendationEngine struct {
	items    map[string]*Item
	users    map[string]*User
	ratings  []*Rating
	mu       sync.RWMutex
	itemID   int
	userID   int
}

// NewRecommendationEngine creates a new engine
func NewRecommendationEngine() *RecommendationEngine {
	re := &RecommendationEngine{
		items:   make(map[string]*Item),
		users:   make(map[string]*User),
		ratings: []*Rating{},
	}

	// Initialize with sample data
	re.initSampleData()

	return re
}

// initSampleData creates sample items and users
func (re *RecommendationEngine) initSampleData() {
	// Add sample items
	categories := []string{"Electronics", "Books", "Clothing", "Home", "Sports"}
	tags := []string{"new", "bestseller", "sale", "premium", "eco-friendly"}

	for i := 0; i < 20; i++ {
		re.itemID++
		item := &Item{
			ID:       fmt.Sprintf("item_%d", re.itemID),
			Name:     fmt.Sprintf("Product %d", re.itemID),
			Category: categories[i%len(categories)],
			Tags:     []string{tags[rand.Intn(len(tags))], tags[rand.Intn(len(tags))]},
			Features: map[string]float64{
				"price":   float64(rand.Intn(100) + 10),
				"quality": rand.Float64(),
			},
			Popularity:  rand.Float64(),
			AvgRating:   3.0 + rand.Float64()*2,
			RatingCount: rand.Intn(100) + 10,
		}
		re.items[item.ID] = item
	}

	// Add sample users
	for i := 0; i < 5; i++ {
		re.userID++
		prefs := make(map[string]float64)
		for _, cat := range categories {
			prefs[cat] = rand.Float64()
		}

		user := &User{
			ID:          fmt.Sprintf("user_%d", re.userID),
			Name:        fmt.Sprintf("User %d", re.userID),
			Preferences: prefs,
			History:     []string{},
		}
		re.users[user.ID] = user

		// Add some ratings
		for j := 0; j < 5; j++ {
			itemID := fmt.Sprintf("item_%d", rand.Intn(20)+1)
			re.ratings = append(re.ratings, &Rating{
				UserID:    user.ID,
				ItemID:    itemID,
				Score:     float64(rand.Intn(5) + 1),
				Timestamp: time.Now(),
			})
		}
	}
}

// AddItem adds a new item
func (re *RecommendationEngine) AddItem(name, category string, tags []string) *Item {
	re.mu.Lock()
	defer re.mu.Unlock()

	re.itemID++

	item := &Item{
		ID:          fmt.Sprintf("item_%d", re.itemID),
		Name:        name,
		Category:    category,
		Tags:        tags,
		Features:    make(map[string]float64),
		Popularity:  0,
		AvgRating:   0,
		RatingCount: 0,
	}

	re.items[item.ID] = item
	return item
}

// AddUser adds a new user
func (re *RecommendationEngine) AddUser(name string) *User {
	re.mu.Lock()
	defer re.mu.Unlock()

	re.userID++

	user := &User{
		ID:          fmt.Sprintf("user_%d", re.userID),
		Name:        name,
		Preferences: make(map[string]float64),
		History:     []string{},
	}

	re.users[user.ID] = user
	return user
}

// Rate adds or updates a rating
func (re *RecommendationEngine) Rate(userID, itemID string, score float64) error {
	re.mu.Lock()
	defer re.mu.Unlock()

	if _, ok := re.users[userID]; !ok {
		return fmt.Errorf("user not found")
	}

	item, ok := re.items[itemID]
	if !ok {
		return fmt.Errorf("item not found")
	}

	// Update item rating
	totalScore := item.AvgRating * float64(item.RatingCount)
	item.RatingCount++
	item.AvgRating = (totalScore + score) / float64(item.RatingCount)

	// Add rating
	re.ratings = append(re.ratings, &Rating{
		UserID:    userID,
		ItemID:    itemID,
		Score:     score,
		Timestamp: time.Now(),
	})

	// Update user preferences
	user := re.users[userID]
	if score >= 4 {
		user.Preferences[item.Category] += 0.1
	}
	user.History = append(user.History, itemID)

	return nil
}

// GetRecommendations returns personalized recommendations
func (re *RecommendationEngine) GetRecommendations(userID string, limit int) ([]*Recommendation, error) {
	re.mu.RLock()
	defer re.mu.RUnlock()

	user, ok := re.users[userID]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}

	// Score all items
	type scoredItem struct {
		item   *Item
		score  float64
		reason string
	}

	scored := []scoredItem{}

	for _, item := range re.items {
		// Skip items in history
		inHistory := false
		for _, h := range user.History {
			if h == item.ID {
				inHistory = true
				break
			}
		}
		if inHistory {
			continue
		}

		// Calculate score
		score := 0.0
		reason := ""

		// Category preference
		if pref, ok := user.Preferences[item.Category]; ok && pref > 0.5 {
			score += pref * 2
			reason = "Based on your preferences"
		}

		// Rating score
		if item.AvgRating > 4 {
			score += item.AvgRating / 2
			if reason == "" {
				reason = "Highly rated"
			}
		}

		// Popularity score
		score += item.Popularity

		// Collaborative filtering (simple)
		for _, rating := range re.ratings {
			if rating.ItemID == item.ID && rating.Score >= 4 {
				// Check if similar user (same category preferences)
				otherUser := re.users[rating.UserID]
				if otherUser != nil && rating.UserID != userID {
					similarity := re.cosineSimilarity(user.Preferences, otherUser.Preferences)
					if similarity > 0.5 {
						score += similarity
						if reason == "" {
							reason = "Users like you also liked this"
						}
					}
				}
			}
		}

		if score > 0 {
			scored = append(scored, scoredItem{item: item, score: score, reason: reason})
		}
	}

	// Sort by score
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	// Return top items
	if limit > len(scored) {
		limit = len(scored)
	}

	recommendations := make([]*Recommendation, limit)
	for i := 0; i < limit; i++ {
		recommendations[i] = &Recommendation{
			ItemID:   scored[i].item.ID,
			ItemName: scored[i].item.Name,
			Score:    math.Round(scored[i].score*100) / 100,
			Reason:   scored[i].reason,
		}
	}

	return recommendations, nil
}

// GetSimilarItems returns similar items
func (re *RecommendationEngine) GetSimilarItems(itemID string, limit int) ([]*Recommendation, error) {
	re.mu.RLock()
	defer re.mu.RUnlock()

	target, ok := re.items[itemID]
	if !ok {
		return nil, fmt.Errorf("item not found")
	}

	type scoredItem struct {
		item  *Item
		score float64
	}

	scored := []scoredItem{}

	for _, item := range re.items {
		if item.ID == itemID {
			continue
		}

		score := 0.0

		// Same category
		if item.Category == target.Category {
			score += 2
		}

		// Shared tags
		for _, t1 := range target.Tags {
			for _, t2 := range item.Tags {
				if t1 == t2 {
					score += 1
				}
			}
		}

		// Feature similarity
		score += re.cosineSimilarity(target.Features, item.Features)

		if score > 0 {
			scored = append(scored, scoredItem{item: item, score: score})
		}
	}

	// Sort by score
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	if limit > len(scored) {
		limit = len(scored)
	}

	recommendations := make([]*Recommendation, limit)
	for i := 0; i < limit; i++ {
		recommendations[i] = &Recommendation{
			ItemID:   scored[i].item.ID,
			ItemName: scored[i].item.Name,
			Score:    scored[i].score,
			Reason:   "Similar to " + target.Name,
		}
	}

	return recommendations, nil
}

// cosineSimilarity calculates cosine similarity between two feature maps
func (re *RecommendationEngine) cosineSimilarity(a, b map[string]float64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}

	dotProduct := 0.0
	normA := 0.0
	normB := 0.0

	for key, valA := range a {
		if valB, ok := b[key]; ok {
			dotProduct += valA * valB
		}
		normA += valA * valA
	}

	for _, valB := range b {
		normB += valB * valB
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// GetPopularItems returns popular items
func (re *RecommendationEngine) GetPopularItems(limit int) []*Item {
	re.mu.RLock()
	defer re.mu.RUnlock()

	items := make([]*Item, 0, len(re.items))
	for _, item := range re.items {
		items = append(items, item)
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Popularity > items[j].Popularity
	})

	if limit > len(items) {
		limit = len(items)
	}

	return items[:limit]
}

// Server handles HTTP requests
type Server struct {
	engine *RecommendationEngine
}

func NewServer(engine *RecommendationEngine) *Server {
	return &Server{engine: engine}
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
	case path == "/api/items" && r.Method == "GET":
		s.handleGetItems(w, r)
	case path == "/api/users" && r.Method == "GET":
		s.handleGetUsers(w, r)
	case path == "/api/rate" && r.Method == "POST":
		s.handleRate(w, r)
	case path == "/api/recommend" && r.Method == "GET":
		s.handleRecommend(w, r)
	case path == "/api/similar" && r.Method == "GET":
		s.handleSimilar(w, r)
	case path == "/api/popular" && r.Method == "GET":
		s.handlePopular(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleGetItems(w http.ResponseWriter, r *http.Request) {
	s.engine.mu.RLock()
	defer s.engine.mu.RUnlock()

	items := make([]*Item, 0)
	for _, item := range s.engine.items {
		items = append(items, item)
	}
	json.NewEncoder(w).Encode(items)
}

func (s *Server) handleGetUsers(w http.ResponseWriter, r *http.Request) {
	s.engine.mu.RLock()
	defer s.engine.mu.RUnlock()

	users := make([]*User, 0)
	for _, user := range s.engine.users {
		users = append(users, user)
	}
	json.NewEncoder(w).Encode(users)
}

func (s *Server) handleRate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		UserID string  `json:"user_id"`
		ItemID string  `json:"item_id"`
		Score  float64 `json:"score"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if err := s.engine.Rate(input.UserID, input.ItemID, input.Score); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Rated"})
}

func (s *Server) handleRecommend(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	recs, err := s.engine.GetRecommendations(userID, 10)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(recs)
}

func (s *Server) handleSimilar(w http.ResponseWriter, r *http.Request) {
	itemID := r.URL.Query().Get("item_id")
	recs, err := s.engine.GetSimilarItems(itemID, 5)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(recs)
}

func (s *Server) handlePopular(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.engine.GetPopularItems(10))
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Recommendation Engine</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#e91e63}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#e91e63;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.item{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0;display:flex;justify-content:space-between}
.stars{color:#f39c12}
.rec{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0}
.rec-score{color:#e91e63;font-weight:bold}
</style>
</head>
<body>
<h1>🎯 Go Recommendation Engine</h1>
<div class="card">
<h3>👤 Get Recommendations</h3>
<select id="userSelect"></select>
<button onclick="getRecommendations()">Get Recommendations</button>
</div>
<div class="card">
<h3>📦 Recommendations</h3>
<div id="recommendations"></div>
</div>
<div class="card">
<h3>🔥 Popular Items</h3>
<div id="popular"></div>
</div>
<script>
async function loadData(){
    const users=await(await fetch('/api/users')).json();
    document.getElementById('userSelect').innerHTML=(users||[]).map(u=>'<option value="'+u.id+'">'+u.name+'</option>').join('');
    const popular=await(await fetch('/api/popular')).json();
    document.getElementById('popular').innerHTML=(popular||[]).slice(0,5).map(i=>
        '<div class="item"><span>'+i.name+' ('+i.category+')</span><span class="stars">★'+i.avg_rating.toFixed(1)+'</span></div>'
    ).join('');
}
async function getRecommendations(){
    const userId=document.getElementById('userSelect').value;
    const recs=await(await fetch('/api/recommend?user_id='+userId)).json();
    document.getElementById('recommendations').innerHTML=(recs||[]).map(r=>
        '<div class="rec"><strong>'+r.item_name+'</strong> <span class="rec-score">'+r.score+'</span><br><small>'+r.reason+'</small></div>'
    ).join('')||'<p>No recommendations</p>';
}
loadData();
</script>
</body>
</html>`)
}

func main() {
	engine := NewRecommendationEngine()
	server := NewServer(engine)

	addr := ":8080"
	fmt.Println("🎯 Go Recommendation Engine")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET  /api/items         - List items")
	fmt.Println("   GET  /api/users         - List users")
	fmt.Println("   POST /api/rate          - Rate item")
	fmt.Println("   GET  /api/recommend     - Get recommendations")
	fmt.Println("   GET  /api/similar       - Similar items")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
