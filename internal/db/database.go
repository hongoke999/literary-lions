package db

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// Connect and initialize DB
func InitDB(path string) {
    var err error
    DB, err = sql.Open("sqlite3", path)
    if err != nil {
        log.Fatal("Failed to open DB:", err)
    }

    if err := DB.Ping(); err != nil {
        log.Fatal("Ping failed:", err)
    }

    createMigrationsTable()
}

// Track which migrations have been applied
func createMigrationsTable() {
    _, err := DB.Exec(`
        CREATE TABLE IF NOT EXISTS migrations (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            filename TEXT UNIQUE,
            applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );
    `)
    if err != nil {
        log.Fatal("Could not create migrations table:", err)
    }
}

// Apply all new migrations from folder
func RunMigrations(dir string) {
    files, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
    if err != nil {
        log.Fatal("Failed to read migration files:", err)
    }

    sort.Strings(files) // ensure in order

    for _, file := range files {
        if isApplied(file) {
            continue
        }

        log.Printf("Applying migration: %s", filepath.Base(file))
        content, err := os.ReadFile(file)
        if err != nil {
            log.Fatalf("Failed to read %s: %v", file, err)
        }

        if _, err := DB.Exec(string(content)); err != nil {
            log.Fatalf("Failed to apply migration %s: %v", file, err)
        }

        recordMigration(file)
    }
}

// Rollback the last applied migration
func RollbackLastMigration(dir string) {
    row := DB.QueryRow("SELECT filename FROM migrations ORDER BY id DESC LIMIT 1")
    var last string
    if err := row.Scan(&last); err != nil {
        log.Println("No migration to rollback.")
        return
    }

    base := strings.TrimSuffix(last, ".up.sql")
    down := filepath.Join(dir, base+".down.sql")

    log.Printf("Rolling back: %s", down)
    content, err := os.ReadFile(down)
    if err != nil {
        log.Fatalf("Cannot read rollback script: %v", err)
    }

    if _, err := DB.Exec(string(content)); err != nil {
        log.Fatalf("Rollback failed: %v", err)
    }

    _, _ = DB.Exec("DELETE FROM migrations WHERE filename = ?", last)
    log.Printf("Rollback of %s successful", last)
}

func isApplied(file string) bool {
    row := DB.QueryRow("SELECT COUNT(*) FROM migrations WHERE filename = ?", filepath.Base(file))
    var count int
    _ = row.Scan(&count)
    return count > 0
}

func recordMigration(file string) {
    _, _ = DB.Exec("INSERT INTO migrations (filename) VALUES (?)", filepath.Base(file))
}





/*
	Database Connection Initialization
	Loading Schema
	Provide Global Access to DB
	Database Cleanup
*/