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
	mux.HandleFunc("/posts/{id}", forum.PostDetailHandler)
	mux.HandleFunc("/verify", auth.VerifyEmailHandler)
	mux.HandleFunc("/forgot-password", auth.ForgotPasswordHandler)
	mux.HandleFunc("/reset-password", auth.ResetPasswordHandler)
	mux.Handle("/profile/", http.HandlerFunc(forum.ViewProfileHandler)) 
	mux.HandleFunc("/search", forum.SearchHandler)

	// --- Protected Routes ---
	mux.Handle("/posts/create", middleware.AuthMiddleware(http.HandlerFunc(forum.CreatePostHandler)))
	mux.Handle("/posts/edit/", middleware.AuthMiddleware(http.HandlerFunc(forum.EditPostHandler)))
	mux.Handle("/posts/delete/", middleware.AuthMiddleware(http.HandlerFunc(forum.DeletePostHandler)))
	mux.Handle("/posts/restore/", middleware.AuthMiddleware(http.HandlerFunc(forum.RestorePostHandler)))
	mux.Handle("/posts/delete-permanently/", middleware.AuthMiddleware(http.HandlerFunc(forum.DeletePermanentlyHandler)))
	mux.Handle("/posts/comment", middleware.AuthMiddleware(http.HandlerFunc(forum.AddCommentHandler)))
	
	mux.Handle("/posts/like/", middleware.AuthMiddleware(http.HandlerFunc(forum.LikePostHandler)))
	mux.Handle("/posts/dislike/", middleware.AuthMiddleware(http.HandlerFunc(forum.DislikePostHandler)))
	mux.Handle("/comments/like/", middleware.AuthMiddleware(http.HandlerFunc(forum.LikeCommentHandler)))
	mux.Handle("/comments/dislike/", middleware.AuthMiddleware(http.HandlerFunc(forum.DislikeCommentHandler)))
	mux.Handle("/comments/edit/", middleware.AuthMiddleware(http.HandlerFunc(forum.EditCommentHandler)))
	mux.Handle("/comments/delete/", middleware.AuthMiddleware(http.HandlerFunc(forum.DeleteCommentHandler)))

	mux.Handle("/profile", middleware.AuthMiddleware(http.HandlerFunc(forum.MyProfileHandler)))
	mux.Handle("/profile/edit", middleware.AuthMiddleware(http.HandlerFunc(forum.EditProfileHandler)))
	mux.Handle("/profile/update", middleware.AuthMiddleware(http.HandlerFunc(forum.UpdateProfileHandler)))

	// Add these to your protected routes
mux.Handle("/admin", middleware.AuthMiddleware(middleware.AdminMiddleware(http.HandlerFunc(auth.AdminDashboard))))
mux.Handle("/admin/user/delete", middleware.AuthMiddleware(middleware.AdminMiddleware(http.HandlerFunc(auth.HandleDeleteUser))))
mux.Handle("/admin/user/set-admin", middleware.AuthMiddleware(middleware.AdminMiddleware(http.HandlerFunc(auth.HandleMakeAdmin))))
mux.Handle("/admin/category/create", middleware.AuthMiddleware(middleware.AdminMiddleware(http.HandlerFunc(auth.HandleCreateCategory))))
mux.Handle("/admin/category/delete", middleware.AuthMiddleware(middleware.AdminMiddleware(http.HandlerFunc(auth.HandleDeleteCategory))))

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