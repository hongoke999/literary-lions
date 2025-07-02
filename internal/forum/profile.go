package forum

import (
	"literary-lions/internal/auth"
	"literary-lions/internal/db"
	"literary-lions/internal/middleware"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"net/http"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	// Get the logged-in user's ID
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Check if we're in edit mode
  editMode := r.URL.Query().Get("edit") == "true"

	// Get user data
	user, err := models.GetUserByID(userID)
	if err != nil {
		http.Error(w, "Failed to fetch user data", http.StatusInternalServerError)
		return
	}

	// Get user stats
	postCount, err := models.CountUserPosts(userID)
	if err != nil {
		http.Error(w, "Failed to fetch post count", http.StatusInternalServerError)
		return
	}

	commentCount, err := models.CountUserComments(userID)
	if err != nil {
		http.Error(w, "Failed to fetch comment count", http.StatusInternalServerError)
		return
	}

	likesReceived, err := models.CountUserReceivedLikes(userID)
	if err != nil {
		http.Error(w, "Failed to fetch likes count", http.StatusInternalServerError)
		return
	}

	// Get recent posts
	recentPosts, err := models.GetRecentUserPosts(userID, 5)
	if err != nil {
		http.Error(w, "Failed to fetch recent posts", http.StatusInternalServerError)
		return
	}

	// Get recent comments
	recentComments, err := models.GetRecentUserComments(userID, 5)
	if err != nil {
		http.Error(w, "Failed to fetch recent comments", http.StatusInternalServerError)
		return
	}

	// Get draft and trash counts
	draftCount, _ := models.CountUserDrafts(userID)
	trashCount, _ := models.CountUserTrash(userID)

	stats := map[string]interface{}{
		"PostCount":      postCount,
		"CommentCount":   commentCount,
		"LikesReceived":  likesReceived,
	}

	data := map[string]interface{}{
		"Title":          "User Profile",
		"User":           user,
		"Stats":          stats,
		"RecentPosts":    recentPosts,
		"RecentComments": recentComments,
		"IsAuthenticated": auth.IsAuthenticated(r),
		"DraftCount":     draftCount,
		"TrashCount":     trashCount,
		"EditMode": 			editMode,
		"IsProfilePage": 	true,
	}

	ui.Render(w, "profile.html", data)
}

func UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
	}

	if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
	}

	if err := r.ParseForm(); err != nil {
			renderProfilePage(w, userID, true, "Invalid form data", "")
			return
	}

	bio := r.FormValue("bio")
	avatarURL := r.FormValue("avatar_url")

	if _, err := db.DB.Exec(`
			UPDATE users 
			SET bio = ?, avatar_url = ?
			WHERE id = ?`,
			bio, avatarURL, userID); err != nil {
			renderProfilePage(w, userID, true, "Failed to update profile", "")
			return
	}

	// Render with success message and exit edit mode
	renderProfilePage(w, userID, false, "", "Profile updated successfully!")
}

// Enhanced renderProfilePage helper
func renderProfilePage(w http.ResponseWriter, userID int, editMode bool, errorMsg, successMsg string) {
	user, err := models.GetUserByID(userID)
	if err != nil {
			ui.Render(w, "error.html", map[string]interface{}{
					"Error": "Failed to fetch user data: " + err.Error(),
					"IsAuthenticated": true,
			})
			return
	}

	// Get all profile data (same as before)
	postCount, _ := models.CountUserPosts(userID)
	commentCount, _ := models.CountUserComments(userID)
	likesReceived, _ := models.CountUserReceivedLikes(userID)
	recentPosts, _ := models.GetRecentUserPosts(userID, 5)
	recentComments, _ := models.GetRecentUserComments(userID, 5)
	draftCount, _ := models.CountUserDrafts(userID)
	trashCount, _ := models.CountUserTrash(userID)

	data := map[string]interface{}{
			"Title":          "User Profile",
			"User":           user,
			"Stats": map[string]interface{}{
					"PostCount":      postCount,
					"CommentCount":   commentCount,
					"LikesReceived":  likesReceived,
			},
			"RecentPosts":    recentPosts,
			"RecentComments": recentComments,
			"IsAuthenticated": true,
			"DraftCount":     draftCount,
			"TrashCount":     trashCount,
			"EditMode":       editMode,
	}

	if errorMsg != "" {
			data["Error"] = errorMsg
	}
	if successMsg != "" {
			data["Success"] = successMsg
	}

	ui.Render(w, "profile.html", data)
}