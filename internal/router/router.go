package router

import (
	"literary-lions/internal/auth"
	"literary-lions/internal/forum"
	"literary-lions/internal/middleware"
	"log"
	"net/http"
)

// RegisterRoutes maps all application routes and attaches middleware.
func RegisterRoutes(mux *http.ServeMux) {

		// --- Public Routes ---
		mux.HandleFunc("/register", auth.RegisterHandler)
		mux.HandleFunc("/login", auth.LoginHandler)
		mux.HandleFunc("/logout", auth.LogoutHandler)
		mux.HandleFunc("/posts", forum.ListPostsHandler)
	
    // --- Protected Routes ---
    mux.Handle("/posts/create", middleware.AuthMiddleware(http.HandlerFunc(forum.CreatePostHandler)))
    mux.Handle("/posts/comment", middleware.AuthMiddleware(http.HandlerFunc(forum.AddCommentHandler)))
    mux.Handle("/like", middleware.AuthMiddleware(http.HandlerFunc(forum.LikeHandler)))

		// --- Static Files ---
		fs := http.FileServer(http.Dir("static"))
		mux.Handle("/static/", http.StripPrefix("/static/", fs))
	
		// --- Home Redirect ---
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			log.Println("Root handler called")
			userID := auth.UserIDFromRequest(r)
			log.Printf("User ID from request: %d", userID)
			http.Redirect(w, r, "/posts", http.StatusSeeOther)
	})

    // --- Custom 404 fallback (catch-all) ---
    mux.Handle("/404", middleware.NotFoundHandler())
}
