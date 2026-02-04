package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Product struct{ ID int; Name string; Price float64; Stock int }
type Cart struct { items map[int]int; mu sync.RWMutex }
type Shop struct { products map[int]*Product; carts map[string]*Cart; id int; mu sync.RWMutex }

func NewShop() *Shop { s := &Shop{products: make(map[int]*Product), carts: make(map[string]*Cart)}; s.AddProduct("Laptop", 999.99, 10); s.AddProduct("Mouse", 29.99, 50); s.AddProduct("Keyboard", 79.99, 30); return s }
func (s *Shop) AddProduct(name string, price float64, stock int) { s.mu.Lock(); defer s.mu.Unlock(); s.id++; s.products[s.id] = &Product{ID: s.id, Name: name, Price: price, Stock: stock} }
func (s *Shop) GetProducts() []*Product { s.mu.RLock(); defer s.mu.RUnlock(); r := []*Product{}; for _, p := range s.products { r = append(r, p) }; return r }
func (s *Shop) AddToCart(cartID string, prodID, qty int) { s.mu.Lock(); defer s.mu.Unlock(); if s.carts[cartID] == nil { s.carts[cartID] = &Cart{items: make(map[int]int)} }; s.carts[cartID].items[prodID] += qty }
func (s *Shop) GetCart(cartID string) map[int]int { s.mu.RLock(); defer s.mu.RUnlock(); if c := s.carts[cartID]; c != nil { return c.items }; return nil }

func main() {
	shop := NewShop()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Shop</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}.product{background:#16213e;padding:15px;margin:10px 0;border-radius:10px;display:inline-block;width:200px;margin-right:10px}button{padding:8px 15px;border:none;border-radius:5px;background:#27ae60;color:#fff;cursor:pointer}.price{color:#2ecc71;font-size:20px}</style></head><body><h1>🛒 E-Commerce</h1><div id="products"></div><h2>Cart</h2><div id="cart"></div><script>async function load(){const p=await(await fetch('/api/products')).json();document.getElementById('products').innerHTML=(p||[]).map(pr=>'<div class="product"><h3>'+pr.Name+'</h3><div class="price">$'+pr.Price+'</div><p>Stock: '+pr.Stock+'</p><button onclick="add('+pr.ID+')">Add to Cart</button></div>').join('');const c=await(await fetch('/api/cart?id=user1')).json();document.getElementById('cart').innerHTML=Object.entries(c||{}).map(([id,qty])=>'Product #'+id+': '+qty+' units').join('<br>')||'Empty'}async function add(id){await fetch('/api/cart?id=user1&product='+id+'&qty=1',{method:'POST'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/products", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(shop.GetProducts()) })
	http.HandleFunc("/api/cart", func(w http.ResponseWriter, r *http.Request) {
		if r.Method=="POST"{var p,q int;fmt.Sscanf(r.URL.Query().Get("product"),"%d",&p);fmt.Sscanf(r.URL.Query().Get("qty"),"%d",&q);shop.AddToCart(r.URL.Query().Get("id"),p,q);json.NewEncoder(w).Encode(map[string]string{"status":"ok"})}else{json.NewEncoder(w).Encode(shop.GetCart(r.URL.Query().Get("id")))}
	})
	fmt.Println("🛒 E-Commerce on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
