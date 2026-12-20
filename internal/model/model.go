package model

type Category struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Color     string `json:"color"`
	CreatedAt string `json:"created_at"`
}

type Transaction struct {
	ID         int64  `json:"id"`
	Title      string `json:"title"`
	Type       string `json:"type"`
	Amount     int64  `json:"amount"`
	CategoryID int64  `json:"category_id"`
	Category   string `json:"category"`
	Note       string `json:"note"`
	Date       string `json:"date"`
	CreatedAt  string `json:"created_at"`
}

type Summary struct {
	Balance int64 `json:"balance"`
	Income  int64 `json:"income"`
	Expense int64 `json:"expense"`
	Count   int   `json:"count"`
}
