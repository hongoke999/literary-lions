package middleware

import (
	"log"
	"net/http"
	"time"
)

// func WithLogger(h http.Handler) http.Handler {
//     return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//         log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL.Path)
//         h.ServeHTTP(w, r)
//     })
// }


type statusRecorder struct {
    http.ResponseWriter
    status int
}

func (rec *statusRecorder) WriteHeader(code int) {
    rec.status = code
    // rec.ResponseWriter.WriteHeader(code)
}

// LoggerMiddleware logs HTTP method, path, status code, and duration
func LoggerMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

        next.ServeHTTP(recorder, r)

        duration := time.Since(start)
        log.Printf("[%s] %s %d %s", r.Method, r.URL.Path, recorder.status, duration)
    })
}



/*
	Logs each HTTP request with useful info:

			Method, Path, Status Code, Duration

	Helps in debugging and monitoring activity.
*/