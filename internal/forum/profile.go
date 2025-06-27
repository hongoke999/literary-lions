package forum

import (
	"literary-lions/internal/auth"
	"literary-lions/internal/middleware"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"net/http"
	"time"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	// Get the logged-in user's ID
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user data (placeholder implementation)
	user := models.User{
		ID:        userID,
		Username:  "booklover42",
		Email:     "user@example.com",
		CreatedAt: time.Now().Add(-time.Hour * 24 * 30), // 30 days ago
	}

	// Get user stats (placeholder data)
	stats := map[string]interface{}{
		"PostCount":      12,
		"CommentCount":   42,
		"LikesReceived":  87,
	}

	// Get recent posts (placeholder data)
	recentPosts := []models.Post{
		{
			ID:        1,
			Title:     "The Joy of Reading",
			Content:   "I've recently rediscovered my love for classic literature...",
			CreatedAt: time.Now().Add(-time.Hour * 2),
			LikeCount: 15,
		},
		{
			ID:        2,
			Title:     "Favorite Bookstores",
			Content:   "Here are my top 5 independent bookstores in the city...",
			CreatedAt: time.Now().Add(-time.Hour * 24),
			LikeCount: 8,
		},
	}

	// Get recent comments (placeholder data)
	recentComments := []models.Comment{
		{
			ID:        1,
			Content:   "Great point! I completely agree with your analysis.",
			PostID:    5,
			CreatedAt: time.Now().Add(-time.Hour),
		},
		{
			ID:        2,
			Content:   "Have you read the author's other works? They're also excellent.",
			PostID:    8,
			CreatedAt: time.Now().Add(-time.Hour * 3),
		},
	}

	data := map[string]interface{}{
		"Title":          "User Profile",
		"User":           user,
		"Stats":          stats,
		"RecentPosts":    recentPosts,
		"RecentComments": recentComments,
		"IsAuthenticated": auth.IsAuthenticated(r),
	}

	ui.Render(w, "profile.html", data)
}