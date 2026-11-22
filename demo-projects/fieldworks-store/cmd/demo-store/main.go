package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed web
var webFiles embed.FS

type Product struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Category    string `json:"category"`
	ImageURL    string `json:"image_url"`
	Stock       int    `json:"stock"`
}

type cacheEntry struct {
	value     []byte
	expiresAt time.Time
}

type App struct {
	db        *sql.DB
	startedAt time.Time
	mu        sync.RWMutex
	cache     map[string]cacheEntry
}

func main() {
	if component := envOr("COMPONENT", ""); component != "" {
		serveComponent(component)
		return
	}
	dbPath := envOr("DATABASE_PATH", "./data/store.sqlite")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	app := &App{db: db, startedAt: time.Now(), cache: make(map[string]cacheEntry)}
	if err := app.migrate(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", app.health)
	mux.HandleFunc("/api/status", app.health)
	mux.HandleFunc("/api/products", app.products)
	mux.HandleFunc("/api/checkout", app.checkout)
	mux.HandleFunc("/crash", app.crash)
	web, _ := fs.Sub(webFiles, "web")
	mux.Handle("/", http.FileServer(http.FS(web)))

	addr := envOr("APP_ADDR", ":8081")
	log.Printf("Fieldworks Store listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, withSecurityHeaders(mux)))
}

func (a *App) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS products (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	description TEXT NOT NULL,
	price_cents INTEGER NOT NULL,
	category TEXT NOT NULL,
	image_url TEXT NOT NULL,
	stock INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS orders (
	id TEXT PRIMARY KEY,
	email TEXT NOT NULL,
	total_cents INTEGER NOT NULL,
	status TEXT NOT NULL,
	created_at DATETIME NOT NULL
);
CREATE TABLE IF NOT EXISTS order_items (
	order_id TEXT NOT NULL,
	product_id TEXT NOT NULL,
	quantity INTEGER NOT NULL,
	unit_price_cents INTEGER NOT NULL,
	FOREIGN KEY(order_id) REFERENCES orders(id)
);`
	if _, err := a.db.Exec(schema); err != nil {
		return err
	}
	seed := []Product{
		{"steel-bottle", "Steel Trail Bottle", "Double-wall insulated steel bottle.", 3400, "Drinkware", "https://images.unsplash.com/photo-1602143407151-7111542de6e8?auto=format&fit=crop&w=900&q=85", 24},
		{"trail-pack", "Transit Daypack", "Recycled nylon daypack for work and weekends.", 6800, "Bags", "https://images.unsplash.com/photo-1553062407-98eeb64c6a62?auto=format&fit=crop&w=900&q=85", 18},
		{"camp-mug", "Field Camp Mug", "Lightweight double-wall camp mug.", 2200, "Drinkware", "https://images.unsplash.com/photo-1514228742587-6b1558fcca3d?auto=format&fit=crop&w=900&q=85", 31},
		{"field-cap", "Washed Field Cap", "Six-panel organic cotton cap.", 2900, "Apparel", "https://images.unsplash.com/photo-1521369909029-2afed882baee?auto=format&fit=crop&w=900&q=85", 42},
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO products(id,name,description,price_cents,category,image_url,stock) VALUES(?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, p := range seed {
		if _, err := stmt.Exec(p.ID, p.Name, p.Description, p.Price, p.Category, p.ImageURL, p.Stock); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (a *App) health(w http.ResponseWriter, r *http.Request) {
	var products int
	_ = a.db.QueryRow("SELECT COUNT(*) FROM products").Scan(&products)
	var orders int
	_ = a.db.QueryRow("SELECT COUNT(*) FROM orders").Scan(&orders)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "healthy",
		"database":       "connected",
		"cache":          "active",
		"uptime_seconds": int64(time.Since(a.startedAt).Seconds()),
		"products":       products,
		"orders":         orders,
	})
}

func (a *App) products(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if value, ok := a.readCache("products"); ok {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "private, max-age=30")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(value)
		return
	}
	rows, err := a.db.Query(`SELECT id,name,description,price_cents,category,image_url,stock FROM products ORDER BY name`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "database unavailable"})
		return
	}
	defer rows.Close()
	items := make([]Product, 0)
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Category, &p.ImageURL, &p.Stock); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "invalid product record"})
			return
		}
		items = append(items, p)
	}
	payload, _ := json.Marshal(map[string]any{"status": "healthy", "products": items})
	a.writeCache("products", payload, 30*time.Second)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, max-age=30")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func (a *App) checkout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var req struct {
		Email string `json:"email"`
		Items []struct {
			ID  string `json:"id"`
			Qty int    `json:"qty"`
		} `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Items) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid checkout"})
		return
	}
	tx, err := a.db.Begin()
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database unavailable"})
		return
	}
	var total int64
	type line struct {
		id    string
		qty   int
		price int64
	}
	lines := make([]line, 0, len(req.Items))
	for _, item := range req.Items {
		if item.Qty < 1 {
			item.Qty = 1
		}
		var price int64
		var stock int
		if err := tx.QueryRow(`SELECT price_cents,stock FROM products WHERE id=?`, item.ID).Scan(&price, &stock); err != nil {
			_ = tx.Rollback()
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown product"})
			return
		}
		if stock < item.Qty {
			_ = tx.Rollback()
			writeJSON(w, http.StatusConflict, map[string]string{"error": "insufficient stock"})
			return
		}
		total += price * int64(item.Qty)
		lines = append(lines, line{item.ID, item.Qty, price})
	}
	for _, item := range lines {
		if _, err := tx.Exec(`UPDATE products SET stock=stock-? WHERE id=?`, item.qty, item.id); err != nil {
			_ = tx.Rollback()
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not update inventory"})
			return
		}
	}
	id := fmt.Sprintf("FW-%06d", time.Now().UnixNano()%1000000)
	if _, err := tx.Exec(`INSERT INTO orders(id,email,total_cents,status,created_at) VALUES(?,?,?,?,?)`, id, req.Email, total, "confirmed", time.Now().UTC()); err != nil {
		_ = tx.Rollback()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not create order"})
		return
	}
	for _, item := range lines {
		if _, err := tx.Exec(`INSERT INTO order_items(order_id,product_id,quantity,unit_price_cents) VALUES(?,?,?,?)`, id, item.id, item.qty, item.price); err != nil {
			_ = tx.Rollback()
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not record order"})
			return
		}
	}
	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not commit order"})
		return
	}
	a.mu.Lock()
	delete(a.cache, "products")
	a.mu.Unlock()
	writeJSON(w, http.StatusCreated, map[string]any{"order_id": id, "status": "confirmed", "total_cents": total})
}

