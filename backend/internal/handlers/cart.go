package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"sweet-delivery-shop/internal/middleware"
)

type CartHandler struct {
	DB *sql.DB
}

type CartItem struct {
	ProductID   int64   `json:"product_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"image_url"`
	Quantity    int     `json:"quantity"`
	LineTotal   float64 `json:"line_total"`
}

type cartAddReq struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

func (h *CartHandler) Get(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFromContext(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "требуется вход"})
		return
	}
	items, total, err := h.loadCart(u.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

func (h *CartHandler) Add(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFromContext(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "требуется вход"})
		return
	}
	var req cartAddReq
	if err := readJSON(r, &req); err != nil || req.ProductID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверные данные"})
		return
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	var stock int
	err := h.DB.QueryRow(`SELECT stock FROM products WHERE id = ?`, req.ProductID).Scan(&stock)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "товар не найден"})
		return
	}
	_, err = h.DB.Exec(`
INSERT INTO cart_items (user_id, product_id, quantity) VALUES (?, ?, ?)
ON CONFLICT(user_id, product_id) DO UPDATE SET quantity = quantity + excluded.quantity
`, u.ID, req.ProductID, req.Quantity)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	items, total, _ := h.loadCart(u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

func (h *CartHandler) Remove(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFromContext(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "требуется вход"})
		return
	}
	pid, err := strconv.ParseInt(r.PathValue("productId"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный id"})
		return
	}
	_, _ = h.DB.Exec(`DELETE FROM cart_items WHERE user_id = ? AND product_id = ?`, u.ID, pid)
	items, total, _ := h.loadCart(u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

func (h *CartHandler) loadCart(userID int64) ([]CartItem, float64, error) {
	rows, err := h.DB.Query(`
SELECT c.product_id, p.name, p.description, p.price, p.image_url, c.quantity
FROM cart_items c
JOIN products p ON p.id = c.product_id
WHERE c.user_id = ?
ORDER BY c.product_id
`, userID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var items []CartItem
	var total float64
	for rows.Next() {
		var it CartItem
		if err := rows.Scan(&it.ProductID, &it.Name, &it.Description, &it.Price, &it.ImageURL, &it.Quantity); err != nil {
			continue
		}
		it.LineTotal = it.Price * float64(it.Quantity)
		total += it.LineTotal
		items = append(items, it)
	}
	if items == nil {
		items = []CartItem{}
	}
	return items, total, nil
}
