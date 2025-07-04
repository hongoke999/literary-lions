package models

import (
	"database/sql"
	"literary-lions/internal/db"
)

type Like struct {
    ID         int
    UserID     int
    TargetType string // "post" or "comment"
    TargetID   int
    IsLike     bool
}

func SetLike(userID int, targetType string, targetID int, isLike bool) error {
    _, err := db.DB.Exec(`
        INSERT INTO likes (user_id, target_type, target_id, is_like)
        VALUES (?, ?, ?, ?)
        ON CONFLICT(user_id, target_type, target_id)
        DO UPDATE SET is_like = excluded.is_like`,
        userID, targetType, targetID, isLike)
    return err
}

func GetUserLikeStatus(targetType string, targetID, userID int) (bool, error) {
    var isLike sql.NullBool
    err := db.DB.QueryRow(`
        SELECT is_like FROM likes
        WHERE user_id = ? AND target_type = ? AND target_id = ?`,
        userID, targetType, targetID).Scan(&isLike)
    
    if err == sql.ErrNoRows {
        return false, nil
    }
    if err != nil {
        return false, err
    }
    
    return isLike.Bool, nil
}

func CountLikes(targetType string, targetID int) (int, int, error) {
    var likes, dislikes sql.NullInt64 
    err := db.DB.QueryRow(`
        SELECT
            SUM(CASE WHEN is_like THEN 1 ELSE 0 END),
            SUM(CASE WHEN NOT is_like THEN 1 ELSE 0 END)
        FROM likes
        WHERE target_type = ? AND target_id = ?`, targetType, targetID).
        Scan(&likes, &dislikes)
    if err != nil {
        return 0, 0, err
    }
    
    // Convert NullInt64 to int, using 0 if NULL
    likeCount := 0
    if likes.Valid {
        likeCount = int(likes.Int64)
    }
    
    dislikeCount := 0
    if dislikes.Valid {
        dislikeCount = int(dislikes.Int64)
    }
    
    return likeCount, dislikeCount, nil
}