func (a *App) crash(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = w.Write([]byte("service unavailable"))
	go func() {
		time.Sleep(150 * time.Millisecond)
		os.Exit(1)
	}()
}

func serveComponent(component string) {
	startedAt := time.Now()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":         "healthy",
			"component":      component,
			"uptime_seconds": int64(time.Since(startedAt).Seconds()),
		})
	})
	mux.HandleFunc("/crash", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("component unavailable"))
		go func() {
			time.Sleep(150 * time.Millisecond)
			os.Exit(1)
		}()
	})
	if component == "frontend" {
		web, err := fs.Sub(webFiles, "web")
		if err == nil {
			mux.Handle("/", http.FileServer(http.FS(web)))
		} else {
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "frontend assets unavailable"})
			})
		}
		addr := envOr("APP_ADDR", ":8081")
		log.Printf("Fieldworks frontend listening on %s", addr)
		log.Fatal(http.ListenAndServe(addr, withSecurityHeaders(mux)))
		return
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"component": component, "status": "healthy"})
	})

	addr := envOr("APP_ADDR", ":8081")
	log.Printf("Fieldworks component %s listening on %s", component, addr)
	log.Fatal(http.ListenAndServe(addr, withSecurityHeaders(mux)))
}

func (a *App) readCache(key string) ([]byte, bool) {
	a.mu.RLock()
	entry, ok := a.cache[key]
	a.mu.RUnlock()
	return entry.value, ok && time.Now().Before(entry.expiresAt)
}

func (a *App) writeCache(key string, value []byte, ttl time.Duration) {
	a.mu.Lock()
	a.cache[key] = cacheEntry{value: append([]byte(nil), value...), expiresAt: time.Now().Add(ttl)}
	a.mu.Unlock()
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy",
			"attribution-reporting=(), browsing-topics=(), join-ad-interest-group=(), "+
				"run-ad-auction=(), private-aggregation=(), interest-cohort=()")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
