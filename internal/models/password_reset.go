// models/password_reset.go
package models

import (
	"literary-lions/internal/db"
	"time"
)

func CreatePasswordResetToken(userID int, token string) error {
    _, err := db.DB.Exec(`
        INSERT INTO password_reset_tokens (user_id, token, expires_at)
        VALUES (?, ?, ?)`,
        userID, token, time.Now().Add(1*time.Hour)) // Shorter expiration for security
    return err
}

func ValidatePasswordResetToken(token string) (int, error) {
    var userID int
    err := db.DB.QueryRow(`
        SELECT user_id FROM password_reset_tokens 
        WHERE token = ? AND expires_at > ?`,
        token, time.Now()).Scan(&userID)
    if err != nil {
        return 0, err
    }
    
    // Delete the used token
    _, err = db.DB.Exec("DELETE FROM password_reset_tokens WHERE token = ?", token)
    return userID, err
}