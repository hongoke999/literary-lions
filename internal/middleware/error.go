package middleware

import (
	"literary-lions/internal/ui"
	"log"
	"net/http"
	"runtime/debug"
)

// RecoverMiddleware catches panics and responds with a 500 error.
func RecoverMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if err := recover(); err != nil {
                log.Printf("PANIC: %v\n%s", err, debug.Stack())
                RenderServerError(w)
            }
        }()
        next.ServeHTTP(w, r)
    })
}

// NotFoundHandler returns a custom 404 response.
func NotFoundHandler() http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusNotFound)
        ui.Render(w, "error.html", map[string]any{
            "Code":    404,
            "Message": "Page not found",
        })
    })
}

// RenderServerError renders a 500 error template.
func RenderServerError(w http.ResponseWriter) {
    w.WriteHeader(http.StatusInternalServerError)
    ui.Render(w, "error.html", map[string]any{
        "Code":    500,
        "Message": "Something went wrong. We're working on it.",
    })
}


/*
	Prevents the server from crashing due to unhandled panics.

	Returns proper HTTP 4XX/5XX responses.

	Gracefully renders error pages or logs problems.
*/