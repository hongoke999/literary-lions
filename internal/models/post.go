package models

import (
	"literary-lions/internal/db"
	"time"
)

type Post struct {
    ID         int
    UserID     int
    Username   string
    CategoryID int
    Title      string
    Content    string
    CreatedAt  time.Time
    LikeCount  int
}

func CreatePost(userID, categoryID int, title, content string) error {
    _, err := db.DB.Exec(`
        INSERT INTO posts (user_id, category_id, title, content)
        VALUES (?, ?, ?, ?)`, userID, categoryID, title, content)
    return err
}

func GetPostsWithFilters(userID, categoryID int, filter string) ([]Post, error) {
    query := `
        SELECT 
            p.id, p.user_id, u.username, p.category_id, p.title, p.content, p.created_at,
            (SELECT COUNT(*) FROM likes WHERE target_type = 'post' AND target_id = p.id AND is_like = 1) as like_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE 1=1`
    
    args := []interface{}{}
    
    if categoryID > 0 {
        query += " AND p.category_id = ?"
        args = append(args, categoryID)
    }
    
    if filter == "liked" && userID > 0 {
        query += " AND EXISTS (SELECT 1 FROM likes WHERE user_id = ? AND target_type = 'post' AND target_id = p.id AND is_like = 1)"
        args = append(args, userID)
    } else if filter == "mine" && userID > 0 {
        query += " AND p.user_id = ?"
        args = append(args, userID)
    }
    
    query += " ORDER BY p.created_at DESC"
    
    rows, err := db.DB.Query(query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var posts []Post
    for rows.Next() {
        var p Post
        err = rows.Scan(&p.ID, &p.UserID, &p.Username, &p.CategoryID, &p.Title, &p.Content, &p.CreatedAt, &p.LikeCount)
        if err != nil {
            return nil, err
        }
        posts = append(posts, p)
    }
    return posts, nil
}