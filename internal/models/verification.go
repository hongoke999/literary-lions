// models/verification.go
package models

import (
	"literary-lions/internal/db"
	"log"
	"time"
)

func CreateVerificationToken(userID int, token string) error {
    _, err := db.DB.Exec(`
        INSERT INTO verification_tokens (user_id, token, expires_at)
        VALUES (?, ?, ?)`,
        userID, token, time.Now().Add(24*time.Hour))
    return err
}

func ValidateVerificationToken(token string) (int, error) {
    var userID int
    err := db.DB.QueryRow(`
        SELECT user_id FROM verification_tokens 
        WHERE token = ? AND expires_at > ?`,
        token, time.Now()).Scan(&userID)
    if err != nil {
        log.Printf("Verification token validation failed: %v", err)
        return 0, err
    }
    
    // Mark user as verified
    _, err = db.DB.Exec("UPDATE users SET is_verified = true WHERE id = ?", userID)
    if err != nil {
        log.Printf("Failed to mark user %d as verified: %v", userID, err)
        return 0, err
    }
    
    // Delete the used token
    _, err = db.DB.Exec("DELETE FROM verification_tokens WHERE token = ?", token)
    return userID, err
}