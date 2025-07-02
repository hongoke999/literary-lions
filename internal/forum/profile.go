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
	}

	ui.Render(w, "profile.html", data)
}

/* func UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
	}

	if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
	}

	// Parse form data
	err := r.ParseForm()
	if err != nil {
			ui.Render(w, "profile.html", map[string]interface{}{
					"Error": "Invalid form data",
					"IsAuthenticated": true,
			})
			return
	}

	bio := r.FormValue("bio")
	avatarURL := r.FormValue("avatar_url")

	// Update in database
	_, err = db.DB.Exec(`
			UPDATE users 
			SET bio = ?, avatar_url = ?
			WHERE id = ?`,
			bio, avatarURL, userID)
	if err != nil {
			ui.Render(w, "profile.html", map[string]interface{}{
					"Error": "Failed to update profile",
					"IsAuthenticated": true,
			})
			return
	}

	// Get updated user data
	user, err := models.GetUserByID(userID)
	if err != nil {
			ui.Render(w, "profile.html", map[string]interface{}{
					"Error": "Failed to fetch updated profile",
					"IsAuthenticated": true,
			})
			return
	}

	// Get all the data needed for the profile page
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
			"Success":        "Profile updated successfully!",
	}

	ui.Render(w, "profile.html", data)
} */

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
			renderProfileWithError(w, "Invalid form data", userID)
			return
	}

	bio := r.FormValue("bio")
	avatarURL := r.FormValue("avatar_url")

	if _, err := db.DB.Exec(`
			UPDATE users 
			SET bio = ?, avatar_url = ?
			WHERE id = ?`,
			bio, avatarURL, userID); err != nil {
			renderProfileWithError(w, "Failed to update profile", userID)
			return
	}

	// After successful update, render the profile page
	renderProfilePage(w, userID, "Profile updated successfully!")
}

// Helper function to render profile with error message
func renderProfileWithError(w http.ResponseWriter, errorMsg string, userID int) {
	user, err := models.GetUserByID(userID)
	if err != nil {
			// If we can't even get basic user data, show minimal error page
			ui.Render(w, "error.html", map[string]interface{}{
					"Error": errorMsg + ": " + err.Error(),
					"IsAuthenticated": false,
			})
			return
	}

	// Get minimal required data for profile page
	data := map[string]interface{}{
			"Title":          "User Profile",
			"User":           user,
			"Error":          errorMsg,
			"IsAuthenticated": true,
	}

	// Try to get additional data, but don't fail if we can't
	if postCount, err := models.CountUserPosts(userID); err == nil {
			data["PostCount"] = postCount
	}
	if commentCount, err := models.CountUserComments(userID); err == nil {
			data["CommentCount"] = commentCount
	}

	ui.Render(w, "profile.html", data)
}

// Helper function to render the full profile page
func renderProfilePage(w http.ResponseWriter, userID int, successMsg string) {
	user, err := models.GetUserByID(userID)
	if err != nil {
			renderProfileWithError(w, "Failed to fetch user data", userID)
			return
	}

	// Get all profile data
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
	}

	if successMsg != "" {
			data["Success"] = successMsg
	}

	ui.Render(w, "profile.html", data)
}