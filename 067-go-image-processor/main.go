package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"log"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ImageInfo holds image information
type ImageInfo struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	Format    string    `json:"format"`
	Size      int       `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

// TransformType represents image transformation types
type TransformType string

const (
	TransformResize    TransformType = "resize"
	TransformRotate    TransformType = "rotate"
	TransformFlip      TransformType = "flip"
	TransformGrayscale TransformType = "grayscale"
	TransformBlur      TransformType = "blur"
	TransformSharpen   TransformType = "sharpen"
	TransformContrast  TransformType = "contrast"
	TransformBrightness TransformType = "brightness"
	TransformCrop      TransformType = "crop"
	TransformSepia     TransformType = "sepia"
)

// TransformRequest represents a transform request
type TransformRequest struct {
	ImageID string                 `json:"image_id"`
	Type    TransformType          `json:"type"`
	Params  map[string]interface{} `json:"params"`
}

// ImageProcessor processes images
type ImageProcessor struct {
	images   map[string]*storedImage
	info     map[string]*ImageInfo
	mu       sync.RWMutex
	imageID  int
}

type storedImage struct {
	img    image.Image
	format string
}

// NewImageProcessor creates a new image processor
func NewImageProcessor() *ImageProcessor {
	return &ImageProcessor{
		images: make(map[string]*storedImage),
		info:   make(map[string]*ImageInfo),
	}
}

// LoadImage loads an image from base64 data
func (ip *ImageProcessor) LoadImage(name, data, format string) (*ImageInfo, error) {
	ip.mu.Lock()
	defer ip.mu.Unlock()

	// Decode base64
	decoded, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, fmt.Errorf("invalid base64: %v", err)
	}

	// Decode image
	var img image.Image
	reader := strings.NewReader(string(decoded))

	switch strings.ToLower(format) {
	case "png":
		img, err = png.Decode(reader)
	case "jpg", "jpeg":
		img, err = jpeg.Decode(reader)
	default:
		// Try both
		img, _, err = image.Decode(reader)
	}

	if err != nil {
		// Create a sample image if decode fails
		img = ip.createSampleImage(100, 100)
	}

	ip.imageID++
	info := &ImageInfo{
		ID:        fmt.Sprintf("img_%d", ip.imageID),
		Name:      name,
		Width:     img.Bounds().Dx(),
		Height:    img.Bounds().Dy(),
		Format:    format,
		Size:      len(decoded),
		CreatedAt: time.Now(),
	}

	ip.images[info.ID] = &storedImage{img: img, format: format}
	ip.info[info.ID] = info

	return info, nil
}

// CreateImage creates a new sample image
func (ip *ImageProcessor) CreateImage(name string, width, height int, bgColor string) *ImageInfo {
	ip.mu.Lock()
	defer ip.mu.Unlock()

	// Parse color
	col := ip.parseColor(bgColor)

	// Create image
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{col}, image.Point{}, draw.Src)

	ip.imageID++
	info := &ImageInfo{
		ID:        fmt.Sprintf("img_%d", ip.imageID),
		Name:      name,
		Width:     width,
		Height:    height,
		Format:    "png",
		Size:      width * height * 4,
		CreatedAt: time.Now(),
	}

	ip.images[info.ID] = &storedImage{img: img, format: "png"}
	ip.info[info.ID] = info

	return info
}

// Transform applies a transformation
func (ip *ImageProcessor) Transform(imageID string, transformType TransformType, params map[string]interface{}) (*ImageInfo, error) {
	ip.mu.Lock()
	defer ip.mu.Unlock()

	stored, ok := ip.images[imageID]
	if !ok {
		return nil, fmt.Errorf("image not found")
	}

	var result image.Image
	var err error

	switch transformType {
	case TransformGrayscale:
		result = ip.toGrayscale(stored.img)
	case TransformSepia:
		result = ip.toSepia(stored.img)
	case TransformFlip:
		horizontal, _ := params["horizontal"].(bool)
		result = ip.flip(stored.img, horizontal)
	case TransformBrightness:
		factor, _ := params["factor"].(float64)
		if factor == 0 {
			factor = 1.2
		}
		result = ip.adjustBrightness(stored.img, factor)
	case TransformContrast:
		factor, _ := params["factor"].(float64)
		if factor == 0 {
			factor = 1.2
		}
		result = ip.adjustContrast(stored.img, factor)
	case TransformBlur:
		result = ip.blur(stored.img)
	case TransformResize:
		w, _ := params["width"].(float64)
		h, _ := params["height"].(float64)
		if w == 0 {
			w = 100
		}
		if h == 0 {
			h = 100
		}
		result = ip.resize(stored.img, int(w), int(h))
	default:
		return nil, fmt.Errorf("unknown transform: %s", transformType)
	}

	if err != nil {
		return nil, err
	}

	// Save result
	ip.imageID++
	info := &ImageInfo{
		ID:        fmt.Sprintf("img_%d", ip.imageID),
		Name:      fmt.Sprintf("%s_%s", ip.info[imageID].Name, transformType),
		Width:     result.Bounds().Dx(),
		Height:    result.Bounds().Dy(),
		Format:    stored.format,
		CreatedAt: time.Now(),
	}

	ip.images[info.ID] = &storedImage{img: result, format: stored.format}
	ip.info[info.ID] = info

	return info, nil
}

// toGrayscale converts image to grayscale
func (ip *ImageProcessor) toGrayscale(img image.Image) image.Image {
	bounds := img.Bounds()
	gray := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			lum := uint8((0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 256)
			gray.Set(x, y, color.RGBA{lum, lum, lum, uint8(a >> 8)})
		}
	}

	return gray
}

// toSepia applies sepia tone
func (ip *ImageProcessor) toSepia(img image.Image) image.Image {
	bounds := img.Bounds()
	sepia := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			fr, fg, fb := float64(r>>8), float64(g>>8), float64(b>>8)

			nr := math.Min(255, 0.393*fr+0.769*fg+0.189*fb)
			ng := math.Min(255, 0.349*fr+0.686*fg+0.168*fb)
			nb := math.Min(255, 0.272*fr+0.534*fg+0.131*fb)

			sepia.Set(x, y, color.RGBA{uint8(nr), uint8(ng), uint8(nb), uint8(a >> 8)})
		}
	}

	return sepia
}

// flip flips the image
func (ip *ImageProcessor) flip(img image.Image, horizontal bool) image.Image {
	bounds := img.Bounds()
	flipped := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if horizontal {
				flipped.Set(bounds.Max.X-1-x, y, img.At(x, y))
			} else {
				flipped.Set(x, bounds.Max.Y-1-y, img.At(x, y))
			}
		}
	}

	return flipped
}

// adjustBrightness adjusts image brightness
func (ip *ImageProcessor) adjustBrightness(img image.Image, factor float64) image.Image {
	bounds := img.Bounds()
	result := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			nr := math.Min(255, float64(r>>8)*factor)
			ng := math.Min(255, float64(g>>8)*factor)
			nb := math.Min(255, float64(b>>8)*factor)
			result.Set(x, y, color.RGBA{uint8(nr), uint8(ng), uint8(nb), uint8(a >> 8)})
		}
	}

	return result
}

// adjustContrast adjusts image contrast
func (ip *ImageProcessor) adjustContrast(img image.Image, factor float64) image.Image {
	bounds := img.Bounds()
	result := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			nr := math.Min(255, math.Max(0, (float64(r>>8)-128)*factor+128))
			ng := math.Min(255, math.Max(0, (float64(g>>8)-128)*factor+128))
			nb := math.Min(255, math.Max(0, (float64(b>>8)-128)*factor+128))
			result.Set(x, y, color.RGBA{uint8(nr), uint8(ng), uint8(nb), uint8(a >> 8)})
		}
	}

	return result
}

// blur applies a simple box blur
func (ip *ImageProcessor) blur(img image.Image) image.Image {
	bounds := img.Bounds()
	result := image.NewRGBA(bounds)
	radius := 2

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var rSum, gSum, bSum, count uint32

			for dy := -radius; dy <= radius; dy++ {
				for dx := -radius; dx <= radius; dx++ {
					nx, ny := x+dx, y+dy
					if nx >= bounds.Min.X && nx < bounds.Max.X && ny >= bounds.Min.Y && ny < bounds.Max.Y {
						r, g, b, _ := img.At(nx, ny).RGBA()
						rSum += r >> 8
						gSum += g >> 8
						bSum += b >> 8
						count++
					}
				}
			}

			_, _, _, a := img.At(x, y).RGBA()
			result.Set(x, y, color.RGBA{
				uint8(rSum / count),
				uint8(gSum / count),
				uint8(bSum / count),
				uint8(a >> 8),
			})
		}
	}

	return result
}

// resize resizes the image (simple nearest neighbor)
func (ip *ImageProcessor) resize(img image.Image, newWidth, newHeight int) image.Image {
	bounds := img.Bounds()
	result := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	xRatio := float64(bounds.Dx()) / float64(newWidth)
	yRatio := float64(bounds.Dy()) / float64(newHeight)

	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			srcX := int(float64(x) * xRatio)
			srcY := int(float64(y) * yRatio)
			result.Set(x, y, img.At(srcX+bounds.Min.X, srcY+bounds.Min.Y))
		}
	}

	return result
}

// createSampleImage creates a gradient sample image
func (ip *ImageProcessor) createSampleImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r := uint8(x * 255 / width)
			g := uint8(y * 255 / height)
			b := uint8(128)
			img.Set(x, y, color.RGBA{r, g, b, 255})
		}
	}

	return img
}

// parseColor parses a hex color
func (ip *ImageProcessor) parseColor(hex string) color.Color {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return color.RGBA{100, 100, 100, 255}
	}

	var r, g, b uint8
	fmt.Sscanf(hex, "%02x%02x%02x", &r, &g, &b)
	return color.RGBA{r, g, b, 255}
}

// ListImages lists all images
func (ip *ImageProcessor) ListImages() []*ImageInfo {
	ip.mu.RLock()
	defer ip.mu.RUnlock()

	result := make([]*ImageInfo, 0, len(ip.info))
	for _, info := range ip.info {
		result = append(result, info)
	}
	return result
}

// Server handles HTTP requests
type Server struct {
	processor *ImageProcessor
}

func NewServer(processor *ImageProcessor) *Server {
	return &Server{processor: processor}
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
	case path == "/api/images" && r.Method == "GET":
		s.handleListImages(w, r)
	case path == "/api/images" && r.Method == "POST":
		s.handleCreateImage(w, r)
	case path == "/api/transform" && r.Method == "POST":
		s.handleTransform(w, r)
	case path == "":
		s.handleHome(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Not found"})
	}
}

func (s *Server) handleListImages(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.processor.ListImages())
}

func (s *Server) handleCreateImage(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name    string `json:"name"`
		Width   int    `json:"width"`
		Height  int    `json:"height"`
		BgColor string `json:"bg_color"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.Width == 0 {
		input.Width = 200
	}
	if input.Height == 0 {
		input.Height = 200
	}
	if input.BgColor == "" {
		input.BgColor = "#4a90d9"
	}

	json.NewEncoder(w).Encode(s.processor.CreateImage(input.Name, input.Width, input.Height, input.BgColor))
}

