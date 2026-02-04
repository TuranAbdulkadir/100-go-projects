package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Document represents a text document
type Document struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// AnalysisResult represents text analysis results
type AnalysisResult struct {
	DocumentID      string             `json:"document_id"`
	WordCount       int                `json:"word_count"`
	CharCount       int                `json:"char_count"`
	SentenceCount   int                `json:"sentence_count"`
	ParagraphCount  int                `json:"paragraph_count"`
	AvgWordLength   float64            `json:"avg_word_length"`
	AvgSentenceLen  float64            `json:"avg_sentence_length"`
	TopWords        []WordFrequency    `json:"top_words"`
	ReadingLevel    string             `json:"reading_level"`
	ReadingTime     int                `json:"reading_time_sec"`
	Sentiment       string             `json:"sentiment"`
	SentimentScore  float64            `json:"sentiment_score"`
	Keywords        []string           `json:"keywords"`
	NGrams          []NGram            `json:"ngrams,omitempty"`
}

// WordFrequency represents word frequency
type WordFrequency struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

// NGram represents an n-gram
type NGram struct {
	Phrase string `json:"phrase"`
	Count  int    `json:"count"`
}

// TextAnalyzer analyzes text
type TextAnalyzer struct {
	documents  map[string]*Document
	analyses   map[string]*AnalysisResult
	stopWords  map[string]bool
	posWords   map[string]bool
	negWords   map[string]bool
	mu         sync.RWMutex
	docID      int
}

// NewTextAnalyzer creates a new text analyzer
func NewTextAnalyzer() *TextAnalyzer {
	ta := &TextAnalyzer{
		documents: make(map[string]*Document),
		analyses:  make(map[string]*AnalysisResult),
		stopWords: make(map[string]bool),
		posWords:  make(map[string]bool),
		negWords:  make(map[string]bool),
	}

	// Initialize stop words
	stops := []string{"the", "a", "an", "is", "are", "was", "were", "be", "been", "being",
		"have", "has", "had", "do", "does", "did", "will", "would", "could", "should",
		"may", "might", "must", "shall", "can", "need", "dare", "ought", "used",
		"to", "of", "in", "for", "on", "with", "at", "by", "from", "as", "into",
		"through", "during", "before", "after", "above", "below", "between", "under",
		"and", "but", "or", "nor", "so", "yet", "both", "either", "neither",
		"not", "only", "own", "same", "than", "too", "very", "just", "also",
		"this", "that", "these", "those", "i", "you", "he", "she", "it", "we", "they"}
	for _, w := range stops {
		ta.stopWords[w] = true
	}

	// Initialize sentiment words
	positive := []string{"good", "great", "excellent", "amazing", "wonderful", "fantastic",
		"love", "happy", "joy", "beautiful", "perfect", "best", "awesome", "brilliant",
		"positive", "success", "successful", "win", "winner", "incredible", "outstanding"}
	for _, w := range positive {
		ta.posWords[w] = true
	}

	negative := []string{"bad", "terrible", "awful", "horrible", "hate", "sad", "angry",
		"poor", "worst", "fail", "failure", "ugly", "negative", "wrong", "problem",
		"issue", "error", "mistake", "difficult", "hard", "disappointing"}
	for _, w := range negative {
		ta.negWords[w] = true
	}

	return ta
}

// AddDocument adds a document for analysis
func (ta *TextAnalyzer) AddDocument(title, content string) *Document {
	ta.mu.Lock()
	defer ta.mu.Unlock()

	ta.docID++

	doc := &Document{
		ID:        fmt.Sprintf("doc_%d", ta.docID),
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}

	ta.documents[doc.ID] = doc
	return doc
}

