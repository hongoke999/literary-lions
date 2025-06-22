package models

import (
	"database/sql"
	"fmt"
	"literary-lions/internal/db"
)

type User struct {
	ID           int
	Email        string
	Username     string
	PasswordHash string
}

func CreateUser(email, username, passwordHash string) error {
	tx, err := db.DB.Begin()
	if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // Will be ignored if tx is committed

	_, err = tx.Exec(
			`INSERT INTO users (email, username, password_hash) 
			 VALUES (?, ?, ?)`,
			email, username, passwordHash)
	if err != nil {
			return fmt.Errorf("failed to create user: %w", err)
	}

	if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func GetUserByEmail(email string) (*User, error) {
	row := db.DB.QueryRow(
			`SELECT id, email, username, password_hash 
			 FROM users 
			 WHERE email = ?`, 
			email)
	
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash)
	if err != nil {
			if err == sql.ErrNoRows {
					return nil, fmt.Errorf("user not found")
			}
			return nil, fmt.Errorf("database error: %w", err)
	}
	return &u, nil
}

func GetUserByID(id int) (*User, error) {
	row := db.DB.QueryRow(
			`SELECT id, email, username, password_hash 
			 FROM users 
			 WHERE id = ?`, 
			id)
	
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash)
	if err != nil {
			if err == sql.ErrNoRows {
					return nil, fmt.Errorf("user not found")
			}
			return nil, fmt.Errorf("database error: %w", err)
	}
	return &u, nil
}