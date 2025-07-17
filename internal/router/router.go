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
	mux.Handle("/register", middleware.FlashMiddleware(http.HandlerFunc(auth.RegisterHandler)))
	mux.Handle("/login", middleware.FlashMiddleware(http.HandlerFunc(auth.LoginHandler)))
	mux.Handle("/logout", middleware.FlashMiddleware(http.HandlerFunc(auth.LogoutHandler)))
	mux.Handle("/verify", middleware.FlashMiddleware(http.HandlerFunc(auth.VerifyEmailHandler)))
	mux.Handle("/resend-verification", middleware.FlashMiddleware(http.HandlerFunc(auth.ResendVerificationHandler)))
	mux.Handle("/forgot-password", middleware.FlashMiddleware(http.HandlerFunc(auth.ForgotPasswordHandler)))
	mux.Handle("/reset-password", middleware.FlashMiddleware(http.HandlerFunc(auth.ResetPasswordHandler)))
	mux.Handle("/search", middleware.FlashMiddleware(http.HandlerFunc(forum.SearchHandler)))

	mux.Handle("/posts", middleware.FlashMiddleware(http.HandlerFunc(forum.ListPostsHandler)))
	mux.Handle("/posts/", middleware.FlashMiddleware(http.HandlerFunc(forum.PostDetailHandler))) // handles /posts/{id}

	// --- Protected Routes ---
	mux.Handle("/posts/create", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.CreatePostHandler))))
	mux.Handle("/posts/edit/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.EditPostHandler))))
	mux.Handle("/posts/delete/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.DeletePostHandler))))
	mux.Handle("/posts/restore/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.RestorePostHandler))))
	mux.Handle("/posts/delete-permanently/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.DeletePermanentlyHandler))))
	mux.Handle("/posts/comment", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.AddCommentHandler))))

	mux.Handle("/posts/like/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.LikePostHandler))))
	mux.Handle("/posts/dislike/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.DislikePostHandler))))
	mux.Handle("/posts/report/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.ReportPostHandler))))
	mux.Handle("/comments/like/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.LikeCommentHandler))))
	mux.Handle("/comments/dislike/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.DislikeCommentHandler))))
	mux.Handle("/comments/report/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.ReportCommentHandler))))
	mux.Handle("/comments/edit/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.EditCommentHandler))))
	mux.Handle("/comments/delete/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.DeleteCommentHandler))))

	mux.Handle("/profile/", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.ProfileRouterHandler))))
	mux.Handle("/profile", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			forum.ProfileHandler(w, r, nil)
		},
	))))
	mux.Handle("/profile/update", middleware.FlashMiddleware(middleware.AuthMiddleware(http.HandlerFunc(forum.UpdateProfileHandler))))

	// Admin routes
	mux.Handle("/admin", middleware.FlashMiddleware(middleware.AuthMiddleware(middleware.AdminMiddleware(http.HandlerFunc(auth.AdminDashboard)))))
	mux.Handle("/admin/user/delete", middleware.FlashMiddleware(middleware.AuthMiddleware(middleware.AdminMiddleware(http.HandlerFunc(auth.HandleDeleteUser)))))
	mux.Handle("/admin/user/set-admin", middleware.FlashMiddleware(middleware.AuthMiddleware(middleware.AdminMiddleware(http.HandlerFunc(auth.HandleMakeAdmin)))))
	mux.Handle("/admin/category/create", middleware.FlashMiddleware(middleware.AuthMiddleware(middleware.AdminMiddleware(http.HandlerFunc(auth.HandleCreateCategory)))))
	mux.Handle("/admin/category/delete", middleware.FlashMiddleware(middleware.AuthMiddleware(middleware.AdminMiddleware(http.HandlerFunc(auth.HandleDeleteCategory)))))

	// --- Static Files ---
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		fs.ServeHTTP(w, r)
	})))

	mux.Handle("/favicon.ico", http.StripPrefix("/",
	http.FileServer(http.Dir("static"))))

		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			middleware.NotFoundHandler().ServeHTTP(w, r)
			return
		} 
			handler := middleware.FlashMiddleware(http.HandlerFunc(forum.ListPostsHandler))
			handler.ServeHTTP(w, r)
	})
}