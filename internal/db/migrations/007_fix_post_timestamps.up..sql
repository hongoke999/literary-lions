PRAGMA foreign_keys=off;

BEGIN TRANSACTION;

-- Update all posts with invalid updated_at to NULL
UPDATE posts SET updated_at = NULL 
WHERE updated_at = '0000-00-00 00:00:00' 
   OR updated_at = ''
   OR updated_at IS NULL
   OR typeof(updated_at) != 'text';

-- For posts that have been updated but have NULL updated_at, set to created_at
UPDATE posts SET updated_at = created_at 
WHERE status = 'published' 
  AND updated_at IS NULL 
  AND created_at IS NOT NULL;

COMMIT;

PRAGMA foreign_keys=on;