// Analyze analyzes a document
func (ta *TextAnalyzer) Analyze(docID string) (*AnalysisResult, error) {
	ta.mu.Lock()
	defer ta.mu.Unlock()

	doc, ok := ta.documents[docID]
	if !ok {
		return nil, fmt.Errorf("document not found")
	}

	content := doc.Content

	// Basic counts
	charCount := len(content)
	words := ta.tokenize(content)
	wordCount := len(words)
	sentences := ta.splitSentences(content)
	sentenceCount := len(sentences)
	paragraphs := strings.Split(content, "\n\n")
	paragraphCount := len(paragraphs)

	// Average word length
	totalWordLen := 0
	for _, w := range words {
		totalWordLen += len(w)
	}
	avgWordLen := 0.0
	if wordCount > 0 {
		avgWordLen = float64(totalWordLen) / float64(wordCount)
	}

	// Average sentence length
	avgSentenceLen := 0.0
	if sentenceCount > 0 {
		avgSentenceLen = float64(wordCount) / float64(sentenceCount)
	}

	// Word frequency (excluding stop words)
	wordFreq := make(map[string]int)
	for _, w := range words {
		w = strings.ToLower(w)
		if !ta.stopWords[w] && len(w) > 2 {
			wordFreq[w]++
		}
	}

	topWords := ta.getTopWords(wordFreq, 10)

	// Keywords (top 5 non-stop words)
	keywords := make([]string, 0)
	for i := 0; i < len(topWords) && i < 5; i++ {
		keywords = append(keywords, topWords[i].Word)
	}

	// Reading level (Flesch-Kincaid simplified)
	readingLevel := ta.calculateReadingLevel(avgWordLen, avgSentenceLen)

	// Reading time (assuming 200 WPM)
	readingTime := wordCount * 60 / 200

	// Sentiment analysis
	sentiment, sentimentScore := ta.analyzeSentiment(words)

	// N-grams (bigrams)
	ngrams := ta.extractNGrams(words, 2, 5)

	result := &AnalysisResult{
		DocumentID:     docID,
		WordCount:      wordCount,
		CharCount:      charCount,
		SentenceCount:  sentenceCount,
		ParagraphCount: paragraphCount,
		AvgWordLength:  avgWordLen,
		AvgSentenceLen: avgSentenceLen,
		TopWords:       topWords,
		ReadingLevel:   readingLevel,
		ReadingTime:    readingTime,
		Sentiment:      sentiment,
		SentimentScore: sentimentScore,
		Keywords:       keywords,
		NGrams:         ngrams,
	}

	ta.analyses[docID] = result
	return result, nil
}

// tokenize splits text into words
func (ta *TextAnalyzer) tokenize(text string) []string {
	words := []string{}
	re := regexp.MustCompile(`[a-zA-Z]+`)
	matches := re.FindAllString(text, -1)
	for _, m := range matches {
		if len(m) > 0 {
			words = append(words, m)
		}
	}
	return words
}

// splitSentences splits text into sentences
func (ta *TextAnalyzer) splitSentences(text string) []string {
	re := regexp.MustCompile(`[.!?]+`)
	parts := re.Split(text, -1)
	sentences := []string{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if len(p) > 0 {
			sentences = append(sentences, p)
		}
	}
	return sentences
}

// getTopWords returns top N words by frequency
func (ta *TextAnalyzer) getTopWords(freq map[string]int, n int) []WordFrequency {
	type kv struct {
		Key   string
		Value int
	}

	var sorted []kv
	for k, v := range freq {
		sorted = append(sorted, kv{k, v})
	}

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value > sorted[j].Value
	})

	result := make([]WordFrequency, 0)
	for i := 0; i < len(sorted) && i < n; i++ {
		result = append(result, WordFrequency{Word: sorted[i].Key, Count: sorted[i].Value})
	}

	return result
}

