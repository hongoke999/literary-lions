package models

import (
	"database/sql"
	"fmt"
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
    UpdatedAt  *time.Time
    LikeCount  int
    DislikeCount int
    Status     string // "draft", "published", "deleted"
}

func CreatePost(userID, categoryID int, title, content, status string) error {
    _, err := db.DB.Exec(`
        INSERT INTO posts (user_id, category_id, title, content, status)
        VALUES (?, ?, ?, ?, ?)`, userID, categoryID, title, content, status)
    return err
}

func GetPostByID(postID int) (*Post, error) {
    var p Post
    var updatedAt sql.NullTime
    
    err := db.DB.QueryRow(`
        SELECT p.id, p.user_id, u.username, p.category_id, p.title, p.content, 
               p.created_at, p.updated_at, p.status,
               (SELECT COUNT(*) FROM likes WHERE target_type = 'post' AND target_id = p.id AND is_like = 1) as like_count,
               (SELECT COUNT(*) FROM likes WHERE target_type = 'post' AND target_id = p.id AND is_like = 0) as dislike_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.id = ? AND p.status != 'deleted'`, postID).Scan(
            &p.ID, &p.UserID, &p.Username, &p.CategoryID, &p.Title, &p.Content,
            &p.CreatedAt, &updatedAt, &p.Status, &p.LikeCount, &p.DislikeCount)
            
    if updatedAt.Valid {
        p.UpdatedAt = &updatedAt.Time
    }
    
    if err != nil {
        return nil, err
    }
    return &p, nil
}

func UpdatePost(postID, userID, categoryID int, title, content, status string) error {
    _, err := db.DB.Exec(`
        UPDATE posts 
        SET category_id = ?, title = ?, content = ?, status = ?, updated_at = CURRENT_TIMESTAMP
        WHERE id = ? AND user_id = ?`, 
        categoryID, title, content, status, postID, userID)
    return err
}

func DeletePost(postID, userID int) error {
    // Soft delete by setting status to 'deleted'
    _, err := db.DB.Exec(`
        UPDATE posts 
        SET status = 'deleted', updated_at = CURRENT_TIMESTAMP
        WHERE id = ? AND user_id = ?`, 
        postID, userID)
    return err
}

/* func GetPostsWithFilters(userID, categoryID int, filter string) ([]Post, error) {
    query := `
        SELECT 
            p.id, p.user_id, u.username, p.category_id, p.title, p.content, 
            p.created_at, p.updated_at, p.status,
            (SELECT COUNT(*) FROM likes WHERE target_type = 'post' AND target_id = p.id AND is_like = 1) as like_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.status != 'deleted'`
    
    args := []interface{}{}
    
    if categoryID > 0 {
        query += " AND p.category_id = ?"
        args = append(args, categoryID)
    }
    
    switch filter {
    case "liked":
        if userID > 0 {
            query += " AND EXISTS (SELECT 1 FROM likes WHERE user_id = ? AND target_type = 'post' AND target_id = p.id AND is_like = 1)"
            args = append(args, userID)
        }
    case "mine":
        if userID > 0 {
            query += " AND p.user_id = ?"
            args = append(args, userID)
        }
    case "drafts":
        if userID > 0 {
            query += " AND p.user_id = ? AND p.status = 'draft'"
            args = append(args, userID)
        }
    default:
        query += " AND p.status = 'published'"
    }
    
    query += " ORDER BY p.created_at DESC"
    
    rows, err := db.DB.Query(query, args...)
    if err != nil {
        return nil, fmt.Errorf("failed to execute query: %v", err)
    }
    defer rows.Close()

    var posts []Post
    for rows.Next() {
        var p Post
        var updatedAt sql.NullTime // Use sql.NullTime to handle NULL values
        
        err := rows.Scan(
            &p.ID, &p.UserID, &p.Username, &p.CategoryID, &p.Title, &p.Content,
            &p.CreatedAt, &updatedAt, &p.Status, &p.LikeCount,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan row: %v", err)
        }
        
        // Convert sql.NullTime to *time.Time
        if updatedAt.Valid {
            p.UpdatedAt = &updatedAt.Time
        } else {
            p.UpdatedAt = nil
        }
        
        posts = append(posts, p)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("rows error: %v", err)
    }

    return posts, nil
} */

