package middleware

import (
	"context"
	"literary-lions/internal/auth"
	"literary-lions/internal/contextutil"
	"literary-lions/internal/ui"
	"net/http"
	"strings"
)

type contextKey string

const (
	userKey         contextKey = "userID"
	authKey         contextKey = "isAuthenticated"
)

// AuthMiddleware that checks authentication and adds both userID and isAuthenticated to context
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := auth.UserIDFromRequest(r)
		isAuthenticated := userID != 0

		// Create new context with both values
		ctx := r.Context()
		ctx = context.WithValue(ctx, userKey, userID)
		ctx = context.WithValue(ctx, authKey, isAuthenticated)

		// For protected routes, still redirect if not authenticated
		if requiresAuth(r) && !isAuthenticated {
			ui.Render(w, "login", map[string]interface{}{
				"ShowLoginModal": true,
				"Flash": "Log in to access this feature",
				"FlashType": "error",
				"Title": "Login",
				"DontShowCloseButton": true,
				"Layout": "login",
			})
			return
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Helper to determine if the current route requires authentication
func requiresAuth(r *http.Request) bool {
	protectedRoutes := map[string]bool{
		// Posts
		"/posts/create":              true,
		"/posts/comment":             true,
		"/posts/edit/":               true,
		"/posts/delete/":             true,
		"/posts/restore/":            true,
		"/posts/delete-permanently/": true,

		// Post Reactions
		"/posts/like/":    true,
		"/posts/dislike/": true,

		// Comments
		"/comments/edit/":   true,
		"/comments/delete/": true,

		// Comment Reactions
		"/comments/like/":    true,
		"/comments/dislike/": true,

		// Profile
		"/profile":         true,
		"/profile/update":  true,
	}
	
	for prefix := range protectedRoutes {
		if strings.HasPrefix(r.URL.Path, prefix) {
			return true
		}
	}
	return false
}


// Existing GetUserIDFromContext remains the same
func GetUserIDFromContext(r *http.Request) int {
	if id, ok := r.Context().Value(userKey).(int); ok {
		return id
	}
	return 0
}

// New helper function to check auth status
func IsAuthenticatedFromContext(r *http.Request) bool {
	if auth, ok := r.Context().Value(authKey).(bool); ok {
		return auth
	}
	return false
}

// FlashMiddleware reads the flash message cookie, clears it,
// and adds the message to the request context for handlers/templates.
func FlashMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        msg, msgType := auth.GetFlashMessage(w, r)
        flash := contextutil.FlashData{Message: msg, Type: msgType}
        ctx := context.WithValue(r.Context(), contextutil.FlashKey, flash)
        r = r.WithContext(ctx)
        next.ServeHTTP(w, r)
    })
}

