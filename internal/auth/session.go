// package auth

// // bcrypt encryption
// import (
// 	"crypto/rand"
// 	"encoding/hex"
// 	"literary-lions/internal/db"
// 	"net/http"
// )

// func UserIDFromRequest(r *http.Request) int {
// 	cookie, err := r.Cookie("session_token")
// 	if err != nil {
// 			return 0
// 	}

// 	userID, err := ValidateSession(cookie.Value)
// 	if err != nil {
// 			return 0
// 	}

// 	return userID
// }

// // CreateSession creates a new session token and stores it in the DB
// func CreateSession(userID int) string {
// 	token := generateToken()
// 	_, err := db.DB.Exec(`
// 			INSERT INTO sessions (token, user_id)
// 			VALUES (?, ?)`, token, userID)
// 	if err != nil {
// 			panic(err) // or log/return error
// 	}
// 	return token
// }

// // ValidateSession checks if a session exists and returns the user ID
// func ValidateSession(token string) (int, error) {
// 	var userID int
// 	err := db.DB.QueryRow(`SELECT user_id FROM sessions WHERE token = ?`, token).Scan(&userID)
// 	if err != nil {
// 			return 0, err
// 	}
// 	return userID, nil
// }

// // generateToken generates a random UUID-like string
// func generateToken() string {
// 	b := make([]byte, 16)
// 	_, err := rand.Read(b)
// 	if err != nil {
// 			panic(err)
// 	}
// 	return hex.EncodeToString(b)
// }

package auth

import (
	"crypto/rand"
	"encoding/hex"
	"literary-lions/internal/db"
	"net/http"
	"time"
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
    b := make([]byte, 16)
    _, err := rand.Read(b)
    if err != nil {
        panic(err)
    }
    return hex.EncodeToString(b)
}

func CleanupSessions() {
	for {
			time.Sleep(24 * time.Hour)
			db.DB.Exec("DELETE FROM sessions WHERE expires_at < ?", time.Now())
	}
}