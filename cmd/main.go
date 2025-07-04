package main

import (
	"flag"
	"fmt"
	"literary-lions/internal/auth"
	"literary-lions/internal/db"
	"literary-lions/internal/middleware"
	"literary-lions/internal/router"
	"log"
	"net/http"
)

func main() {
	var (
		migrate       = flag.Bool("migrate", false, "Run all pending DB migrations")
		rollback      = flag.Bool("rollback", false, "Rollback the last applied migration")
		dbPath        = flag.String("db", "internal/db/forum.db", "Path to SQLite database file")
		migrationsDir = flag.String("migrations", "internal/db/migrations", "Path to migration files")
	)
	flag.Parse()

	db.InitDB(*dbPath)

	switch {
	case *migrate:
		fmt.Println("Running migrations...")
		db.RunMigrations(*migrationsDir)
		return
	case *rollback:
		fmt.Println("Rolling back last migration...")
		db.RollbackLastMigration(*migrationsDir)
		return
	case *seed:
		fmt.Println("Seeding dummy data...")
		db.SeedDummyData()
		return
	default:
		// Initialize routes
		mux := http.NewServeMux()
		router.RegisterRoutes(mux)

		// Create middleware chain
		handler := middleware.ErrorHandlerMiddleware(mux)  // Handles errors and panics
		handler = middleware.LoggerMiddleware(handler)    // Logs requests

		log.Println("Server started at :8080")
		err := http.ListenAndServe(":8080", handler)
		if err != nil {
			log.Fatal(err)
		}

		go auth.CleanupSessions()
	}
}