PRAGMA foreign_keys=off;

BEGIN TRANSACTION;

-- Create a temporary table without the new columns
CREATE TABLE users_backup (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Copy data from existing table, excluding the new columns
INSERT INTO users_backup
SELECT id, email, username, password_hash, is_verified, created_at
FROM users;

-- Drop the existing table
DROP TABLE users;

-- Rename the backup to original
ALTER TABLE users_backup RENAME TO users;

-- Recreate indexes
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);

COMMIT;

PRAGMA foreign_keys=on;