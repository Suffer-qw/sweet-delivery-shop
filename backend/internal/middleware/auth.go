package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"time"
)

type ctxKey string

const UserKey ctxKey = "user"

type User struct {
	ID       int64   `json:"id"`
	Username string  `json:"username"`
	Role     string  `json:"role"`
	Balance  float64 `json:"balance"`
}

func WithUser(conn *sql.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := r.Cookie("session")
		if err != nil || token.Value == "" {
			next.ServeHTTP(w, r)
			return
		}
		u, ok := loadUser(conn, token.Value)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		ctx := context.WithValue(r.Context(), UserKey, u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserFromContext(r *http.Request) (*User, bool) {
	u, ok := r.Context().Value(UserKey).(*User)
	return u, ok
}

func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserFromContext(r); !ok {
			http.Error(w, `{"error":"требуется вход"}`, http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := UserFromContext(r)
		if !ok {
			http.Error(w, `{"error":"требуется вход"}`, http.StatusUnauthorized)
			return
		}
		if u.Role != "admin" {
			http.Error(w, `{"error":"доступ только для администратора"}`, http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func loadUser(conn *sql.DB, token string) (*User, bool) {
	var userID int64
	var expires string
	err := conn.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE token = ?`, token).Scan(&userID, &expires)
	if err != nil {
		return nil, false
	}
	exp, err := time.Parse(time.RFC3339, expires)
	if err != nil || time.Now().After(exp) {
		_, _ = conn.Exec(`DELETE FROM sessions WHERE token = ?`, token)
		return nil, false
	}
	var u User
	err = conn.QueryRow(`SELECT id, username, role, balance FROM users WHERE id = ?`, userID).
		Scan(&u.ID, &u.Username, &u.Role, &u.Balance)
	if err != nil {
		return nil, false
	}
	return &u, true
}
