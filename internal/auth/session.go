package auth

// bcrypt encryption
import (
	"crypto/rand"
	"encoding/hex"
	"literary-lions/internal/db"
	"net/http"
)

func UserIDFromRequest(r *http.Request) int {
	cookie, err := r.Cookie("session_token")
	if err != nil {
			return 0
	}

	userID, err := ValidateSession(cookie.Value)
	if err != nil {
			return 0
	}

	return userID
}

// CreateSession creates a new session token and stores it in the DB
func CreateSession(userID int) string {
	token := generateToken()
	_, err := db.DB.Exec(`
			INSERT INTO sessions (token, user_id)
			VALUES (?, ?)`, token, userID)
	if err != nil {
			panic(err) // or log/return error
	}
	return token
}

// ValidateSession checks if a session exists and returns the user ID
func ValidateSession(token string) (int, error) {
	var userID int
	err := db.DB.QueryRow(`SELECT user_id FROM sessions WHERE token = ?`, token).Scan(&userID)
	if err != nil {
			return 0, err
	}
	return userID, nil
}

// generateToken generates a random UUID-like string
func generateToken() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
			panic(err)
	}
	return hex.EncodeToString(b)
}
