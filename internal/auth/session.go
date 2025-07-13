package auth

import (
	"literary-lions/internal/db"
	"net/http"
	"time"
    "literary-lions/internal/models"
	"github.com/google/uuid"
)

const sessionDuration = 24 * time.Hour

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
    _, err := db.DB.Exec(`
        INSERT INTO sessions (token, user_id, expires_at)
        VALUES (?, ?, ?)`, 
        token, userID, time.Now().Add(sessionDuration))
    if err != nil {
        panic(err) // In production, handle this gracefully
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

func GetUserID(user *models.User) int {
	if user == nil {
		return 0
	}
	return user.ID
}

func GetCurrentUser(r *http.Request) *models.User {
	id := UserIDFromRequest(r)
	if id == 0 {
		return nil
	}
	user, err := models.GetUserByID(id)
	if err != nil {
		return nil
	}
	return user
}

func UserFromRequest(r *http.Request) *models.User {
	userID := UserIDFromRequest(r)
	if userID == 0 {
		return nil
	}

	user, err := models.GetUserByID(userID)
	if err != nil {
		return nil
	}

	return user
}