package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
)

type ProductHandler struct {
	DB *sql.DB
}

type Product struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"image_url"`
	Stock       int     `json:"stock"`
}

type productReq struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"image_url"`
	Stock       int     `json:"stock"`
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`SELECT id, name, description, price, image_url, stock FROM products ORDER BY id`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	defer rows.Close()
	var list []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.Stock); err != nil {
			continue
		}
		list = append(list, p)
	}
	if list == nil {
		list = []Product{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"products": list})
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req productReq
	if err := readJSON(r, &req); err != nil || !validProduct(req) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверные данные товара"})
		return
	}
	res, err := h.DB.Exec(
		`INSERT INTO products (name, description, price, image_url, stock) VALUES (?, ?, ?, ?, ?)`,
		strings.TrimSpace(req.Name), req.Description, req.Price, req.ImageURL, req.Stock,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, map[string]any{"product": Product{
		ID: id, Name: req.Name, Description: req.Description,
		Price: req.Price, ImageURL: req.ImageURL, Stock: req.Stock,
	}})
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный id"})
		return
	}
	var req productReq
	if err := readJSON(r, &req); err != nil || !validProduct(req) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверные данные товара"})
		return
	}
	res, err := h.DB.Exec(
		`UPDATE products SET name=?, description=?, price=?, image_url=?, stock=? WHERE id=?`,
		strings.TrimSpace(req.Name), req.Description, req.Price, req.ImageURL, req.Stock, id,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "товар не найден"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный id"})
		return
	}
	res, err := h.DB.Exec(`DELETE FROM products WHERE id = ?`, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "товар не найден"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func validProduct(p productReq) bool {
	return strings.TrimSpace(p.Name) != "" && p.Price > 0 && p.Stock >= 0
}
