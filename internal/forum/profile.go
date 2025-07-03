package forum

import (
	"fmt"
	"io"
	"literary-lions/internal/auth"
	"literary-lions/internal/db"
	"literary-lions/internal/middleware"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"net/http"
	"os"
	"path/filepath"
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
} */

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

	// Parse multipart form with 10MB max memory
	err := r.ParseMultipartForm(10 << 20) // 10MB max
	if err != nil {
			renderProfilePage(w, userID, true, "Failed to parse form data", "")
			return
	}

	bio := r.FormValue("bio")
	
	// Handle file upload
	var avatarURL string
	file, handler, err := r.FormFile("avatar")
	if err == nil {
			defer file.Close()
			
			// Validate file size (2MB max)
			if handler.Size > 2<<20 { // 2MB
					renderProfilePage(w, userID, true, "Avatar image too large (max 2MB)", "")
					return
			}
			
			// Validate file type
			allowedTypes := map[string]bool{
					"image/jpeg": true,
					"image/png":  true,
					"image/gif":  true,
			}
			if !allowedTypes[handler.Header.Get("Content-Type")] {
					renderProfilePage(w, userID, true, "Only JPG, PNG, or GIF images are allowed", "")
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
					renderProfilePage(w, userID, true, "Failed to save avatar", "")
					return
			}
			defer dst.Close()
			
			if _, err := io.Copy(dst, file); err != nil {
					renderProfilePage(w, userID, true, "Failed to save avatar", "")
					return
			}
			
			avatarURL = "/static/uploads/" + newFilename
	} else if err != http.ErrMissingFile {
			// Only error if it's not just a missing file
			renderProfilePage(w, userID, true, "Error processing avatar", "")
			return
	}

	// Update database
	tx, err := db.DB.Begin()
	if err != nil {
			renderProfilePage(w, userID, true, "Database error", "")
			return
	}
	defer tx.Rollback()

	// If new avatar was uploaded, update both bio and avatar
	if avatarURL != "" {
			_, err = tx.Exec(`
					UPDATE users 
					SET bio = ?, avatar_url = ?
					WHERE id = ?`,
					bio, avatarURL, userID)
	} else {
			// Otherwise just update bio
			_, err = tx.Exec(`
					UPDATE users 
					SET bio = ?
					WHERE id = ?`,
					bio, userID)
	}

	if err != nil {
			renderProfilePage(w, userID, true, "Failed to update profile", "")
			return
	}

	if err := tx.Commit(); err != nil {
			renderProfilePage(w, userID, true, "Failed to save changes", "")
			return
	}

	renderProfilePage(w, userID, false, "", "Profile updated successfully!")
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

	// Parse multipart form with 10MB max memory
	err := r.ParseMultipartForm(10 << 20) // 10MB max
	if err != nil {
			renderProfilePage(w, userID, true, "Failed to parse form data", "")
			return
	}

	bio := r.FormValue("bio")
	removeAvatar := r.FormValue("remove_avatar") == "true"
	
	// Get current user to check existing avatar
	currentUser, err := models.GetUserByID(userID)
	if err != nil {
			renderProfilePage(w, userID, true, "Failed to load user data", "")
			return
	}

	var avatarURL string
	file, handler, err := r.FormFile("avatar")
	if err == nil {
			defer file.Close()
			
			// Validate file size (2MB max)
			if handler.Size > 2<<20 { // 2MB
					renderProfilePage(w, userID, true, "Avatar image too large (max 2MB)", "")
					return
			}
			
			// Validate file type
			allowedTypes := map[string]bool{
					"image/jpeg": true,
					"image/png":  true,
					"image/gif":  true,
			}
			if !allowedTypes[handler.Header.Get("Content-Type")] {
					renderProfilePage(w, userID, true, "Only JPG, PNG, or GIF images are allowed", "")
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
					renderProfilePage(w, userID, true, "Failed to save avatar", "")
					return
			}
			defer dst.Close()
			
			if _, err := io.Copy(dst, file); err != nil {
					renderProfilePage(w, userID, true, "Failed to save avatar", "")
					return
			}
			
			avatarURL = "/static/uploads/" + newFilename
			
			// If uploading new avatar, ignore remove checkbox
			removeAvatar = false
	} else if err != http.ErrMissingFile {
			// Only error if it's not just a missing file
			renderProfilePage(w, userID, true, "Error processing avatar", "")
			return
	}

	// Start database transaction
	tx, err := db.DB.Begin()
	if err != nil {
			renderProfilePage(w, userID, true, "Database error", "")
			return
	}
	defer tx.Rollback()

	// Handle avatar removal
	if removeAvatar && currentUser.AvatarURL != "" {
			// Delete the file from server
			filePath := filepath.Join(".", currentUser.AvatarURL)
			if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
					renderProfilePage(w, userID, true, "Failed to remove avatar", "")
					return
			}
			// Set avatarURL to empty string to clear it in DB
			avatarURL = ""
	}

	// Update database
	if avatarURL != "" || removeAvatar {
			// Update both bio and avatar
			_, err = tx.Exec(`
					UPDATE users 
					SET bio = ?, avatar_url = ?
					WHERE id = ?`,
					bio, avatarURL, userID)
	} else {
			// Only update bio
			_, err = tx.Exec(`
					UPDATE users 
					SET bio = ?
					WHERE id = ?`,
					bio, userID)
	}

	if err != nil {
			renderProfilePage(w, userID, true, "Failed to update profile", "")
			return
	}

	if err := tx.Commit(); err != nil {
			renderProfilePage(w, userID, true, "Failed to save changes", "")
			return
	}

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