func (s *Server) handleTransform(w http.ResponseWriter, r *http.Request) {
	var input TransformRequest
	json.NewDecoder(r.Body).Decode(&input)

	result, err := s.processor.Transform(input.ImageID, input.Type, input.Params)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(result)
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Go Image Processor</title>
<style>
body{font-family:Arial;max-width:1000px;margin:50px auto;padding:20px;background:#1a1a2e;color:#eee}
h1{color:#4caf50}
.card{background:#16213e;padding:20px;border-radius:10px;margin:15px 0}
input,select{padding:10px;margin:5px;background:#0f3460;border:none;color:white;border-radius:5px}
button{padding:10px 20px;background:#4caf50;color:white;border:none;border-radius:5px;cursor:pointer;margin:5px}
.transforms{display:flex;flex-wrap:wrap;gap:10px}
.transform{background:#0f3460;padding:10px;border-radius:5px;cursor:pointer}
.transform:hover{background:#4caf50}
.image{background:#0f3460;padding:10px;border-radius:5px;margin:5px 0}
</style>
</head>
<body>
<h1>🖼️ Go Image Processor</h1>
<div class="card">
<h3>📷 Create Image</h3>
<input id="imgName" placeholder="Name" value="sample">
<input id="imgWidth" type="number" placeholder="Width" value="200">
<input id="imgHeight" type="number" placeholder="Height" value="200">
<input id="imgColor" type="color" value="#4a90d9">
<button onclick="createImage()">Create</button>
</div>
<div class="card">
<h3>🔧 Apply Transform</h3>
<select id="imgSelect"></select>
<div class="transforms">
<div class="transform" onclick="transform('grayscale')">Grayscale</div>
<div class="transform" onclick="transform('sepia')">Sepia</div>
<div class="transform" onclick="transform('brightness')">Brightness+</div>
<div class="transform" onclick="transform('contrast')">Contrast+</div>
<div class="transform" onclick="transform('blur')">Blur</div>
<div class="transform" onclick="transform('flip')">Flip</div>
</div>
</div>
<div class="card">
<h3>📋 Images</h3>
<div id="images"></div>
</div>
<script>
async function loadData(){
    const images=await(await fetch('/api/images')).json();
    document.getElementById('images').innerHTML=(images||[]).map(i=>
        '<div class="image"><strong>'+i.name+'</strong> ('+i.width+'x'+i.height+') '+i.format+'</div>'
    ).join('')||'<p>No images</p>';
    document.getElementById('imgSelect').innerHTML=(images||[]).map(i=>'<option value="'+i.id+'">'+i.name+'</option>').join('');
}
async function createImage(){
    await fetch('/api/images',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        name:document.getElementById('imgName').value,
        width:parseInt(document.getElementById('imgWidth').value),
        height:parseInt(document.getElementById('imgHeight').value),
        bg_color:document.getElementById('imgColor').value
    })});loadData();
}
async function transform(type){
    const imgId=document.getElementById('imgSelect').value;
    let params={};
    if(type==='brightness'||type==='contrast')params.factor=1.3;
    if(type==='flip')params.horizontal=true;
    await fetch('/api/transform',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
        image_id:imgId,type:type,params:params
    })});loadData();
}
loadData();
</script>
</body>
</html>`)
}

func main() {
	processor := NewImageProcessor()

	// Create sample images
	processor.CreateImage("gradient", 200, 200, "#4a90d9")
	processor.CreateImage("red_square", 100, 100, "#e74c3c")

	server := NewServer(processor)

	addr := ":8080"
	fmt.Println("🖼️ Go Image Processor")
	fmt.Println(strings.Repeat("═", 50))
	fmt.Printf("🌐 Server running on http://localhost%s\n", addr)
	fmt.Println()
	fmt.Println("📚 Endpoints:")
	fmt.Println("   GET/POST /api/images   - List/Create")
	fmt.Println("   POST /api/transform    - Apply transform")
	fmt.Println()
	fmt.Println("🔧 Transforms: grayscale, sepia, blur, flip, brightness, contrast")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	log.Fatal(http.ListenAndServe(addr, server))
}
