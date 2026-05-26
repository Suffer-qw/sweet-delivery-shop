package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"
)

const sessionDays = 7

func CreateSession(conn *sql.DB, userID int64) (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	expires := time.Now().Add(sessionDays * 24 * time.Hour).UTC().Format(time.RFC3339)
	_, err = conn.Exec(`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`, token, userID, expires)
	return token, err
}

func DeleteSession(conn *sql.DB, token string) {
	_, _ = conn.Exec(`DELETE FROM sessions WHERE token = ?`, token)
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
