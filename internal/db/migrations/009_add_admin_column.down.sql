PRAGMA foreign_keys=off;

BEGIN TRANSACTION;

-- Create temporary table without is_admin column
CREATE TABLE users_backup (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    bio TEXT,
    avatar_url TEXT
);

-- Copy data excluding is_admin
INSERT INTO users_backup
SELECT id, email, username, password_hash, is_verified, created_at, bio, avatar_url
FROM users;

-- Drop and recreate table
DROP TABLE users;
ALTER TABLE users_backup RENAME TO users;

-- Recreate indexes
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);

COMMIT;

PRAGMA foreign_keys=on;