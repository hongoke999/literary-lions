package forum

import (
	"database/sql"
	"literary-lions/internal/models"
)

func GetPostsByCategoryID(db *sql.DB, categoryID int) ([]models.Post, error) {

	query := `
	SELECT p.id, p.user_id, u.username, p.category_id, p.title, p.content, p.created_at
	FROM posts p
	JOIN users u ON p.user_id = u.id
	WHERE p.category_id = ?
    `

	rows, err := db.Query(query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.CategoryID, &p.Title, &p.Content, &p.CreatedAt)
		if err != nil {
			return nil, err 
		}
		posts = append(posts, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}