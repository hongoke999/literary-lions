package test

import (
	"literary-lions/internal/auth"
	"testing"
)

func TestPasswordHashing(t *testing.T) {
    password := "securepassword123"
    hash, err := auth.HashPassword(password)
    if err != nil {
        t.Fatalf("Error hashing password: %v", err)
    }
    
    if !auth.CheckPasswordHash(password, hash) {
        t.Error("Password verification failed")
    }
    
    if auth.CheckPasswordHash("wrongpassword", hash) {
        t.Error("Password verification should fail with wrong password")
    }
}