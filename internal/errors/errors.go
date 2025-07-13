package errors

import (
	"literary-lions/internal/ui"
	"log"
	"net/http"
)

type HTTPError struct {
	Code    int    `json:"code"`    // HTTP status code
	Message string `json:"message"` // User-friendly message
	Err     error  `json:"-"`       // Internal error (for logging)
}

func (e *HTTPError) Error() string {
	return e.Message
}

func NewHTTPError(code int, message string, err error) *HTTPError {
	return &HTTPError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// HandleError renders appropriate error responses
func HandleError(w http.ResponseWriter, err error) {
	httpErr, ok := err.(*HTTPError)
	if !ok {
		httpErr = NewHTTPError(http.StatusInternalServerError, "Internal Server Error", err)
	}

	log.Printf("Error: %v (Status: %d)", httpErr.Err, httpErr.Code)
	w.WriteHeader(httpErr.Code)
	ui.Render(w, "error", map[string]interface{}{
		"Title":	"Error",
		"Code":    httpErr.Code,
		"Message": httpErr.Message,
	})
}