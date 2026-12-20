package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"keuanganku/internal/model"
)

func Migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		type TEXT NOT NULL CHECK(type IN ('income','expense')),
		color TEXT NOT NULL DEFAULT '#64748b',
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS transactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		type TEXT NOT NULL CHECK(type IN ('income','expense')),
		amount INTEGER NOT NULL CHECK(amount > 0),
		category_id INTEGER NOT NULL,
		note TEXT NOT NULL DEFAULT '',
		date TEXT NOT NULL,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(category_id) REFERENCES categories(id)
	);
	CREATE INDEX IF NOT EXISTS idx_transactions_date ON transactions(date);
	CREATE INDEX IF NOT EXISTS idx_transactions_category ON transactions(category_id);`
	_, err := db.Exec(schema)
	return err
}

func SeedCategories(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM categories`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	items := []model.Category{
		{Name: "Gaji", Type: "income", Color: "#16a34a"},
		{Name: "Penjualan", Type: "income", Color: "#0d9488"},
		{Name: "Bonus", Type: "income", Color: "#65a30d"},
		{Name: "Makanan", Type: "expense", Color: "#f97316"},
		{Name: "Transportasi", Type: "expense", Color: "#3b82f6"},
		{Name: "Tagihan", Type: "expense", Color: "#8b5cf6"},
		{Name: "Belanja", Type: "expense", Color: "#ec4899"},
		{Name: "Lainnya", Type: "expense", Color: "#64748b"},
	}
	for _, c := range items {
		if _, err := db.Exec(`INSERT INTO categories(name,type,color) VALUES(?,?,?)`, c.Name, c.Type, c.Color); err != nil {
			return err
		}
	}
	return nil
}

func Categories(db *sql.DB, kind string) ([]model.Category, error) {
	query := `SELECT id,name,type,color,created_at FROM categories`
	args := []any{}
	if kind == "income" || kind == "expense" {
		query += ` WHERE type=?`
		args = append(args, kind)
	}
	query += ` ORDER BY type,name`
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Category{}
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.Color, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func CreateCategory(db *sql.DB, c model.Category) (int64, error) {
	res, err := db.Exec(`INSERT INTO categories(name,type,color) VALUES(?,?,?)`, c.Name, c.Type, c.Color)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
func UpdateCategory(db *sql.DB, c model.Category) error {
	_, err := db.Exec(`UPDATE categories SET name=?,type=?,color=? WHERE id=?`, c.Name, c.Type, c.Color, c.ID)
	return err
}
func DeleteCategory(db *sql.DB, id int64) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM transactions WHERE category_id=?`, id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return errors.New("kategori masih digunakan transaksi")
	}
	_, err := db.Exec(`DELETE FROM categories WHERE id=?`, id)
	return err
}

func Transactions(db *sql.DB, from, to, kind, search string) ([]model.Transaction, error) {
	q := `SELECT t.id,t.title,t.type,t.amount,t.category_id,c.name,t.note,t.date,t.created_at
	FROM transactions t JOIN categories c ON c.id=t.category_id WHERE 1=1`
	args := []any{}
	if from != "" {
		q += " AND t.date>=?"
		args = append(args, from)
	}
	if to != "" {
		q += " AND t.date<=?"
		args = append(args, to)
	}
	if kind == "income" || kind == "expense" {
		q += " AND t.type=?"
		args = append(args, kind)
	}
	if search != "" {
		q += " AND (LOWER(t.title) LIKE ? OR LOWER(c.name) LIKE ? OR LOWER(t.note) LIKE ?)"
		v := "%" + strings.ToLower(search) + "%"
		args = append(args, v, v, v)
	}
	q += " ORDER BY t.date DESC,t.id DESC"
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Transaction{}
	for rows.Next() {
		var t model.Transaction
		if err := rows.Scan(&t.ID, &t.Title, &t.Type, &t.Amount, &t.CategoryID, &t.Category, &t.Note, &t.Date, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func SaveTransaction(db *sql.DB, t model.Transaction) error {
	if t.Title == "" || t.Amount <= 0 || t.Date == "" || (t.Type != "income" && t.Type != "expense") {
		return errors.New("data transaksi tidak valid")
	}
	var categoryType string
	if err := db.QueryRow(`SELECT type FROM categories WHERE id=?`, t.CategoryID).Scan(&categoryType); err != nil {
		return errors.New("kategori tidak ditemukan")
	}
	if categoryType != t.Type {
		return errors.New("jenis kategori harus sama dengan jenis transaksi")
	}
	if t.ID == 0 {
		_, err := db.Exec(`INSERT INTO transactions(title,type,amount,category_id,note,date) VALUES(?,?,?,?,?,?)`, t.Title, t.Type, t.Amount, t.CategoryID, t.Note, t.Date)
		return err
	}
	_, err := db.Exec(`UPDATE transactions SET title=?,type=?,amount=?,category_id=?,note=?,date=? WHERE id=?`, t.Title, t.Type, t.Amount, t.CategoryID, t.Note, t.Date, t.ID)
	return err
}
func DeleteTransaction(db *sql.DB, id int64) error {
	_, err := db.Exec(`DELETE FROM transactions WHERE id=?`, id)
	return err
}

func GetSummary(db *sql.DB, from, to string) (model.Summary, error) {
	var s model.Summary
	where := " WHERE date>=? AND date<=?"
	if from == "" || to == "" {
		now := time.Now()
		from = now.Format("2006-01") + "-01"
		to = now.Format("2006-01-02")
	}
	if err := db.QueryRow(`SELECT COALESCE(SUM(CASE WHEN type='income' THEN amount ELSE 0 END),0),COALESCE(SUM(CASE WHEN type='expense' THEN amount ELSE 0 END),0),COUNT(*) FROM transactions`+where, from, to).Scan(&s.Income, &s.Expense, &s.Count); err != nil {
		return s, err
	}
	s.Balance = s.Income - s.Expense
	return s, nil
}
func MonthlyTotals(db *sql.DB, year string) ([]map[string]any, error) {
	if len(year) != 4 {
		year = fmt.Sprint(time.Now().Year())
	}
	rows, err := db.Query(`SELECT strftime('%m',date) AS month,COALESCE(SUM(CASE WHEN type='income' THEN amount ELSE 0 END),0),COALESCE(SUM(CASE WHEN type='expense' THEN amount ELSE 0 END),0) FROM transactions WHERE strftime('%Y',date)=? GROUP BY month ORDER BY month`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var m string
		var i, e int64
		if err := rows.Scan(&m, &i, &e); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"month": m, "income": i, "expense": e})
	}
	return out, rows.Err()
}
