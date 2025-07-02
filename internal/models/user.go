package models

import (
	"database/sql"
	"fmt"
	"literary-lions/internal/db"
	"time"
)

type User struct {
	ID           int
	Email        string
	Username     string
	PasswordHash string
	IsVerified   bool      
	CreatedAt    time.Time 
	Bio					 string
	AvatarURL		 string
}

func CreateUser(email, username, passwordHash string) error {
	tx, err := db.DB.Begin()
	if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec(
			`INSERT INTO users (email, username, password_hash, is_verified, created_at) 
			 VALUES (?, ?, ?, ?, ?)`,
			email, username, passwordHash, false, time.Now()) 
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
		`SELECT id, email, username, password_hash, is_verified, created_at, bio, avatar_url 
		 FROM users 
		 WHERE email = ?`, 
		email)

	var u User
	err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.IsVerified, 
			&u.CreatedAt, &u.Bio, &u.AvatarURL)
	if err != nil {
			if err == sql.ErrNoRows {
					return nil, fmt.Errorf("user not found")
			}
			return nil, fmt.Errorf("database error: %w", err)
	}
	return &u, nil
}

/* func GetUserByID(id int) (*User, error) {
	row := db.DB.QueryRow(
		`SELECT id, email, username, password_hash, is_verified, created_at, bio, avatar_url 
		 FROM users 
		 WHERE id = ?`, 
		id)

	var u User
	err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.IsVerified, 
			&u.CreatedAt, &u.Bio, &u.AvatarURL)
	if err != nil {
			if err == sql.ErrNoRows {
					return nil, fmt.Errorf("user not found")
			}
			return nil, fmt.Errorf("database error: %w", err)
	}
	return &u, nil
} */

func GetUserByID(id int) (*User, error) {
	row := db.DB.QueryRow(`
			SELECT id, email, username, password_hash, is_verified, 
						 created_at, bio, avatar_url 
			FROM users 
			WHERE id = ?`, 
			id)
	
	var u User
	var bio, avatarURL sql.NullString // Use NullString for nullable fields
	
	err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.IsVerified,
			&u.CreatedAt, &bio, &avatarURL)
	if err != nil {
			if err == sql.ErrNoRows {
					return nil, fmt.Errorf("user not found")
			}
			return nil, fmt.Errorf("database error: %w", err)
	}
	
	// Convert NullString to regular string
	u.Bio = bio.String
	u.AvatarURL = avatarURL.String
	
	return &u, nil
}

func CountUserPosts(userID int) (int, error) {
	var count int
	err := db.DB.QueryRow(`
			SELECT COUNT(*) FROM posts 
			WHERE user_id = ? AND status = 'published'`, 
			userID).Scan(&count)
	if err != nil {
			return 0, fmt.Errorf("failed to count user posts: %w", err)
	}
	return count, nil
}

func CountUserComments(userID int) (int, error) {
	var count int
	err := db.DB.QueryRow(`
			SELECT COUNT(*) FROM comments c
			JOIN posts p ON c.post_id = p.id
			WHERE c.user_id = ? AND p.status = 'published'`, 
			userID).Scan(&count)
	if err != nil {
			return 0, fmt.Errorf("failed to count user comments: %w", err)
	}
	return count, nil
}

func CountUserReceivedLikes(userID int) (int, error) {
	var count int
	err := db.DB.QueryRow(`
			SELECT COUNT(*) FROM likes l
			JOIN posts p ON l.target_id = p.id AND l.target_type = 'post'
			WHERE p.user_id = ? AND p.status = 'published' AND l.is_like = 1`, 
			userID).Scan(&count)
	if err != nil {
			return 0, fmt.Errorf("failed to count received likes: %w", err)
	}
	return count, nil
}

func GetRecentUserPosts(userID, limit int) ([]Post, error) {
	rows, err := db.DB.Query(`
			SELECT 
					p.id, p.user_id, u.username, p.category_id, p.title, p.content, 
					p.created_at, p.updated_at, p.status,
					(SELECT COUNT(*) FROM likes WHERE target_type = 'post' AND target_id = p.id AND is_like = 1) as like_count,
					(SELECT COUNT(*) FROM likes WHERE target_type = 'post' AND target_id = p.id AND is_like = 0) as dislike_count
			FROM posts p
			JOIN users u ON p.user_id = u.id
			WHERE p.user_id = ? AND p.status = 'published'
			ORDER BY p.created_at DESC
			LIMIT ?`, userID, limit)
	if err != nil {
			return nil, fmt.Errorf("failed to get recent posts: %w", err)
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
			var p Post
			var updatedAt sql.NullTime
			
			err := rows.Scan(
					&p.ID, &p.UserID, &p.Username, &p.CategoryID, &p.Title, &p.Content,
					&p.CreatedAt, &updatedAt, &p.Status, &p.LikeCount, &p.DislikeCount,
			)
			if err != nil {
					return nil, fmt.Errorf("failed to scan post: %w", err)
			}
			
			if updatedAt.Valid {
					p.UpdatedAt = &updatedAt.Time
			}
			
			posts = append(posts, p)
	}
	
	if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("rows error: %w", err)
	}

	return posts, nil
}

func GetRecentUserComments(userID, limit int) ([]Comment, error) {
	rows, err := db.DB.Query(`
			SELECT c.id, c.post_id, c.user_id, c.content, c.created_at
			FROM comments c
			JOIN posts p ON c.post_id = p.id
			WHERE c.user_id = ? AND p.status = 'published'
			ORDER BY c.created_at DESC
			LIMIT ?`, userID, limit)
	if err != nil {
			return nil, fmt.Errorf("failed to get recent comments: %w", err)
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
			var c Comment
			err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt)
			if err != nil {
					return nil, fmt.Errorf("failed to scan comment: %w", err)
			}
			comments = append(comments, c)
	}
	
	if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("rows error: %w", err)
	}

	return comments, nil
}