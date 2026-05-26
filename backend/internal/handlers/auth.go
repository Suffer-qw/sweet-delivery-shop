package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"sweet-delivery-shop/internal/auth"
	"sweet-delivery-shop/internal/middleware"

	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	DB *sql.DB
}

type registerReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req registerReq
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный формат данных"})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if len(req.Username) < 3 || len(req.Password) < 4 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "логин от 3 символов, пароль от 4"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	res, err := h.DB.Exec(
		`INSERT INTO users (username, password_hash, role, balance) VALUES (?, ?, 'user', 0)`,
		req.Username, string(hash),
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "имя пользователя занято"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	userID, _ := res.LastInsertId()
	token, err := auth.CreateSession(h.DB, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	setSessionCookie(w, token)
	u := loadUserByID(h.DB, userID)
	writeJSON(w, http.StatusCreated, map[string]any{"user": u})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req loginReq
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный формат данных"})
		return
	}
	var id int64
	var hash string
	err := h.DB.QueryRow(
		`SELECT id, password_hash FROM users WHERE username = ?`,
		strings.TrimSpace(req.Username),
	).Scan(&id, &hash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "неверный логин или пароль"})
		return
	}
	token, err := auth.CreateSession(h.DB, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сервера"})
		return
	}
	setSessionCookie(w, token)
	u := loadUserByID(h.DB, id)
	writeJSON(w, http.StatusOK, map[string]any{"user": u})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session"); err == nil {
		auth.DeleteSession(h.DB, c.Value)
	}
	clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFromContext(r)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"user": nil})
		return
	}
	fresh := loadUserByID(h.DB, u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"user": fresh})
}

func loadUserByID(conn *sql.DB, id int64) *middleware.User {
	var u middleware.User
	err := conn.QueryRow(`SELECT id, username, role, balance FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Username, &u.Role, &u.Balance)
	if err != nil {
		return nil
	}
	return &u
}
