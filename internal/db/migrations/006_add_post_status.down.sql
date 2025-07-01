PRAGMA foreign_keys=off;

BEGIN TRANSACTION;

-- Create a temporary table with the original schema
CREATE TABLE posts_backup (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    category_id INTEGER,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY(user_id) REFERENCES users(id),
    FOREIGN KEY(category_id) REFERENCES categories(id)
);

-- Copy data from existing table
INSERT INTO posts_backup
SELECT id, user_id, category_id, title, content, created_at
FROM posts;

-- Drop the existing table
DROP TABLE posts;

-- Rename the backup to original
ALTER TABLE posts_backup RENAME TO posts;

-- Recreate foreign keys
CREATE INDEX IF NOT EXISTS idx_posts_user_id ON posts(user_id);
CREATE INDEX IF NOT EXISTS idx_posts_category_id ON posts(category_id);

COMMIT;

PRAGMA foreign_keys=on;