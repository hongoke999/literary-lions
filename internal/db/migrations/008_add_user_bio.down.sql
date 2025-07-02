PRAGMA foreign_keys=off;

BEGIN TRANSACTION;

CREATE TABLE users_backup (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    avatar_url TEXT
);

INSERT INTO users_backup
SELECT id, email, username, password_hash, is_verified, created_at, avatar_url
FROM users;

DROP TABLE users;

ALTER TABLE users_backup RENAME TO users;

COMMIT;

PRAGMA foreign_keys=on;