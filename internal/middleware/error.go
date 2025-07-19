package middleware

import (
	"literary-lions/internal/errors"
	"log"
	"net/http"
	"runtime/debug"
)

// ErrorHandlerMiddleware wraps handlers and centralizes error handling
func ErrorHandlerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				// Convert recovered value to error message
				var errMsg string
				switch v := recovered.(type) {
          case error:
              errMsg = v.Error()
          case string:
              errMsg = v
          default:
              errMsg = "unknown panic occurred"
				}

				// Log the panic details
				log.Println(
					"PANIC:", r.Method, r.URL.Path,
					"\nError:", errMsg,
					"\nStack Trace:\n"+string(debug.Stack()),
				)

				// Create HTTP error response without fmt package
				httpErr := &errors.HTTPError{
					Code:    http.StatusInternalServerError,
					Message: "Something went wrong. We're working on it.",
					Err:     errorString(errMsg), // Use our custom error type
				}

				errors.HandleError(w, httpErr)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

type errorString string

func (e errorString) Error() string {
	return string(e)
}

// NotFoundHandler returns a custom 404 response.
/* func NotFoundHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		errors.HandleError(w, errors.NewHTTPError(
			http.StatusNotFound,
			"The page you requested could not be found",
			nil,
		))
	})
} */

func NotFoundHandler() http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusNotFound)  // Explicitly set 404
        errors.HandleError(w, errors.NewHTTPError(
            http.StatusNotFound,
            "The page you requested could not be found",
            nil,
        ))
    })
}