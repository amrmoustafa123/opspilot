package main

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

var ordersProcessed atomic.Uint64
var customers sync.Map

type Product struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Category    string `json:"category"`
	Image       string `json:"image"`
	ImageURL    string `json:"image_url"`
}

var products = []Product{
	{ID: "steel-bottle", Name: "Field Steel Bottle", Description: "24 oz insulated steel bottle", Price: 3400, Category: "Drinkware", Image: "bottle", ImageURL: "https://images.unsplash.com/photo-1602143407151-7111542de6e8?auto=format&fit=crop&w=900&q=85"},
	{ID: "trail-pack", Name: "Trail Daypack", Description: "18 L recycled nylon daypack", Price: 6800, Category: "Bags", Image: "pack", ImageURL: "https://images.unsplash.com/photo-1553062407-98eeb64c6a62?auto=format&fit=crop&w=900&q=85"},
	{ID: "camp-mug", Name: "Camp Mug", Description: "Double-wall enamel camp mug", Price: 2200, Category: "Drinkware", Image: "mug", ImageURL: "https://images.unsplash.com/photo-1514228742587-6b1558fcca3d?auto=format&fit=crop&w=900&q=85"},
	{ID: "field-cap", Name: "Field Cap", Description: "Organic cotton six-panel cap", Price: 2900, Category: "Apparel", Image: "cap", ImageURL: "https://images.unsplash.com/photo-1521369909029-2afed882baee?auto=format&fit=crop&w=900&q=85"},
}