// calculateReadingLevel determines reading difficulty
func (ta *TextAnalyzer) calculateReadingLevel(avgWordLen, avgSentenceLen float64) string {
	// Simplified Flesch-Kincaid
	score := 206.835 - 1.015*avgSentenceLen - 84.6*(avgWordLen/5)

	switch {
	case score >= 90:
		return "Very Easy (5th grade)"
	case score >= 80:
		return "Easy (6th grade)"
	case score >= 70:
		return "Fairly Easy (7th grade)"
	case score >= 60:
		return "Standard (8th-9th grade)"
	case score >= 50:
		return "Fairly Difficult (10th-12th grade)"
	case score >= 30:
		return "Difficult (College)"
	default:
		return "Very Difficult (Graduate)"
	}
}

// analyzeSentiment performs sentiment analysis
func (ta *TextAnalyzer) analyzeSentiment(words []string) (string, float64) {
	posCount := 0
	negCount := 0

	for _, w := range words {
		w = strings.ToLower(w)
		if ta.posWords[w] {
			posCount++
		}
		if ta.negWords[w] {
			negCount++
		}
	}

	total := posCount + negCount
	if total == 0 {
		return "Neutral", 0
	}

	score := float64(posCount-negCount) / float64(total)

	var sentiment string
	switch {
	case score > 0.3:
		sentiment = "Positive"
	case score < -0.3:
		sentiment = "Negative"
	default:
		sentiment = "Neutral"
	}

	return sentiment, score
}

// extractNGrams extracts n-grams from words
func (ta *TextAnalyzer) extractNGrams(words []string, n, limit int) []NGram {
	if len(words) < n {
		return []NGram{}
	}

	ngramFreq := make(map[string]int)
	for i := 0; i <= len(words)-n; i++ {
		ngram := strings.Join(words[i:i+n], " ")
		ngram = strings.ToLower(ngram)
		ngramFreq[ngram]++
	}

	// Sort and get top
	type kv struct {
		Key   string
		Value int
	}

	var sorted []kv
	for k, v := range ngramFreq {
		if v > 1 { // Only include repeated n-grams
			sorted = append(sorted, kv{k, v})
		}
	}

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value > sorted[j].Value
	})

	result := make([]NGram, 0)
	for i := 0; i < len(sorted) && i < limit; i++ {
		result = append(result, NGram{Phrase: sorted[i].Key, Count: sorted[i].Value})
	}

	return result
}

// CompareDocuments calculates similarity between documents
func (ta *TextAnalyzer) CompareDocuments(docID1, docID2 string) (float64, error) {
	ta.mu.RLock()
	defer ta.mu.RUnlock()

	doc1, ok := ta.documents[docID1]
	if !ok {
		return 0, fmt.Errorf("document 1 not found")
	}

	doc2, ok := ta.documents[docID2]
	if !ok {
		return 0, fmt.Errorf("document 2 not found")
	}

	// Calculate Jaccard similarity
	words1 := make(map[string]bool)
	for _, w := range ta.tokenize(doc1.Content) {
		words1[strings.ToLower(w)] = true
	}

	words2 := make(map[string]bool)
	for _, w := range ta.tokenize(doc2.Content) {
		words2[strings.ToLower(w)] = true
	}

	intersection := 0
	for w := range words1 {
		if words2[w] {
			intersection++
		}
	}

	union := len(words1) + len(words2) - intersection
	if union == 0 {
		return 0, nil
	}

	return float64(intersection) / float64(union), nil
}

// Server handles HTTP requests
type Server struct {
	analyzer *TextAnalyzer
}

