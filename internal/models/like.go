package internal

import "literary-lions/internal/db"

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

func CountLikes(targetType string, targetID int) (int, int, error) {
    var likes, dislikes int
    err := db.DB.QueryRow(`
        SELECT
            SUM(CASE WHEN is_like THEN 1 ELSE 0 END),
            SUM(CASE WHEN NOT is_like THEN 1 ELSE 0 END)
        FROM likes
        WHERE target_type = ? AND target_id = ?`, targetType, targetID).
        Scan(&likes, &dislikes)
    return likes, dislikes, err
}
