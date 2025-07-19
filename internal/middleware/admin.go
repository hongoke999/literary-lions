package middleware

import (
	"literary-lions/internal/errors"
	"literary-lions/internal/models"
	"net/http"
)

/* func AdminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := GetUserIDFromContext(r)
		if userID == 0 {
			errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
			return
		}

		isAdmin, err := models.IsUserAdmin(userID)
		if  !isAdmin {
			errors.HandleError(w, errors.NewHTTPError(http.StatusForbidden, "Forbidden - Admin access required", nil))
			return
		} else if err != nil{
			errors.HandleError(w, errors.NewHTTPError(http.StatusForbidden, "Forbidden - Admin access required", err))
			return
		}

		next.ServeHTTP(w, r)
	})
} */

func AdminMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        userID := GetUserIDFromContext(r)
        if userID == 0 {
            errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
            return
        }

        isAdmin, err := models.IsUserAdmin(userID)
        if err != nil || !isAdmin {
            status := http.StatusForbidden
            if err != nil {
                status = http.StatusInternalServerError
            }
            errors.HandleError(w, errors.NewHTTPError(status, "Forbidden - Admin access required", err))
            return
        }

        next.ServeHTTP(w, r)
    })
}