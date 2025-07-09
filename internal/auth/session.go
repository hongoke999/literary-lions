package auth

import (
	"literary-lions/internal/db"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
)

const defaultSessionDuration = 24 * time.Hour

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

func CreateSession(userID int) string {
    token := generateToken()
    
    duration := defaultSessionDuration
    if envDuration := os.Getenv("SESSION_DURATION"); envDuration != "" {
        if d, err := time.ParseDuration(envDuration); err == nil {
            duration = d
        }
    }

    secret := os.Getenv("SESSION_SECRET")
    if secret == "" {
        log.Fatal("SESSION_SECRET environment variable not set")
    }

    _, err := db.DB.Exec(`
        INSERT INTO sessions (token, user_id, expires_at, secret_key)
        VALUES (?, ?, ?, ?)`, 
        token, userID, time.Now().Add(duration), secret)
    if err != nil {
        log.Printf("Failed to create session: %v", err)
        return ""
    }
    return token
}

func ValidateSession(token string) (int, error) {
    var userID int
    err := db.DB.QueryRow(`
        SELECT user_id FROM sessions 
        WHERE token = ? AND expires_at > ?`, 
        token, time.Now()).Scan(&userID)
    if err != nil {
        return 0, err
    }
    return userID, nil
}

func generateToken() string {
    return uuid.NewString() // Generates RFC4122-compliant UUIDv4
}

func CleanupSessions() {
    for {
        time.Sleep(24 * time.Hour)
        db.DB.Exec("DELETE FROM sessions WHERE expires_at < ?", time.Now())
    }
}