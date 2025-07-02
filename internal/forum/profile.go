package forum

import (
	"literary-lions/internal/auth"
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