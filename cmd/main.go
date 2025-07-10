package main

import (
	"flag"
	"os"
	"literary-lions/internal/auth"
	"literary-lions/internal/db"
	"literary-lions/internal/middleware"
	"literary-lions/internal/router"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
    err := godotenv.Load()
    if err != nil {
        log.Println("Warning: No .env file found - using defaults")
    }

    var (
        migrate       = flag.Bool("migrate", false, "Run all pending DB migrations")
        rollback      = flag.Bool("rollback", false, "Rollback the last applied migration")
        migrationsDir = flag.String("migrations", "migrations", "Path to migration files")
    )
    flag.Parse()

    // Initialize database
    if err := db.InitDB(); err != nil {
        log.Fatalf("Failed to initialize database: %v", err)
    }

    // Always run migrations in production
    if os.Getenv("APP_ENV") == "production" || *migrate {
        log.Println("Running migrations...")
        if err := db.RunMigrations(*migrationsDir); err != nil {
            log.Fatalf("Migrations failed: %v", err)
        }
        db.EnsureAdminUserExists()
    }

    if *rollback {
        log.Println("Rolling back last migration...")
        db.RollbackLastMigration(*migrationsDir)
        return
    }

    // Initialize routes
    mux := http.NewServeMux()
    router.RegisterRoutes(mux)

    // Create middleware chain
    handler := middleware.ErrorHandlerMiddleware(mux)
    handler = middleware.LoggerMiddleware(handler)

    log.Println("Server started at :8080")
    go auth.CleanupSessions()
    log.Fatal(http.ListenAndServe(":8080", handler))
}