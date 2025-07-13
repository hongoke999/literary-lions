package auth

import (
	"net/http"
	"net/url"
    "strings"
)

// SetFlashMessage sets a flash message cookie on the HTTP response.
// The cookie is HTTP-only and lasts only for the next request.
func SetFlashMessage(w http.ResponseWriter, message, messageType string) {
    combined := url.QueryEscape(message + "|" + messageType)
    cookie := &http.Cookie{
        Name:     "flash_message",
        Value:    combined,
        Path:     "/",
        HttpOnly: true,
        MaxAge:   60,
        SameSite: http.SameSiteLaxMode,
    }
    http.SetCookie(w, cookie)
}

// GetFlashMessage retrieves the flash message from the request cookie,
// clears it by setting an expired cookie, and returns the unescaped message.
// Returns empty string if no flash message is found.
func GetFlashMessage(w http.ResponseWriter, r *http.Request) (string, string) {
    cookie, err := r.Cookie("flash_message")
    if err != nil {
        return "", ""
    }

    // Clear the cookie
    expired := &http.Cookie{
        Name:     "flash_message",
        Value:    "",
        Path:     "/",
        MaxAge:   -1,
        HttpOnly: true,
        SameSite: http.SameSiteLaxMode,
    }
    http.SetCookie(w, expired)

    decoded, err := url.QueryUnescape(cookie.Value)
    if err != nil || !strings.Contains(decoded, "|") {
        return decoded, "success" // default to success if not set
    }

    parts := strings.SplitN(decoded, "|", 2)
    return parts[0], parts[1]
}

