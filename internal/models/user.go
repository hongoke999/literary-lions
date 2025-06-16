package internal

import "literary-lions/internal/db"

type User struct {
	ID           int
	Email        string
	Username     string
	PasswordHash string
}

func CreateUser(email, username, passwordHash string) error {
	_, err := db.DB.Exec(`INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)`,
		email, username, passwordHash)
	return err
}

func GetUserByEmail(email string) (*User, error) {
	row := db.DB.QueryRow(`SELECT id, email, username, password_hash FROM users WHERE email = ?`, email)
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash)
	return &u, err
}
