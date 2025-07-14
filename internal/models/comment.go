package models

import (
	"database/sql"
	"literary-lions/internal/db"
	"time"
	"errors"
)

type Comment struct {
    ID        int
    PostID    int
    PostTitle string
    UserID    int
    Username string
    UserAvatar string
    Content   string
    CreatedAt time.Time
    Likes int
    Dislikes int
	Context string `gorm:"-"`
}

func (c *Comment) NetScore() int {
    return c.Likes - c.Dislikes
}

func (c *Comment) Timestamp() string {
	return c.CreatedAt.Format("Jan 2, 2006")
}


func CreateComment(postID, userID int, content string) error {
    _, err := db.DB.Exec(`
        INSERT INTO comments (post_id, user_id, content)
        VALUES (?, ?, ?)`, postID, userID, content)
    return err
}

func GetCommentByID(commentID int) (*Comment, error) {
	var c Comment
	var avatar sql.NullString
	err := db.DB.QueryRow(`
		SELECT 
			c.id, c.post_id, c.user_id, c.content, c.created_at,
			u.username, u.avatar_url,
			(SELECT COUNT(*) FROM likes WHERE target_type = 'comment' AND target_id = c.id AND is_like = 1),
			(SELECT COUNT(*) FROM likes WHERE target_type = 'comment' AND target_id = c.id AND is_like = 0)
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.id = ?`, commentID).Scan(
			&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt,
			&c.Username, &avatar,
			&c.Likes, &c.Dislikes,
	)
	if err != nil {
		return nil, err
	}

		if avatar.Valid {
		c.UserAvatar = avatar.String
	} else {
		c.UserAvatar = ""
	}
	return &c, nil
}


func UpdateComment(commentID, userID int, content string) error {
    _, err := db.DB.Exec(`
        UPDATE comments 
        SET content = ?
        WHERE id = ? AND user_id = ?`, 
        content, commentID, userID)
    return err
}

func DeleteComment(commentID, userID int) error {
    _, err := db.DB.Exec(`
        DELETE FROM comments 
        WHERE id = ? AND user_id = ?`, 
        commentID, userID)
    return err
}

/*
func GetCommentsByPost(postID int) ([]Comment, error) {
	rows, err := db.DB.Query(`
		SELECT 
			c.id, c.post_id, c.user_id, c.content, c.created_at,
			u.username, u.avatar_url,
			(SELECT COUNT(*) FROM likes WHERE target_type = 'comment' AND target_id = c.id AND is_like = 1) as likes,
			(SELECT COUNT(*) FROM likes WHERE target_type = 'comment' AND target_id = c.id AND is_like = 0) as dislikes
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		err = rows.Scan(
			&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt,
			&c.Username, &c.UserAvatar,
			&c.Likes, &c.Dislikes,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}
*/

func GetCommentsByPost(postID int) ([]Comment, error) {
	rows, err := db.DB.Query(`
		SELECT 
			c.id, c.post_id, c.user_id, c.content, c.created_at,
			u.username, u.avatar_url,
			(SELECT COUNT(*) FROM likes WHERE target_type = 'comment' AND target_id = c.id AND is_like = 1) as likes,
			(SELECT COUNT(*) FROM likes WHERE target_type = 'comment' AND target_id = c.id AND is_like = 0) as dislikes
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		var avatar sql.NullString // temporary safe holder for avatar_url

		err = rows.Scan(
			&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt,
			&c.Username, &avatar,
			&c.Likes, &c.Dislikes,
		)
		if err != nil {
			return nil, err
		}

		// Safely assign avatar string
		if avatar.Valid {
			c.UserAvatar = avatar.String
		} else {
			c.UserAvatar = "" // or "/static/img/default_avatar.png"
		}

		comments = append(comments, c)
	}

	return comments, nil
}


func CountCommentsForPost(postID int) (int, error) {
	var count int
	err := db.DB.QueryRow(`SELECT COUNT(*) FROM comments WHERE post_id = ?`, postID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func GetPostIDForComment(commentID int) (int, error) {
	row := db.DB.QueryRow("SELECT post_id FROM comments WHERE id = ?", commentID)

	var postID int
	err := row.Scan(&postID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, errors.New("comment not found")
		}
		return 0, err
	}

	return postID, nil
}
