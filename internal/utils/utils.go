package utils

import (
	"fmt"
	"literary-lions/internal/auth"
	"literary-lions/internal/models"
	"net/http"
)

func AddUserGreetingToData(data map[string]interface{}, r *http.Request) {
	if auth.IsAuthenticated(r) {
		userID := auth.UserIDFromRequest(r)
		user, err := models.GetUserByID(userID)
		if err == nil {
			data["Username"] = fmt.Sprintf("%v!", user.Username)
		}
	}
}