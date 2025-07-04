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
}

func CreatePost(userID, categoryID int, title, content string) error {
    _, err := db.DB.Exec(`
        INSERT INTO posts (user_id, category_id, title, content)
        VALUES (?, ?, ?, ?)`, userID, categoryID, title, content)
    return err
}

func GetPosts() ([]Post, error) {
    rows, err := db.DB.Query(`
        SELECT p.id, p.user_id, u.username, p.category_id, p.title, p.content, p.created_at
        FROM posts p
        JOIN users u ON p.user_id = u.id
        ORDER BY p.created_at DESC`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var posts []Post
    for rows.Next() {
        var p Post
        err = rows.Scan(&p.ID, &p.UserID, &p.Username, &p.CategoryID, &p.Title, &p.Content, &p.CreatedAt)
        if err != nil {
            return nil, err
        }
        posts = append(posts, p)
    }
    return posts, nil
}


func GetPostByID(id int) (*Post, error) {

    query := `
        SELECT p.id, p.user_id, u.username, p.category_id, p.title, p.content, p.created_at
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.id = ?`

    row := db.DB.QueryRow(query, id)

    var p Post
    err := row.Scan(&p.ID, &p.UserID, &p.Username, &p.CategoryID, &p.Title, &p.Content, &p.CreatedAt)
    if err != nil {
        return nil, err
    }

    return &p, nil
}