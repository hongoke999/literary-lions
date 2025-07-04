package models

import (
	"literary-lions/internal/db"
	"time"
)

type Comment struct {
    ID        int
    PostID    int
    UserID    int
    Content   string
    CreatedAt time.Time
    Likes int
    Dislikes int
}

func CreateComment(postID, userID int, content string) error {
    _, err := db.DB.Exec(`
        INSERT INTO comments (post_id, user_id, content)
        VALUES (?, ?, ?)`, postID, userID, content)
    return err
}

func GetCommentByID(commentID int) (*Comment, error) {
    var c Comment
    err := db.DB.QueryRow(`
        SELECT id, post_id, user_id, content, created_at
        FROM comments WHERE id = ?`, commentID).Scan(
            &c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt)
    if err != nil {
        return nil, err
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

func GetCommentsByPost(postID int) ([]Comment, error) {
    rows, err := db.DB.Query(`
        SELECT id, post_id, user_id, content, created_at
        FROM comments WHERE post_id = ? ORDER BY created_at`, postID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var comments []Comment
    for rows.Next() {
        var c Comment
        err = rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt)
        if err != nil {
            return nil, err
        }
        comments = append(comments, c)
    }
    return comments, nil
}