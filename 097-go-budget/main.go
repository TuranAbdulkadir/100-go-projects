package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Expense struct{ ID int; Desc string; Amount float64; Category string; Date time.Time }
type Budget struct { expenses []Expense; id int; mu sync.RWMutex }

func (b *Budget) Add(desc string, amount float64, cat string) Expense {
	b.mu.Lock(); defer b.mu.Unlock(); b.id++
	e := Expense{ID: b.id, Desc: desc, Amount: amount, Category: cat, Date: time.Now()}
	b.expenses = append(b.expenses, e); return e
}
func (b *Budget) Total() float64 { b.mu.RLock(); defer b.mu.RUnlock(); t := 0.0; for _, e := range b.expenses { t += e.Amount }; return t }
func (b *Budget) GetAll() []Expense { b.mu.RLock(); defer b.mu.RUnlock(); return b.expenses }

func main() {
	budget := &Budget{}
	budget.Add("Coffee", 5.50, "Food"); budget.Add("Bus", 2.00, "Transport")
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Budget</title><style>body{font-family:Arial;background:#1a1a2e;color:#eee;padding:40px}input,select{padding:10px;margin:5px;border:none;border-radius:8px;background:#0f3460;color:#fff}button{padding:10px 20px;border:none;border-radius:8px;background:#e74c3c;color:#fff;cursor:pointer}.expense{background:#16213e;padding:10px;margin:5px 0;border-radius:8px}.total{font-size:30px;color:#2ecc71}</style></head><body><h1>💰 Budget Tracker</h1><div class="total">Total: $<span id="total">0</span></div><input id="desc" placeholder="Description"><input id="amt" type="number" placeholder="Amount"><select id="cat"><option>Food</option><option>Transport</option><option>Entertainment</option><option>Other</option></select><button onclick="add()">Add Expense</button><div id="expenses"></div><script>async function load(){const r=await(await fetch('/api/expenses')).json();document.getElementById('expenses').innerHTML=(r.expenses||[]).map(e=>'<div class="expense">'+e.Desc+' - $'+e.Amount+' ('+e.Category+')</div>').join('');document.getElementById('total').textContent=r.total.toFixed(2)}async function add(){await fetch('/api/expenses?desc='+document.getElementById('desc').value+'&amount='+document.getElementById('amt').value+'&cat='+document.getElementById('cat').value,{method:'POST'});load()}load()</script></body></html>`)
	})
	http.HandleFunc("/api/expenses", func(w http.ResponseWriter, r *http.Request) {
		if r.Method=="POST"{var a float64;fmt.Sscanf(r.URL.Query().Get("amount"),"%f",&a);budget.Add(r.URL.Query().Get("desc"),a,r.URL.Query().Get("cat"))}
		json.NewEncoder(w).Encode(map[string]interface{}{"expenses":budget.GetAll(),"total":budget.Total()})
	})
	fmt.Println("💰 Budget on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
