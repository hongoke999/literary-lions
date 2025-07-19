package main

import (
	"flag"
	"fmt"
	"literary-lions/internal/auth"
	"literary-lions/internal/db"
	"literary-lions/internal/middleware"
	"literary-lions/internal/router"
	"literary-lions/internal/ui"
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
		dbPath        = flag.String("db", "internal/db/forum.db", "Path to SQLite database file")
		migrationsDir = flag.String("migrations", "internal/db/migrations", "Path to migration files")
		debug		  = flag.Bool("debug", false, "Enable debug logging (e.g., request logs)")
	)
	flag.Parse()

	// Initialize DB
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
	default:
		// Load HTML templates once at startup
		ui.LoadTemplates()

		// Setup routes
		mux := http.NewServeMux()
		router.RegisterRoutes(mux)

		// ✅ Wrap mux to detect real 404s
/* 		wrappedMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handler, pattern := mux.Handler(r)
			if pattern == "" {
				// No matching route: real 404
				middleware.NotFoundHandler().ServeHTTP(w, r)
				return
			}
			// Route matched: forward to it
			handler.ServeHTTP(w, r)
		}) */

		wrappedMux := middleware.ErrorHandlerMiddleware(mux)

		// Wrap with middleware
		handler := middleware.ErrorHandlerMiddleware(wrappedMux)
		if *debug {
			handler = middleware.LoggerMiddleware(handler)
		}
		
		// Start background session cleanup
		go auth.CleanupSessions()

		// Start server
		log.Println("Server started at :8080")
		if err := http.ListenAndServe(":8080", handler); err != nil {
			log.Fatal(err)
		}
	}
}
