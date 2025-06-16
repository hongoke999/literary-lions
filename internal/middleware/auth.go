package middleware

// Ensures that a user is logged in before accessing protected routes like creating posts or comments
import (
	"literary-lions/internal/auth"
	"net/http"
)

func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if auth.UserIDFromRequest(r) == 0 {
            http.Redirect(w, r, "/login", http.StatusSeeOther)
            return
        }
        next.ServeHTTP(w, r)
    }
}
