package contextutil

import (
	"net/http"
)

type contextKey string

type FlashData struct {
	Message string
	Type    string
}

const FlashKey contextKey = "flashMessage"

// GetFlashFromContext retrieves the flash message from the request context.
func GetFlashFromContext(r *http.Request) (string, string) {
    if flash, ok := r.Context().Value(FlashKey).(FlashData); ok {
        return flash.Message, flash.Type
    }
    return "", ""
}