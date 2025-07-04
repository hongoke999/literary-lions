PRAGMA foreign_keys=off;

BEGIN TRANSACTION;

-- Create a new table with the additional columns
CREATE TABLE posts_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    category_id INTEGER,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'published' CHECK(status IN ('draft', 'published', 'deleted')),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME,
    FOREIGN KEY(user_id) REFERENCES users(id),
    FOREIGN KEY(category_id) REFERENCES categories(id)
);

-- Copy data from old table
INSERT INTO posts_new (id, user_id, category_id, title, content, created_at)
SELECT id, user_id, category_id, title, content, created_at
FROM posts;

-- Drop the old table
DROP TABLE posts;

-- Rename new table to original name
ALTER TABLE posts_new RENAME TO posts;

-- Recreate indexes
CREATE INDEX IF NOT EXISTS idx_posts_user_id ON posts(user_id);
CREATE INDEX IF NOT EXISTS idx_posts_category_id ON posts(category_id);
CREATE INDEX IF NOT EXISTS idx_posts_status ON posts(status);

COMMIT;

PRAGMA foreign_keys=on;