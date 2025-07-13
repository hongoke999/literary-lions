PRAGMA foreign_keys=off;

BEGIN TRANSACTION;

-- Add is_admin column with default false
ALTER TABLE users ADD COLUMN is_admin BOOLEAN NOT NULL DEFAULT FALSE;

-- Create index for admin users
CREATE INDEX IF NOT EXISTS idx_users_is_admin ON users(is_admin);

COMMIT;

PRAGMA foreign_keys=on;