func GetPostsWithFilters(userID, categoryID int, filter string) ([]Post, error) {
    query := `
        SELECT 
            p.id, p.user_id, u.username, p.category_id, p.title, p.content, 
            p.created_at, p.updated_at, p.status,
            (SELECT COUNT(*) FROM likes WHERE target_type = 'post' AND target_id = p.id AND is_like = 1) as like_count,
            (SELECT COUNT(*) FROM likes WHERE target_type = 'post' AND target_id = p.id AND is_like = 0) as dislike_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE 1=1` // Start with a condition that's always true
    
    args := []interface{}{}
    
    if categoryID > 0 {
        query += " AND p.category_id = ?"
        args = append(args, categoryID)
    }
    
    switch filter {
    case "liked":
        if userID > 0 {
            query += " AND EXISTS (SELECT 1 FROM likes WHERE user_id = ? AND target_type = 'post' AND target_id = p.id AND is_like = 1)"
            args = append(args, userID)
        }
    case "mine":
        if userID > 0 {
            query += " AND p.user_id = ?"
            args = append(args, userID)
        }
    case "drafts":
        if userID > 0 {
            query += " AND p.user_id = ? AND p.status = 'draft'"
            args = append(args, userID)
        }
    case "trash":
        if userID > 0 {
            query += " AND p.user_id = ? AND p.status = 'deleted'"
            args = append(args, userID)
        }
    default:
        query += " AND p.status = 'published'"
    }
    
    query += " ORDER BY p.created_at DESC"
    
    rows, err := db.DB.Query(query, args...)
    if err != nil {
        return nil, fmt.Errorf("failed to execute query: %v", err)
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
            return nil, fmt.Errorf("failed to scan row: %v", err)
        }
        
        if updatedAt.Valid {
            p.UpdatedAt = &updatedAt.Time
        } else {
            p.UpdatedAt = nil
        }
        
        posts = append(posts, p)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("rows error: %v", err)
    }

    return posts, nil
}

func CountUserDrafts(userID int) (int, error) {
    var count int
    err := db.DB.QueryRow(`
        SELECT COUNT(*) FROM posts 
        WHERE user_id = ? AND status = 'draft' AND status != 'deleted'`,
        userID).Scan(&count)
    if err != nil {
        return 0, fmt.Errorf("failed to count drafts: %w", err)
    }
    return count, nil
}

func CountUserTrash(userID int) (int, error) {
    var count int
    err := db.DB.QueryRow(`
        SELECT COUNT(*) FROM posts 
        WHERE user_id = ? AND status = 'deleted'`,
        userID).Scan(&count)
    if err != nil {
        return 0, fmt.Errorf("failed to count trash: %w", err)
    }
    return count, nil
}

func RestorePost(postID, userID int) error {
    _, err := db.DB.Exec(`
        UPDATE posts 
        SET status = 'published', updated_at = CURRENT_TIMESTAMP
        WHERE id = ? AND user_id = ?`, 
        postID, userID)
    return err
}

func DeletePermanently(postID, userID int) error {
    // Start a transaction
    tx, err := db.DB.Begin()
    if err != nil {
        return fmt.Errorf("failed to begin transaction: %w", err)
    }
    defer tx.Rollback()

    // First delete all likes associated with the post
    _, err = tx.Exec(`
        DELETE FROM likes 
        WHERE target_type = 'post' AND target_id = ?`, 
        postID)
    if err != nil {
        return fmt.Errorf("failed to delete post likes: %w", err)
    }

    // Then delete all comments associated with the post
    _, err = tx.Exec(`
        DELETE FROM comments 
        WHERE post_id = ?`, 
        postID)
    if err != nil {
        return fmt.Errorf("failed to delete post comments: %w", err)
    }

    // Finally delete the post itself
    _, err = tx.Exec(`
        DELETE FROM posts 
        WHERE id = ? AND user_id = ?`, 
        postID, userID)
    if err != nil {
        return fmt.Errorf("failed to delete post: %w", err)
    }

    // Commit the transaction
    if err := tx.Commit(); err != nil {
        return fmt.Errorf("failed to commit transaction: %w", err)
    }

    return nil
}