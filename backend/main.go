package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"sweet-delivery-shop/internal/db"
	"sweet-delivery-shop/internal/handlers"
	"sweet-delivery-shop/internal/middleware"
)

func main() {
	dataDir := envOr("DATA_DIR", "data")
	dbPath := filepath.Join(dataDir, "shop.db")
	staticDir := envOr("STATIC_DIR", "../frontend")

	conn, err := db.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	authH := &handlers.AuthHandler{DB: conn}
	prodH := &handlers.ProductHandler{DB: conn}
	cartH := &handlers.CartHandler{DB: conn}
	balH := &handlers.BalanceHandler{DB: conn}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/auth/register", authH.Register)
	mux.HandleFunc("POST /api/auth/login", authH.Login)
	mux.HandleFunc("POST /api/auth/logout", authH.Logout)
	mux.HandleFunc("GET /api/auth/me", authH.Me)

	mux.HandleFunc("GET /api/products", prodH.List)
	mux.Handle("POST /api/products", middleware.RequireAdmin(http.HandlerFunc(prodH.Create)))
	mux.Handle("PUT /api/products/{id}", middleware.RequireAdmin(http.HandlerFunc(prodH.Update)))
	mux.Handle("DELETE /api/products/{id}", middleware.RequireAdmin(http.HandlerFunc(prodH.Delete)))

	mux.Handle("GET /api/cart", middleware.RequireAuth(http.HandlerFunc(cartH.Get)))
	mux.Handle("POST /api/cart", middleware.RequireAuth(http.HandlerFunc(cartH.Add)))
	mux.Handle("DELETE /api/cart/{productId}", middleware.RequireAuth(http.HandlerFunc(cartH.Remove)))

	mux.Handle("POST /api/balance/topup", middleware.RequireAuth(http.HandlerFunc(balH.Topup)))
	mux.Handle("POST /api/checkout", middleware.RequireAuth(http.HandlerFunc(balH.Checkout)))

	fs := http.FileServer(http.Dir(staticDir))
	mux.Handle("GET /{$}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
	}))
	mux.Handle("/", fs)

	addr := envOr("ADDR", ":8080")
	handler := cors(middleware.WithUser(conn, mux))
	log.Printf("Sweet Delivery Shop: http://localhost%s", addr)
	log.Printf("БД: %s | Статика: %s", dbPath, staticDir)
	log.Fatal(http.ListenAndServe(addr, handler))
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", r.Header.Get("Origin"))
		if origin := r.Header.Get("Origin"); origin == "" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
