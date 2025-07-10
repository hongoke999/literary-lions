package db

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
    "fmt"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var DB *sql.DB

// Connect and initialize DB
func InitDB() error {
    dbPath := os.Getenv("DB_PATH")
    if dbPath == "" {
        dbPath = "./literary-lions.db"
    }

    // Ensure directory exists
    if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
        return fmt.Errorf("failed to create database directory: %v", err)
    }

    // Open or create database file
    var err error
    DB, err = sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=ON")
    if err != nil {
        return fmt.Errorf("failed to open DB: %v", err)
    }

    // Set connection pool settings
    DB.SetMaxOpenConns(25)
    DB.SetMaxIdleConns(25)
    DB.SetConnMaxLifetime(5 * time.Minute)

    // Verify connection
    if err := DB.Ping(); err != nil {
        return fmt.Errorf("database ping failed: %v", err)
    }

    if err := createMigrationsTable(); err != nil {
        return fmt.Errorf("failed to create migrations table: %v", err)
    }

    if err := verifyTables(); err != nil {
        log.Printf("Creating missing tables...")
        return runInitialSchema()
    }

    return nil
}

func verifyTables() error {
    // Check for one table from each major group to verify schema
    _, err := DB.Exec("SELECT 1 FROM users LIMIT 1")
    if err != nil {
        return err
    }
    _, err = DB.Exec("SELECT 1 FROM posts LIMIT 1")
    if err != nil {
        return err
    }
    _, err = DB.Exec("SELECT 1 FROM sessions LIMIT 1")
    return err
}

func runInitialSchema() error {
    // Read the initial schema from your 000_init.up.sql file
    content, err := os.ReadFile("migrations/000_init.up.sql")
    if err != nil {
        return fmt.Errorf("failed to read initial schema: %v", err)
    }
    
    _, err = DB.Exec(string(content))
    if err != nil {
        return fmt.Errorf("failed to execute initial schema: %v", err)
    }
    return nil
}

// Track which migrations have been applied
func createMigrationsTable() error {
    _, err := DB.Exec(`
        CREATE TABLE IF NOT EXISTS migrations (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            filename TEXT UNIQUE,
            applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );
    `)
    if err != nil {
        return fmt.Errorf("could not create migrations table: %v", err)
    }
    return nil
}

// Apply all new migrations from folder
func RunMigrations(dir string) error {
    files, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
    if err != nil {
        return fmt.Errorf("failed to read migration files: %v", err)
    }

    sort.Strings(files) // ensure in order

    tx, err := DB.Begin()
    if err != nil {
        return fmt.Errorf("failed to begin transaction: %v", err)
    }
    defer tx.Rollback()

    for _, file := range files {
        if isApplied(file) {
            continue
        }

        log.Printf("Applying migration: %s", filepath.Base(file))
        content, err := os.ReadFile(file)
        if err != nil {
            return fmt.Errorf("failed to read %s: %v", file, err)
        }

        if _, err := tx.Exec(string(content)); err != nil {
            return fmt.Errorf("failed to apply migration %s: %v", file, err)
        }

        if err := recordMigration(tx, file); err != nil {
            return fmt.Errorf("failed to record migration: %v", err)
        }
    }

    return tx.Commit()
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

// Update this function to handle both cases
func recordMigration(tx *sql.Tx, file string) error {
	_, err := tx.Exec("INSERT INTO migrations (filename) VALUES (?)", filepath.Base(file))
	return err
}

// Keep the original version for backward compatibility
func recordMigrationSimple(file string) error {
	_, err := DB.Exec("INSERT INTO migrations (filename) VALUES (?)", filepath.Base(file))
	return err
}

func EnsureAdminUserExists() {
    // Get admin credentials from environment variables
    adminEmail := os.Getenv("ADMIN_EMAIL")
    adminUsername := os.Getenv("ADMIN_USERNAME")
    adminPassword := os.Getenv("ADMIN_PASSWORD")

    // If no env vars set, use defaults (only for development!)
    if adminEmail == "" || adminUsername == "" || adminPassword == "" {
        log.Println("WARNING: Admin credentials not set in environment")
        return
    }

    // Hash the password
    hashedPassword, err := HashPassword(adminPassword)
    if err != nil {
        log.Printf("Failed to hash admin password: %v", err)
        return
    }

    // Check if admin exists
    var adminCount int
    err = DB.QueryRow("SELECT COUNT(*) FROM users WHERE is_admin = TRUE").Scan(&adminCount)
    if err != nil {
        log.Printf("Failed to check admin users: %v", err)
        return
    }

    if adminCount == 0 {
        log.Println("Creating admin user...")
        _, err = DB.Exec(`
            INSERT INTO users (email, username, password_hash, is_admin, is_verified)
            VALUES (?, ?, ?, TRUE, TRUE)
            ON CONFLICT(email) DO UPDATE SET 
                username = excluded.username,
                password_hash = excluded.password_hash,
                is_admin = TRUE,
                is_verified = TRUE`,
            adminEmail,
            adminUsername,
            hashedPassword,
        )
        if err != nil {
            log.Printf("Failed to create admin user: %v", err)
        } else {
            log.Println("Admin user created successfully")
        }
    }
}

func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    return string(bytes), err
}
