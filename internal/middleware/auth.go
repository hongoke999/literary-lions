// package middleware

// Ensures that a user is logged in before accessing protected routes like creating posts or comments
// import (
// 	"context"
// 	"literary-lions/internal/auth"
// 	"net/http"
// )

// func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
//     return func(w http.ResponseWriter, r *http.Request) {
//         if auth.UserIDFromRequest(r) == 0 {
//             http.Redirect(w, r, "/login", http.StatusSeeOther)
//             return
//         }
//         next.ServeHTTP(w, r)
//     }
// }

// type contextKey string

// const userKey contextKey = "userID"

// // AuthMiddleware ensures the user is logged in.
// func AuthMiddleware(next http.Handler) http.Handler {
//     return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//         userID := auth.UserIDFromRequest(r)
//         if userID == 0 {
//             http.Redirect(w, r, "/login", http.StatusSeeOther)
//             return
//         }

//         ctx := context.WithValue(r.Context(), userKey, userID)
//         next.ServeHTTP(w, r.WithContext(ctx))
//     })
// }

// GetUserIDFromContext retrieves the logged-in user ID from request context.
// func GetUserIDFromContext(r *http.Request) int {
//     if id, ok := r.Context().Value(userKey).(int); ok {
//         return id
//     }
//     return 0
// }

/* package middleware

import (
	"context"
	"literary-lions/internal/auth"
	"net/http"
)

type contextKey string

const userKey contextKey = "userID"

func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        userID := auth.UserIDFromRequest(r)
        if userID == 0 {
            http.Redirect(w, r, "/login", http.StatusSeeOther)
            return
        }

        ctx := context.WithValue(r.Context(), userKey, userID)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func GetUserIDFromContext(r *http.Request) int {
    if id, ok := r.Context().Value(userKey).(int); ok {
        return id
    }
    return 0
} */

package middleware

import (
	"context"
	"literary-lions/internal/auth"
	"literary-lions/internal/ui"
	"net/http"
)

type contextKey string

const (
	userKey         contextKey = "userID"
	authKey         contextKey = "isAuthenticated"
)

// Updated AuthMiddleware that checks authentication and adds both userID and isAuthenticated to context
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
			// http.Redirect(w, r, "/login", http.StatusSeeOther)
            ui.Render(w, "login.html", nil)
			return
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Helper to determine if the current route requires authentication
func requiresAuth(r *http.Request) bool {
	// List your protected routes here
	protectedRoutes := map[string]bool{
		"/posts/create":  true,
		"/posts/comment": true,
		"/like":         true,
	}
	return protectedRoutes[r.URL.Path]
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

