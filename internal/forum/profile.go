package forum

import (
	"fmt"
	"io"
	"literary-lions/internal/db"
	"literary-lions/internal/middleware"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"literary-lions/internal/auth"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
	}

	// Check if we're in edit mode
	editMode := strings.HasSuffix(r.URL.Path, "/edit")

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
			"LikesReceived": likesReceived,
	}

	data := map[string]interface{}{
			"Title":          "My Profile",
			"User":           user,
			"Stats":          stats,
			"RecentPosts":    recentPosts,
			"RecentComments": recentComments,
			"IsAuthenticated": true,
			"DraftCount":     draftCount,
			"TrashCount":     trashCount,
			"EditMode":       editMode,
			"IsProfilePage":  true,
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

	err := r.ParseMultipartForm(10 << 20) // 10MB max
	if err != nil {
			renderProfilePage(w, r, userID, true, "Failed to parse form data", "")
			return
	}

	bio := r.FormValue("bio")
	removeAvatar := r.FormValue("remove_avatar") == "true"
	
	currentUser, err := models.GetUserByID(userID)
	if err != nil {
			renderProfilePage(w, r, userID, true, "Failed to load user data", "")
			return
	}

	var avatarURL string
	file, handler, err := r.FormFile("avatar")
	if err == nil {
			defer file.Close()
			
			// Validate file size (2MB max)
			if handler.Size > 2<<20 {
					renderProfilePage(w, r, userID, true, "Avatar image too large (max 2MB)", "")
					return
			}
			
			// Validate file type
			allowedTypes := map[string]bool{
					"image/jpeg": true,
					"image/png":  true,
					"image/gif":  true,
			}
			if !allowedTypes[handler.Header.Get("Content-Type")] {
					renderProfilePage(w, r, userID, true, "Only JPG, PNG, or GIF images are allowed", "")
					return
			}
			
			// Generate unique filename
			ext := filepath.Ext(handler.Filename)
			newFilename := fmt.Sprintf("avatar_%d%s", userID, ext)
			
			// Create uploads directory if it doesn't exist
			uploadDir := "./static/uploads"
			if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
					os.MkdirAll(uploadDir, 0755)
			}
			
			// Save the file
			filePath := filepath.Join(uploadDir, newFilename)
			dst, err := os.Create(filePath)
			if err != nil {
					renderProfilePage(w, r, userID, true, "Failed to save avatar", "")
					return
			}
			defer dst.Close()
			
			if _, err := io.Copy(dst, file); err != nil {
					renderProfilePage(w, r, userID, true, "Failed to save avatar", "")
					return
			}
			
			avatarURL = "/static/uploads/" + newFilename
			removeAvatar = false
	} else if err != http.ErrMissingFile {
			renderProfilePage(w, r, userID, true, "Error processing avatar", "")
			return
	}

	// Start database transaction
	tx, err := db.DB.Begin()
	if err != nil {
			renderProfilePage(w, r, userID, true, "Database error", "")
			return
	}
	defer tx.Rollback()

	// Handle avatar removal
	if removeAvatar && currentUser.AvatarURL != "" {
			// Delete the file from server
			filePath := filepath.Join(".", currentUser.AvatarURL)
			if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
					renderProfilePage(w,r, userID, true, "Failed to remove avatar", "")
					return
			}
			avatarURL = ""
	}

	// Update database
	if avatarURL != "" || removeAvatar {
			_, err = tx.Exec(`
					UPDATE users 
					SET bio = ?, avatar_url = ?
					WHERE id = ?`,
					bio, avatarURL, userID)
	} else {
			_, err = tx.Exec(`
					UPDATE users 
					SET bio = ?
					WHERE id = ?`,
					bio, userID)
	}

	if err != nil {
			renderProfilePage(w, r, userID, true, "Failed to update profile", "")
			return
	}

	if err := tx.Commit(); err != nil {
			renderProfilePage(w, r, userID, true, "Failed to save changes", "")
			return
	}

	renderProfilePage(w, r, userID, true, "", "")
}

func MyProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
	}
	renderProfilePage(w, r, userID, false, "", "")
}

func EditProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
	}
	renderProfilePage(w, r, userID, true, "", "")
}

func ViewProfileHandler(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
			http.Error(w, "Invalid profile URL", http.StatusBadRequest)
			return
	}

	profileUserID, err := strconv.Atoi(pathParts[2])
	if err != nil {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
	}

	currentUserID := middleware.GetUserIDFromContext(r)
	isOwner := currentUserID == profileUserID
	
	if isOwner {
			http.Redirect(w, r, "/profile", http.StatusSeeOther)
			return
	}

	renderProfilePage(w, r, profileUserID, false, "", "")
}

// In forum/profile.go
func renderProfilePage(w http.ResponseWriter, r *http.Request, profileUserID int, editMode bool, errorMsg, successMsg string) {
	currentUserID := auth.UserIDFromRequest(r)
	isOwner := currentUserID == profileUserID

	// If trying to edit but not owner, redirect to view mode
	if editMode && !isOwner {
			http.Redirect(w, r, fmt.Sprintf("/profile/%d", profileUserID), http.StatusSeeOther)
			return
	}

	// Get user data
	user, err := models.GetUserByID(profileUserID)
	if err != nil {
			ui.Render(w, "error.html", map[string]interface{}{
					"Error":          "Failed to fetch user data",
					"IsAuthenticated": currentUserID != 0,
			})
			return
	}

	// Get user stats
	postCount, err := models.CountUserPosts(profileUserID)
	if err != nil {
			ui.Render(w, "error.html", map[string]interface{}{
					"Error":          "Failed to fetch post count",
					"IsAuthenticated": currentUserID != 0,
			})
			return
	}

	commentCount, err := models.CountUserComments(profileUserID)
	if err != nil {
			ui.Render(w, "error.html", map[string]interface{}{
					"Error":          "Failed to fetch comment count",
					"IsAuthenticated": currentUserID != 0,
			})
			return
	}

	likesReceived, err := models.CountUserReceivedLikes(profileUserID)
	if err != nil {
			ui.Render(w, "error.html", map[string]interface{}{
					"Error":          "Failed to fetch likes count",
					"IsAuthenticated": currentUserID != 0,
			})
			return
	}

	// Get recent posts
	recentPosts, err := models.GetRecentUserPosts(profileUserID, 5)
	if err != nil {
			ui.Render(w, "error.html", map[string]interface{}{
					"Error":          "Failed to fetch recent posts",
					"IsAuthenticated": currentUserID != 0,
			})
			return
	}

	// Get recent comments
	recentComments, err := models.GetRecentUserComments(profileUserID, 5)
	if err != nil {
			ui.Render(w, "error.html", map[string]interface{}{
					"Error":          "Failed to fetch recent comments",
					"IsAuthenticated": currentUserID != 0,
			})
			return
	}

	// Get draft and trash counts (only for owner)
	var draftCount, trashCount int
	if isOwner {
			draftCount, _ = models.CountUserDrafts(profileUserID)
			trashCount, _ = models.CountUserTrash(profileUserID)
	}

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
			"IsAuthenticated": currentUserID != 0,
			"DraftCount":     draftCount,
			"TrashCount":     trashCount,
			"EditMode":       editMode,
			"IsProfilePage":  true,
			"IsOwner":        isOwner,
	}

	if errorMsg != "" {
			data["Error"] = errorMsg
	}
	if successMsg != "" {
			data["Success"] = successMsg
	}

	ui.Render(w, "profile.html", data)
}