func main() {
	hostname, _ := os.Hostname()
	startTime := time.Now()
	humanName := humanPodName(hostname)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/store" {
			http.NotFound(w, r)
			return
		}
		ordersProcessed.Add(0)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `
<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Fieldworks Supply — NovaStore</title><style>
:root{--ink:#17221e;--green:#1d4d3a;--cream:#f5f2ea;--line:#d8d8d0}*{box-sizing:border-box}body{margin:0;font-family:Arial,sans-serif;color:var(--ink);background:var(--cream)}header{height:72px;background:white;border-bottom:1px solid var(--line);display:flex;align-items:center}.wrap{max-width:1160px;margin:auto;padding:0 24px;width:100%%}.nav{display:flex;align-items:center;justify-content:space-between}.brand{font-family:Georgia,serif;font-size:24px;font-weight:bold}.brand span{color:var(--green)}.nav a{color:var(--ink);text-decoration:none;margin-left:20px;font-size:14px}.cart{background:var(--ink);color:white!important;border-radius:20px;padding:8px 14px}.hero{display:grid;grid-template-columns:1.1fr .9fr;min-height:270px}.hero-text{padding:52px 24px 52px 0}.hero h1{font-family:Georgia,serif;font-size:52px;line-height:1;margin:0 0 18px}.hero p{max-width:520px;line-height:1.7;color:#536159}.hero-art{background:#dce1d5;border-radius:4px;margin:24px 0;overflow:hidden}.hero-art img{width:100%%;height:100%%;object-fit:cover}.section-title{display:flex;justify-content:space-between;align-items:end;margin:24px 0 14px}.section-title h2{font-family:Georgia,serif;font-size:28px;margin:0}.grid{display:grid;grid-template-columns:repeat(4,1fr);gap:16px}.card{background:white;border:1px solid var(--line)}.product-art{height:190px;background:#e8e6de;overflow:hidden}.product-art img{width:100%%;height:100%%;object-fit:cover;display:block}.card-body{padding:14px}.card h3{margin:0 0 5px;font-size:15px}.card p{margin:0 0 12px;color:#6a746f;font-size:13px}.price-row{display:flex;justify-content:space-between;align-items:center}.price{font-weight:bold}.card button{border:1px solid var(--ink);background:white;padding:8px 10px;cursor:pointer}.cart-drawer{position:fixed;right:0;top:0;width:min(420px,100%%);height:100%%;background:white;z-index:20;transform:translateX(100%%);transition:.25s;box-shadow:-12px 0 30px #0002}.cart-drawer.open{transform:translateX(0)}.cart-head,.cart-foot{padding:18px 24px;border-bottom:1px solid var(--line)}.cart-head{display:flex;justify-content:space-between}.cart-body{padding:24px;height:calc(100%% - 180px);overflow:auto}.line{display:flex;justify-content:space-between;padding:12px 0;border-bottom:1px solid var(--line);align-items:center;gap:12px}.cart-item{display:flex;align-items:center;gap:10px;flex:1}.cart-thumb{width:58px;height:58px;border-radius:4px;object-fit:cover;background:#eee}.qty{display:flex;align-items:center;gap:8px;margin-top:6px}.qty button{width:26px;height:26px;border:1px solid var(--line);background:white;cursor:pointer}.remove{border:0!important;background:none!important;color:#7a3329;font-size:12px}.checkout{width:100%%;border:0;background:var(--green);color:white;padding:14px;font-weight:bold;cursor:pointer}.status{font-size:12px;color:#6a746f;margin-top:18px}.modal{position:fixed;inset:0;background:#17221ecc;z-index:30;display:none;align-items:center;justify-content:center}.modal.open{display:flex}.receipt{background:white;max-width:430px;width:calc(100%% - 32px);padding:32px;text-align:center}.receipt h2{font-family:Georgia,serif}.receipt code{display:block;background:#f1f1eb;padding:12px;margin:16px 0}.story{margin:32px 0;border-top:1px solid var(--line);padding:28px 0;display:grid;grid-template-columns:1fr 1fr;gap:28px}.story h2{font-family:Georgia,serif;font-size:30px}@media(max-width:800px){.hero{grid-template-columns:1fr}.hero-art{display:none}.grid{grid-template-columns:repeat(2,1fr)}.hero h1{font-size:42px}.story{grid-template-columns:1fr}}
</style></head><body><header><div class="wrap nav"><div class="brand">Fieldworks <span>Supply</span></div><nav><a href="#shop">Shop</a><a href="#story">Our story</a><a class="cart" href="#" onclick="openCart();return false">Bag · <b id="cartCount">0</b></a></nav></div></header>
<main class="wrap"><section class="hero"><div class="hero-text"><p>FALL / WINTER 2026</p><h1>Built for the<br>long way around.</h1><p>Purposeful goods for trail, commute, and everyday carrying. Small-batch essentials designed to age well.</p></div><div class="hero-art"><img src="https://images.unsplash.com/photo-1500530855697-b586d89ba3ee?auto=format&fit=crop&w=1200&q=85" alt="Outdoor landscape"></div></section>
<section id="shop"><div class="section-title"><h2>Field essentials</h2><span id="serverStatus">Live inventory</span></div><div class="grid" id="productGrid"></div></section></main>
<section class="wrap story" id="story"><div><p>OUR STORY</p><h2>Good tools make room for better journeys.</h2></div><div><p>Fieldworks Supply began with a simple goal: fewer, better objects for life outside and the everyday commute. Our catalog is intentionally small, durable, and easy to repair.</p><p>This storefront is NovaStore, a live Kubernetes demonstration app. Every checkout runs through the deployed container, and a resilience drill can fail the service while the control plane recovers it.</p></div></section>
<aside class="cart-drawer" id="cart"><div class="cart-head"><strong>Your bag</strong><button onclick="closeCart()" style="border:0;background:none;font-size:20px">×</button></div><div class="cart-body" id="cartBody"></div><div class="cart-foot"><div class="line"><strong>Total</strong><strong id="cartTotal">$0.00</strong></div><button class="checkout" onclick="checkout()">Complete secure checkout</button><div class="status">Order data is processed by NovaStore · <span id="podName">%s</span></div></div></aside>
<div class="modal" id="receipt"><div class="receipt"><div style="font-size:42px;color:#1d4d3a">✓</div><h2>Order confirmed</h2><p>Your demo order has been accepted and recorded.</p><code id="orderNumber"></code><button class="checkout" onclick="closeReceipt()">Continue shopping</button></div></div>
<script>
let cart=JSON.parse(localStorage.getItem('fieldworks-bag')||'[]');
function saveBag(){localStorage.setItem('fieldworks-bag',JSON.stringify(cart))}
async function load(){const r=await fetch('./api/products');const d=await r.json();document.getElementById('serverStatus').textContent=d.status+' · '+d.human_name;document.getElementById('podName').textContent=d.human_name;document.getElementById('productGrid').innerHTML=d.products.map(p=>'<article class="card" data-product="'+p.id+'"><div class="product-art"><img src="'+p.image_url+'" alt="'+p.name+'"></div><div class="card-body"><h3>'+p.name+'</h3><p>'+p.description+'</p><div class="price-row"><span class="price">$'+(p.price/100).toFixed(2)+'</span><button type="button" data-add="'+p.id+'">Add to bag</button></div></div></article>').join('');window.novaProducts=d.products;document.querySelectorAll('[data-add]').forEach(b=>b.addEventListener('click',()=>{const p=window.novaProducts.find(x=>x.id===b.dataset.add);if(p)add(p)}))}
function add(p){const x=cart.find(i=>i.id===p.id);x?x.qty++:cart.push({id:p.id,name:p.name,price:p.price,image_url:p.image_url,qty:1});saveBag();render();openCart()}
function changeQty(id,delta){const x=cart.find(i=>i.id===id);if(!x)return;x.qty+=delta;if(x.qty<=0)cart=cart.filter(i=>i.id!==id);saveBag();render()}
function removeItem(id){cart=cart.filter(i=>i.id!==id);saveBag();render()}
function render(){document.getElementById('cartCount').textContent=cart.reduce((n,p)=>n+p.qty,0);document.getElementById('cartBody').innerHTML=cart.length?cart.map(p=>'<div class="line"><div class="cart-item"><img class="cart-thumb" src="'+(p.image_url||'')+'" alt="'+p.name+'"><div><strong>'+p.name+'</strong><div class="qty"><button onclick="changeQty(\''+p.id+'\',-1)">−</button><span>'+p.qty+'</span><button onclick="changeQty(\''+p.id+'\',1)">+</button><button class="remove" onclick="removeItem(\''+p.id+'\')">Remove</button></div></div></div><strong>$'+(p.price*p.qty/100).toFixed(2)+'</strong></div>').join(''):'<p style="color:#6a746f">Your bag is empty.</p>';document.getElementById('cartTotal').textContent='$'+(cart.reduce((n,p)=>n+p.price*p.qty,0)/100).toFixed(2)}
function openCart(){document.getElementById('cart').classList.add('open')}function closeCart(){document.getElementById('cart').classList.remove('open')}
async function checkout(){if(!cart.length)return openCart();try{const r=await fetch('./api/checkout',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({items:cart,email:'guest@fieldworks.demo'})});if(!r.ok)throw Error('Checkout unavailable');const d=await r.json();document.getElementById('orderNumber').textContent=d.order_id;document.getElementById('receipt').classList.add('open');cart=[];saveBag();render()}catch(e){alert('NovaStore is unavailable while the outage is being remediated. Please retry shortly.')}}
function closeReceipt(){document.getElementById('receipt').classList.remove('open');closeCart()}load().finally(render);
</script></body></html>`, humanName)
	})

	http.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		hostname, _ := os.Hostname()
		writeJSON(w, map[string]any{"status": "Healthy", "hostname": hostname, "human_name": humanName, "uptime_seconds": int64(time.Since(startTime).Seconds()), "orders": ordersProcessed.Load()})
	})

	http.HandleFunc("/api/products", func(w http.ResponseWriter, r *http.Request) {
		hostname, _ := os.Hostname()
		writeJSON(w, map[string]any{"status": "Healthy", "hostname": hostname, "human_name": humanName, "products": products})
	})

	http.HandleFunc("/api/checkout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Items []struct {
				ID    string `json:"id"`
				Name  string `json:"name"`
				Price int64  `json:"price"`
				Qty   int    `json:"qty"`
			} `json:"items"`
			Email string `json:"email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Items) == 0 {
			http.Error(w, "Invalid checkout", http.StatusBadRequest)
			return
		}
		var total int64
		for _, item := range req.Items {
			if item.Qty < 1 {
				item.Qty = 1
			}
			total += item.Price * int64(item.Qty)
		}
		orderID := fmt.Sprintf("FW-%06d", ordersProcessed.Add(1))
		customers.Store(orderID, req.Email)
		writeJSON(w, map[string]any{"order_id": orderID, "status": "confirmed", "total_cents": total})
	})

	// Real crash endpoint: terminates the container process immediately
	http.HandleFunc("/crash", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("CRITICAL: Simulated memory corruption / fatal panic on %s! Exiting process...", hostname)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("FATAL: Container process crashed (exit code 1)"))
		go func() {
			time.Sleep(150 * time.Millisecond)
			os.Exit(1)
		}()
	})

	log.Printf("NovaStore worker %s listening on :8081", hostname)
	log.Fatal(http.ListenAndServe(":8081", nil))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	_ = json.NewEncoder(w).Encode(value)
}

func humanPodName(hostname string) string {
	adjectives := []string{"Amber", "Autumn", "Cedar", "Copper", "Golden", "Mossy", "North", "River", "Silver", "Willow"}
	nouns := []string{"Badger", "Falcon", "Fox", "Harbor", "Heron", "Lantern", "Oak", "Pine", "Robin", "Trail"}
	h := fnv.New32a()
	_, _ = h.Write([]byte(hostname))
	n := h.Sum32()
	return adjectives[n%uint32(len(adjectives))] + " " + nouns[(n>>8)%uint32(len(nouns))]
}
