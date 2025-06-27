package router

import (
	"literary-lions/internal/auth"
	"literary-lions/internal/forum"
	"literary-lions/internal/middleware"
	"net/http"
)

// RegisterRoutes maps all application routes and attaches middleware.
func RegisterRoutes(mux *http.ServeMux) {
	// --- Public Routes ---
	mux.HandleFunc("/register", auth.RegisterHandler)
	mux.HandleFunc("/login", auth.LoginHandler)
	mux.HandleFunc("/logout", auth.LogoutHandler)

	mux.HandleFunc("/posts", forum.ListPostsHandler)
	mux.HandleFunc("/posts/", forum.PostDetailHandler) // need actual implementation
	mux.HandleFunc("/verify", auth.VerifyEmailHandler)
	mux.HandleFunc("/forgot-password", auth.ForgotPasswordHandler)
	mux.HandleFunc("/reset-password", auth.ResetPasswordHandler)

	// --- Protected Routes ---
	mux.Handle("/posts/create", middleware.AuthMiddleware(http.HandlerFunc(forum.CreatePostHandler)))
	mux.Handle("/posts/comment", middleware.AuthMiddleware(http.HandlerFunc(forum.AddCommentHandler)))  // need actual implementation
	mux.Handle("/posts/{postID}/like", middleware.AuthMiddleware(http.HandlerFunc(forum.LikePostHandler)))  // need actual implementation
	mux.Handle("/posts/{postID}/dislike", middleware.AuthMiddleware(http.HandlerFunc(forum.DislikePostHandler)))  // need actual implementation
	mux.Handle("/comments/{commentID}/like", middleware.AuthMiddleware(http.HandlerFunc(forum.LikeCommentHandler)))  // need actual implementation
	mux.Handle("/comments/{commentID}/dislike", middleware.AuthMiddleware(http.HandlerFunc(forum.DislikeCommentHandler)))  // need actual implementation
	mux.Handle("/profile", middleware.AuthMiddleware(http.HandlerFunc(forum.ProfileHandler))) // need actual implementation

	// --- Static Files ---
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		fs.ServeHTTP(w, r)
	})))

	// --- Catch-all route for 404 errors ---
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" {
			middleware.NotFoundHandler().ServeHTTP(w, r)
		} else {
			auth.HomeHandler(w, r)  
		}
	})
}