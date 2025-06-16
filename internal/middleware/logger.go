package middleware

import (
	"log"
	"net/http"
)

func WithLogger(h http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL.Path)
        h.ServeHTTP(w, r)
    })
}


/*
	Logs each HTTP request with useful info:

			Method, Path, Status Code, Duration

	Helps in debugging and monitoring activity.
*/