func NewServer(analyzer *TextAnalyzer) *Server {
	return &Server{analyzer: analyzer}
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
	case path == "/api/documents" && r.Method == "POST":
		s.handleAddDocument(w, r)
	case path == "/api/analyze" && r.Method == "POST":
		s.handleAnalyze(w, r)
	case path == "/api/analyze-text" && r.Method == "POST":
		s.handleAnalyzeText(w, r)
	case path == "/api/compare" && r.Method == "POST":
		s.handleCompare(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleAddDocument(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	json.NewEncoder(w).Encode(s.analyzer.AddDocument(input.Title, input.Content))
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	var input struct {
		DocumentID string `json:"document_id"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	result, err := s.analyzer.Analyze(input.DocumentID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(result)
}

func (s *Server) handleAnalyzeText(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Text string `json:"text"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	doc := s.analyzer.AddDocument("Direct Analysis", input.Text)
	result, _ := s.analyzer.Analyze(doc.ID)
	json.NewEncoder(w).Encode(result)
}

func (s *Server) handleCompare(w http.ResponseWriter, r *http.Request) {
	var input struct {
		DocID1 string `json:"doc_id_1"`
		DocID2 string `json:"doc_id_2"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	similarity, err := s.analyzer.CompareDocuments(input.DocID1, input.DocID2)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]float64{"similarity": similarity})
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Text Analyzer</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#2196f3}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
textarea{width:100%%;height:150px;padding:10px;background:#0f3460;border:none;color:white;border-radius:5px;resize:vertical}
button{padding:10px 20px;background:#2196f3;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px 0}
.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:15px}
.stat{background:#0f3460;padding:15px;border-radius:8px;text-align:center}
.stat h3{margin:0;font-size:24px;color:#2196f3}
.keyword{display:inline-block;background:#2196f3;padding:5px 10px;border-radius:15px;margin:3px;font-size:12px}
.positive{color:#4caf50}.negative{color:#f44336}.neutral{color:#9e9e9e}
</style>
</head>
<body>
<h1>📝 Go Text Analyzer</h1>
<div class="card">
<h3>Enter Text to Analyze</h3>
<textarea id="text" placeholder="Paste your text here..."></textarea>
<button onclick="analyze()">Analyze</button>
</div>
<div id="results" style="display:none">
<div class="stats" id="stats"></div>
<div class="card">
<h3>📊 Details</h3>
<p><strong>Reading Level:</strong> <span id="reading"></span></p>
<p><strong>Sentiment:</strong> <span id="sentiment"></span></p>
<p><strong>Keywords:</strong> <span id="keywords"></span></p>
<p><strong>Top Words:</strong></p>
<div id="topwords"></div>
</div>
</div>
<script>
async function analyze(){
    const text=document.getElementById('text').value;
    const res=await(await fetch('/api/analyze-text',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({text})})).json();
    document.getElementById('results').style.display='block';
    document.getElementById('stats').innerHTML=
        '<div class="stat"><h3>'+res.word_count+'</h3>Words</div>'+
        '<div class="stat"><h3>'+res.sentence_count+'</h3>Sentences</div>'+
        '<div class="stat"><h3>'+res.reading_time_sec+'s</h3>Read Time</div>'+
        '<div class="stat"><h3>'+res.avg_word_length.toFixed(1)+'</h3>Avg Word Len</div>';
    document.getElementById('reading').textContent=res.reading_level;
    document.getElementById('sentiment').innerHTML='<span class="'+(res.sentiment.toLowerCase())+'">'+res.sentiment+' ('+res.sentiment_score.toFixed(2)+')</span>';
    document.getElementById('keywords').innerHTML=(res.keywords||[]).map(k=>'<span class="keyword">'+k+'</span>').join('');
    document.getElementById('topwords').innerHTML=(res.top_words||[]).map(w=>'<span class="keyword">'+w.word+' ('+w.count+')</span>').join('');
}
</script>
</body>
</html>`)
}

func main() {
	analyzer := NewTextAnalyzer()
	server := NewServer(analyzer)

	// Suppress unused import warning
	_ = unicode.IsLetter

	addr := ":8080"
	fmt.Println("📝 Go Text Analyzer")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   POST /api/documents    - Add document")
	fmt.Println("   POST /api/analyze      - Analyze doc")
	fmt.Println("   POST /api/analyze-text - Analyze text")
	fmt.Println("   POST /api/compare      - Compare docs")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
