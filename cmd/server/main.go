package main

import (
	"crypto/subtle"
	"database/sql"
	"embed"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"keuanganku/internal/handler"
	"keuanganku/internal/repository"

	_ "modernc.org/sqlite"
)

//go:embed web
var webFiles embed.FS

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/keuanganku.db"
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatalf("buat direktori database: %v", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if err := repository.Migrate(db); err != nil {
		log.Fatalf("migrasi database: %v", err)
	}
	if err := repository.SeedCategories(db); err != nil {
		log.Fatalf("seed kategori: %v", err)
	}

	username := os.Getenv("APP_USERNAME")
	password := os.Getenv("APP_PASSWORD")
	production := os.Getenv("APP_ENV") == "production"
	if production && (username == "" || password == "") {
		log.Fatal("APP_USERNAME dan APP_PASSWORD wajib diatur pada production")
	}

	h := handler.New(db, webFiles)
	mux := http.NewServeMux()
	h.Register(mux)

	var app http.Handler = logRequests(mux)
	if username != "" || password != "" {
		app = basicAuth(app, username, password)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":" + port
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           app,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("KeuanganKu berjalan pada %s", addr)
	log.Fatal(server.ListenAndServe())
}

func basicAuth(next http.Handler, username, password string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Health check harus bisa dipanggil platform hosting tanpa kredensial.
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		user, pass, ok := r.BasicAuth()
		userOK := subtle.ConstantTimeCompare([]byte(user), []byte(username)) == 1
		passOK := subtle.ConstantTimeCompare([]byte(pass), []byte(password)) == 1
		if !ok || !userOK || !passOK {
			w.Header().Set("WWW-Authenticate", `Basic realm="KeuanganKu", charset="UTF-8"`)
			http.Error(w, "Autentikasi diperlukan", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
