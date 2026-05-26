package handlers

import (
	"database/sql"
	"net/http"

	"sweet-delivery-shop/internal/middleware"
)

type BalanceHandler struct {
	DB *sql.DB
}

type topupReq struct {
	Amount float64 `json:"amount"`
}

func (h *BalanceHandler) Topup(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFromContext(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "требуется вход"})
		return
	}
	var req topupReq
	if err := readJSON(r, &req); err != nil || req.Amount <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "сумма должна быть больше 0"})
		return
	}
	_, err := h.DB.Exec(`UPDATE users SET balance = balance + ? WHERE id = ?`, req.Amount, u.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	fresh := loadUserByID(h.DB, u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"balance": fresh.Balance, "added": req.Amount})
}

func (h *BalanceHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFromContext(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "требуется вход"})
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	defer tx.Rollback()

	var balance float64
	err = tx.QueryRow(`SELECT balance FROM users WHERE id = ?`, u.ID).Scan(&balance)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}

	rows, err := tx.Query(`
SELECT c.product_id, p.price, c.quantity, p.stock, p.name
FROM cart_items c JOIN products p ON p.id = c.product_id WHERE c.user_id = ?
`, u.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}

	type line struct {
		pid      int64
		price    float64
		qty      int
		stock    int
		name     string
	}
	var lines []line
	var total float64
	for rows.Next() {
		var l line
		if err := rows.Scan(&l.pid, &l.price, &l.qty, &l.stock, &l.name); err != nil {
			continue
		}
		if l.qty > l.stock {
			rows.Close()
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "недостаточно на складе: " + l.name})
			return
		}
		total += l.price * float64(l.qty)
		lines = append(lines, l)
	}
	rows.Close()

	if len(lines) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "корзина пуста"})
		return
	}
	if balance < total {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "недостаточно средств на балансе"})
		return
	}

	for _, l := range lines {
		res, err := tx.Exec(`UPDATE products SET stock = stock - ? WHERE id = ? AND stock >= ?`, l.qty, l.pid, l.qty)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "недостаточно на складе"})
			return
		}
	}

	_, err = tx.Exec(`UPDATE users SET balance = balance - ? WHERE id = ?`, total, u.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	_, err = tx.Exec(`DELETE FROM cart_items WHERE user_id = ?`, u.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}

	fresh := loadUserByID(h.DB, u.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"spent":    total,
		"balance":  fresh.Balance,
		"message":  "заказ оформлен",
	})
}
