package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Tile struct{ Type string; Walkable bool }
type TileMap struct {
	Width, Height int
	Tiles         [][]Tile
	mu            sync.RWMutex
}

func NewTileMap(w, h int) *TileMap {
	tm := &TileMap{Width: w, Height: h, Tiles: make([][]Tile, h)}
	for y := 0; y < h; y++ {
		tm.Tiles[y] = make([]Tile, w)
		for x := 0; x < w; x++ { tm.Tiles[y][x] = Tile{Type: "grass", Walkable: true} }
	}
	return tm
}

func (tm *TileMap) SetTile(x, y int, tileType string) {
	tm.mu.Lock(); defer tm.mu.Unlock()
	if y >= 0 && y < tm.Height && x >= 0 && x < tm.Width {
		walkable := tileType != "water" && tileType != "wall"
		tm.Tiles[y][x] = Tile{Type: tileType, Walkable: walkable}
	}
}

func main() {
	tm := NewTileMap(20, 15)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>TileMap</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}.tile{width:25px;height:25px;display:inline-block;cursor:pointer}.grass{background:#27ae60}.water{background:#3498db}.sand{background:#f1c40f}.wall{background:#7f8c8d}button{padding:10px;margin:5px;border:none;border-radius:5px;cursor:pointer}</style></head><body><h1>🗺️ Tile Map Editor</h1><button onclick="brush='grass'" style="background:#27ae60">Grass</button><button onclick="brush='water'" style="background:#3498db">Water</button><button onclick="brush='sand'" style="background:#f1c40f">Sand</button><button onclick="brush='wall'" style="background:#7f8c8d">Wall</button><div id="map"></div><script>let brush='grass';async function load(){const r=await(await fetch('/api/map')).json();document.getElementById('map').innerHTML=r.tiles.map((row,y)=>row.map((t,x)=>'<div class="tile '+t.Type+'" onclick="paint('+x+','+y+')"></div>').join('')+'<br>').join('')}async function paint(x,y){await fetch('/api/tile?x='+x+'&y='+y+'&type='+brush,{method:'POST'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/map", func(w http.ResponseWriter, r *http.Request) {
		tm.mu.RLock(); defer tm.mu.RUnlock()
		json.NewEncoder(w).Encode(map[string]interface{}{"width": tm.Width, "height": tm.Height, "tiles": tm.Tiles})
	})
	http.HandleFunc("/api/tile", func(w http.ResponseWriter, r *http.Request) {
		var x, y int; fmt.Sscanf(r.URL.Query().Get("x"), "%d", &x); fmt.Sscanf(r.URL.Query().Get("y"), "%d", &y)
		tm.SetTile(x, y, r.URL.Query().Get("type"))
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	fmt.Println("🗺️ TileMap on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
