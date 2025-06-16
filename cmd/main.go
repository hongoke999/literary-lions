package main

import (
	"flag"
	"fmt"
	"literary-lions/internal/auth"
	"literary-lions/internal/db"
	"literary-lions/internal/forum"
	"literary-lions/internal/middleware"
	"log"
	"net/http"
)

func main() {
	var (
		migrate   = flag.Bool("migrate", false, "Run all pending DB migrations")
		rollback  = flag.Bool("rollback", false, "Rollback the last applied migration")
		dbPath    = flag.String("db", "../internal/db/forum.db", "Path to SQLite database file")
		migrationsDir = flag.String("migrations", "../internal/db/migrations", "Path to migration files")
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
	default:
		// Initialize routes, handlers, templates, etc. here
		mux := http.NewServeMux()
	
		// Auth routes
		mux.HandleFunc("/register", auth.RegisterHandler)
		mux.HandleFunc("/login", auth.LoginHandler)
		mux.HandleFunc("/logout", auth.LogoutHandler)
	
		// Post routes
		mux.HandleFunc("/posts", forum.ListPostsHandler)
		mux.HandleFunc("/posts/create", middleware.RequireAuth(forum.CreatePostHandler))
		mux.HandleFunc("/posts/comment", middleware.RequireAuth(forum.AddCommentHandler))
		mux.HandleFunc("/like", middleware.RequireAuth(forum.LikeHandler))
	
		// Static files
		fs := http.FileServer(http.Dir("static"))
		mux.Handle("/static/", http.StripPrefix("/static/", fs))
	
		// Home redirect
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/posts", http.StatusSeeOther)
		})
	
		log.Println("Server started at :8080")
		err := http.ListenAndServe(":8080", middleware.WithLogger(mux))
		if err != nil {
			log.Fatal(err)
		}
	}
}