PRAGMA foreign_keys=off;

BEGIN TRANSACTION;

-- Create a temporary table with the original schema from 001_init.up.sql
CREATE TABLE users_backup (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL
);

-- Copy only the columns that exist in both tables
INSERT INTO users_backup
SELECT id, email, username, password_hash
FROM users;

DROP TABLE users;

ALTER TABLE users_backup RENAME TO users;

COMMIT;

PRAGMA foreign_keys=on;