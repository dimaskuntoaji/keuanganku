package handler

import (
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"keuanganku/internal/model"
	"keuanganku/internal/repository"
)

type Handler struct {
	db     *sql.DB
	assets embed.FS
}

func New(db *sql.DB, assets embed.FS) *Handler { return &Handler{db: db, assets: assets} }
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", h.index)
	mux.HandleFunc("/api/summary", h.summary)
	mux.HandleFunc("/api/transactions", h.transactions)
	mux.HandleFunc("/api/transactions/", h.transactionByID)
	mux.HandleFunc("/api/categories", h.categories)
	mux.HandleFunc("/api/categories/", h.categoryByID)
	mux.HandleFunc("/api/report/monthly", h.monthly)
}
func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	// Layani index.html, CSS, JavaScript, dan aset statis lainnya.
	// FileServer otomatis menyajikan index.html untuk path "/".
	sub, err := fs.Sub(h.assets, "web")
	if err != nil {
		http.Error(w, "asset error", http.StatusInternalServerError)
		return
	}
	http.FileServer(http.FS(sub)).ServeHTTP(w, r)
}
func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, msg string) {
	jsonOut(w, status, map[string]string{"error": msg})
}
func decode(r *http.Request, v any) error {
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}
func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	s, err := repository.GetSummary(h.db, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	jsonOut(w, 200, s)
}
func (h *Handler) transactions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := repository.Transactions(h.db, r.URL.Query().Get("from"), r.URL.Query().Get("to"), r.URL.Query().Get("type"), r.URL.Query().Get("q"))
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		jsonOut(w, 200, items)
	case http.MethodPost:
		var t model.Transaction
		if err := decode(r, &t); err != nil {
			fail(w, 400, "JSON tidak valid")
			return
		}
		if err := repository.SaveTransaction(h.db, t); err != nil {
			fail(w, 400, err.Error())
			return
		}
		jsonOut(w, 201, map[string]string{"message": "Transaksi berhasil disimpan"})
	default:
		w.Header().Set("Allow", "GET, POST")
		fail(w, 405, "method tidak diizinkan")
	}
}
func (h *Handler) transactionByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/transactions/"), 10, 64)
	if err != nil || id <= 0 {
		fail(w, 400, "ID tidak valid")
		return
	}
	switch r.Method {
	case http.MethodPut:
		var t model.Transaction
		if err := decode(r, &t); err != nil {
			fail(w, 400, "JSON tidak valid")
			return
		}
		t.ID = id
		if err := repository.SaveTransaction(h.db, t); err != nil {
			fail(w, 400, err.Error())
			return
		}
		jsonOut(w, 200, map[string]string{"message": "Transaksi diperbarui"})
	case http.MethodDelete:
		if err := repository.DeleteTransaction(h.db, id); err != nil {
			fail(w, 500, err.Error())
			return
		}
		jsonOut(w, 200, map[string]string{"message": "Transaksi dihapus"})
	default:
		w.Header().Set("Allow", "PUT, DELETE")
		fail(w, 405, "method tidak diizinkan")
	}
}
func (h *Handler) categories(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := repository.Categories(h.db, r.URL.Query().Get("type"))
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		jsonOut(w, 200, items)
	case http.MethodPost:
		var c model.Category
		if err := decode(r, &c); err != nil {
			fail(w, 400, "JSON tidak valid")
			return
		}
		c.Name = strings.TrimSpace(c.Name)
		if c.Name == "" || (c.Type != "income" && c.Type != "expense") {
			fail(w, 400, "Nama dan jenis kategori wajib diisi")
			return
		}
		id, err := repository.CreateCategory(h.db, c)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		jsonOut(w, 201, map[string]any{"id": id})
	default:
		fail(w, 405, "method tidak diizinkan")
	}
}
func (h *Handler) categoryByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/categories/"), 10, 64)
	if err != nil || id <= 0 {
		fail(w, 400, "ID tidak valid")
		return
	}
	switch r.Method {
	case http.MethodPut:
		var c model.Category
		if err := decode(r, &c); err != nil {
			fail(w, 400, "JSON tidak valid")
			return
		}
		c.ID = id
		if c.Name == "" || (c.Type != "income" && c.Type != "expense") {
			fail(w, 400, "Data kategori tidak valid")
			return
		}
		if err := repository.UpdateCategory(h.db, c); err != nil {
			fail(w, 400, err.Error())
			return
		}
		jsonOut(w, 200, map[string]string{"message": "Kategori diperbarui"})
	case http.MethodDelete:
		if err := repository.DeleteCategory(h.db, id); err != nil {
			fail(w, 400, err.Error())
			return
		}
		jsonOut(w, 200, map[string]string{"message": "Kategori dihapus"})
	default:
		fail(w, 405, "method tidak diizinkan")
	}
}
func (h *Handler) monthly(w http.ResponseWriter, r *http.Request) {
	year := r.URL.Query().Get("year")
	if year == "" {
		year = fmt.Sprint(time.Now().Year())
	}
	data, err := repository.MonthlyTotals(h.db, year)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	jsonOut(w, 200, data)
}
