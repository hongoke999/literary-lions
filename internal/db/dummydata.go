package db

import (
	"log"
	"time"
)

func SeedDummyData() {
	tx, err := DB.Begin()
	if err != nil {
		log.Fatal("failed to begin transaction:", err)
	}
	defer tx.Commit()

	// Clean existing data (optional for repeatable seeding)
	tx.Exec("DELETE FROM likes")
	tx.Exec("DELETE FROM comments")
	tx.Exec("DELETE FROM posts")
	tx.Exec("DELETE FROM categories")
	tx.Exec("DELETE FROM users")

	// Insert users
	tx.Exec(`INSERT INTO users (id, email, username, password_hash) VALUES 
		(1, 'alice@example.com', 'alice', 'hash1'),
		(2, 'bob@example.com', 'bob', 'hash2'),
		(3, 'carol@example.com', 'carol', 'hash3')`)

	// Insert categories
	tx.Exec(`INSERT INTO categories (id, name) VALUES 
		(1, 'Fiction'),
		(2, 'Non-Fiction'),
		(3, 'Fantasy'),
		(4, 'Mystery')`)

	// Insert posts
	tx.Exec(`INSERT INTO posts (id, user_id, category_id, title, content, created_at) VALUES 
		(1, 1, 1, 'Gatsby Thoughts', 'Loved the symbolism in Chapter 1.', ?),
		(2, 2, 3, 'Dragon’s Call', 'Let’s talk about the ending twist!', ?),
		(3, 3, 4, 'Murder in the Library', 'Any guesses on the killer?', ?)`,
		time.Now(), time.Now(), time.Now())

	// Insert comments
	tx.Exec(`INSERT INTO comments (id, post_id, user_id, content, created_at) VALUES 
		(1, 1, 2, 'I agree, that green light is genius!', ?),
		(2, 2, 1, 'That twist blew my mind too.', ?),
		(3, 3, 2, 'I’m guessing the librarian!', ?)`,
		time.Now(), time.Now(), time.Now())

	// Insert likes
	tx.Exec(`INSERT INTO likes (user_id, target_type, target_id, is_like) VALUES 
		(2, 'post', 1, 1),
		(1, 'post', 2, 1),
		(3, 'comment', 1, 1),
		(2, 'comment', 3, 0)`)

	log.Println("Dummy data inserted.")
}
