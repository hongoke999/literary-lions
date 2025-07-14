package models

import (
	"database/sql"
	"fmt"
	"literary-lions/internal/db"
	"time"
	"log"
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
	IsAdmin 		bool
}

func CreateUser(email, username, passwordHash string) error {
	tx, err := db.DB.Begin()
	if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec(
			`INSERT INTO users (email, username, password_hash, is_verified, created_at, bio, avatar_url) 
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			email, username, passwordHash, false, time.Now(), " ", "/static/uploads/account.png") 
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
			`SELECT id, email, username, password_hash, is_verified, created_at, bio, avatar_url, is_admin 
				FROM users 
				WHERE email = ?`, 
			email)

	var u User
	var bio, avatarURL sql.NullString // Use NullString for nullable fields

	err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.IsVerified, 
					&u.CreatedAt, &bio, &avatarURL, &u.IsAdmin)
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

func GetUserByID(id int) (*User, error) {
	row := db.DB.QueryRow(`
			SELECT id, email, username, password_hash, is_verified, 
						 created_at, bio, avatar_url, is_admin 
			FROM users 
			WHERE id = ?`, 
			id)
	
	var u User
	var bio, avatarURL sql.NullString // Use NullString for nullable fields
	
	err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.IsVerified,
			&u.CreatedAt, &bio, &avatarURL, &u.IsAdmin)
	if err != nil {
			if err == sql.ErrNoRows {
					return nil, fmt.Errorf("user not found")
			}
			return nil, fmt.Errorf("database error: %w", err)
	}
	
	// Convert NullString to regular string
	if bio.Valid {
		u.Bio = bio.String
	}
	if avatarURL.Valid {
		u.AvatarURL = avatarURL.String
	}
	if !avatarURL.Valid {
		log.Printf("NULL avatar for user %d", u.ID)
	}

	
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


func GetProfilePosts(userID int, view, sort string) ([]Post, error) { 
	user, _ := GetUserByID(userID)
	query := `
		SELECT 
			p.id, p.user_id, u.username, p.category_id, c.name, p.title, p.content, 
			p.created_at, p.updated_at, p.status,
			(SELECT COUNT(*) FROM likes WHERE target_type = 'post' AND target_id = p.id AND is_like = 1) AS like_count,
			(SELECT COUNT(*) FROM likes WHERE target_type = 'post' AND target_id = p.id AND is_like = 0) AS dislike_count
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN categories c ON p.category_id = c.id
		WHERE p.user_id = ?
	`

	switch view {
	case "drafts":
		query += " AND p.status = 'draft'"
	case "trash":
		query += " AND p.status = 'deleted'"
	default:
		query += " AND p.status = 'published'"
	}

	switch sort {
	case "top":
		query += " ORDER BY like_count DESC, p.created_at DESC"
	case "oldest":
		query += " ORDER BY p.created_at ASC"
	default:
		query += " ORDER BY p.created_at DESC"
	}

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		var updatedAt sql.NullTime

		err := rows.Scan(
			&p.ID, &p.UserID, &p.Username, &p.CategoryID, &p.CategoryName, &p.Title, &p.Content,
			&p.CreatedAt, &updatedAt, &p.Status, &p.LikeCount, &p.DislikeCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post: %w", err)
		}
		if updatedAt.Valid {
			p.UpdatedAt = &updatedAt.Time
		}
		p.IsOwner = true
		p.AuthorAvatar = user.AvatarURL
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}
	return posts, nil
}

func GetProfileComments(userID int, sort string) ([]Comment, error) {
	query := `
		SELECT 
			c.id, c.content, c.created_at, c.user_id, u.username, u.avatar_url, c.post_id,
			(SELECT COUNT(*) FROM likes WHERE target_type = 'comment' AND target_id = c.id AND is_like = 1) as likes,
			(SELECT COUNT(*) FROM likes WHERE target_type = 'comment' AND target_id = c.id AND is_like = 0) as dislikes
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.user_id = ?
	`

	// Sorting logic
	switch sort {
	case "top":
		query += " ORDER BY likes DESC"
	case "oldest":
		query += " ORDER BY c.created_at ASC"
	default:
		query += " ORDER BY c.created_at DESC"
	}

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query comments: %w", err)
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		var avatar sql.NullString // 🛡️ Null-safe holder
		err := rows.Scan(&c.ID, &c.Content, &c.CreatedAt, &c.UserID, &c.Username, &avatar, &c.PostID, &c.Likes, &c.Dislikes)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment: %w", err)
		}

		if avatar.Valid {
			c.UserAvatar = avatar.String
		} else {
			c.UserAvatar = "" // or fallback
		}
		post, err := GetPostByID(c.PostID)
		if err == nil {
			c.PostTitle = post.Title
		}

		comments = append(comments, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row error: %w", err)
	}

	return comments, nil
}

func GetAllUsers() ([]User, error) {
	rows, err := db.DB.Query(`
		SELECT id, email, username, is_admin, is_verified, created_at 
		FROM users
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch users: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.Email, &u.Username, &u.IsAdmin, &u.IsVerified, &u.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

func DeleteUser(userID int) error {
	_, err := db.DB.Exec("DELETE FROM users WHERE id = ?", userID)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

func MakeAdmin(userID int, isAdmin bool) error {
	_, err := db.DB.Exec("UPDATE users SET is_admin = ? WHERE id = ?", isAdmin, userID)
	if err != nil {
		return fmt.Errorf("failed to update admin status: %w", err)
	}
	return nil
}

// IsUserAdmin checks if a user has admin privileges
func IsUserAdmin(userID int) (bool, error) {
    var isAdmin bool
    err := db.DB.QueryRow("SELECT is_admin FROM users WHERE id = ?", userID).Scan(&isAdmin)
    if err != nil {
        return false, fmt.Errorf("failed to check admin status: %w", err)
    }
    return isAdmin, nil
}

