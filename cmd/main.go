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
		migrate   = flag.Bool("migrate", false, "Run all pending DB migrations")
		rollback  = flag.Bool("rollback", false, "Rollback the last applied migration")
		seed     = flag.Bool("seed", false, "Seed the DB with dummy data")
		dbPath    = flag.String("db", "internal/db/forum.db", "Path to SQLite database file")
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
		// Initialize routes, handlers, templates, etc. here
		mux := http.NewServeMux()
	
		router.RegisterRoutes(mux)

		// Wrap all routes in logger middleware
		// handler := middleware.LoggerMiddleware(
		// 	middleware.RecoverMiddleware(mux),
		// )
		
		handler := middleware.LoggerMiddleware(mux)

		log.Println("Server started at :8080")
		err := http.ListenAndServe(":8080", handler)
		if err != nil {
			log.Fatal(err)
		}

		go auth.CleanupSessions()
	}
}