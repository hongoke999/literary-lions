package forum

import (
	"fmt"
	"io"
	"literary-lions/internal/db"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"literary-lions/internal/errors"
	"literary-lions/internal/contextutil"
	"literary-lions/internal/auth"
	"net/http"
	"os"
	"path/filepath"

)


func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}
	userID := user.ID

	// View mode & sorting
	view := r.URL.Query().Get("view")
	if view == "" {
		view = "overview"
	}
	sort := r.URL.Query().Get("sort")
	if sort == "" {
		sort = "new"
	}
	editMode := r.URL.Query().Get("edit") == "true"

	// Load posts/comments based on view
	var posts []models.Post
	var comments []models.Comment
	var err error

	switch view {
	case "overview", "posts":
		posts, err = models.GetProfilePosts(userID, view, sort)
		if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch posts", err))
			return
		}
	case "liked":
		posts, err = models.GetPostsWithFilters(userID, 0, "liked", sort)
		if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch liked", err))
			return
		}
	case "drafts":
		posts, err = models.GetPostsWithFilters(userID, 0, "drafts", sort)
		if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch drafts", err))
			return
		}
	case "trash":
		posts, err = models.GetPostsWithFilters(userID, 0, "trash", sort)
		if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch trash", err))
			return
		}
	}

	if view == "overview" || view == "comments" {
		comments, err = models.GetProfileComments(userID, sort)
		if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch comments", err))
			return
		}
	}


	// Template data
	data := map[string]interface{}{
		"Title":           user.Username + "'s Profile",
		"User":            user,
		"Posts":         posts,
		"Comments":      comments,
		"ActiveView":    view,
		"Sort":          sort,
		"EditMode":      editMode,
		"IsProfilePage": true,
	}

	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}
	ui.Render(w, "profile", data)
}

func UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}
	userID := user.ID

	if r.Method != http.MethodPost {
		errors.HandleError(w, errors.NewHTTPError( http.StatusMethodNotAllowed, "Method not allowed", nil))
		return
	}

	err := r.ParseMultipartForm(10 << 20) // 10MB
	if err != nil {
		auth.SetFlashMessage(w,fmt.Sprintf("Failed to parse form data: %v", err)  , "error")
		http.Redirect(w, r, "/profile?edit=true", http.StatusSeeOther)
		return
	}

	bio := r.FormValue("bio")
	removeAvatar := r.FormValue("remove_avatar") == "true"

	var avatarURL string
	file, handler, err := r.FormFile("avatar")
	if err == nil {
		defer file.Close()

		if handler.Size > 2<<20 {
			auth.SetFlashMessage(w, "Avatar too large (max 2MB)", "error")
			http.Redirect(w, r, "/profile?edit=true", http.StatusSeeOther)
			return
		}

		allowedTypes := map[string]bool{
			"image/jpeg": true,
			"image/png":  true,
			"image/gif":  true,
		}
		if !allowedTypes[handler.Header.Get("Content-Type")] {
			auth.SetFlashMessage(w, "Only JPG, PNG, or GIF images allowed", "error")
			http.Redirect(w, r, "/profile?edit=true", http.StatusSeeOther)
			return
		}

		ext := filepath.Ext(handler.Filename)
		newFilename := fmt.Sprintf("avatar_%d%s", userID, ext)
		uploadDir := "./static/uploads"
		if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
			os.MkdirAll(uploadDir, 0755)
		}

		filePath := filepath.Join(uploadDir, newFilename)
		dst, err := os.Create(filePath)
		if err != nil {
			auth.SetFlashMessage(w, "Failed to save avatar", "error")
			http.Redirect(w, r, "/profile?edit=true", http.StatusSeeOther)
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			auth.SetFlashMessage(w, "Failed to save avatar", "error")
			http.Redirect(w, r, "/profile?edit=true", http.StatusSeeOther)
			return
		}

		avatarURL = "/static/uploads/" + newFilename
		removeAvatar = false // ignore removal if uploading new avatar
	} else if err != http.ErrMissingFile {
		auth.SetFlashMessage(w, "Error processing avatar", "error")
		http.Redirect(w, r, "/profile?edit=true", http.StatusSeeOther)
		return
	}

	tx, err := db.DB.Begin()
	if err != nil {
		auth.SetFlashMessage(w, "Database error", "error")
		http.Redirect(w, r, "/profile?edit=true", http.StatusSeeOther)
		return
	}
	defer tx.Rollback()

	if removeAvatar && user.AvatarURL != "" {
		filePath := filepath.Join(".", user.AvatarURL)
		if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
			auth.SetFlashMessage(w, "Failed to remove avatar", "error")
			http.Redirect(w, r, "/profile?edit=true", http.StatusSeeOther)
			return
		}
		avatarURL = ""
	}

	if avatarURL != "" || removeAvatar {
		_, err = tx.Exec(`UPDATE users SET bio = ?, avatar_url = ? WHERE id = ?`, bio, avatarURL, userID)
	} else {
		_, err = tx.Exec(`UPDATE users SET bio = ? WHERE id = ?`, bio, userID)
	}
	if err != nil {
		auth.SetFlashMessage(w, "Failed to update profile", "error")
		http.Redirect(w, r, "/profile?edit=true", http.StatusSeeOther)
		return
	}

	if err := tx.Commit(); err != nil {
		auth.SetFlashMessage(w, "Failed to save changes", "error")
		http.Redirect(w, r, "/profile?edit=true", http.StatusSeeOther)
		return
	}

	auth.SetFlashMessage(w, "Profile updated succesfully", "success")
	http.Redirect(w, r, "/profile?edit=true", http.StatusSeeOther)
}


// Enhanced renderProfilePage helper
/*
func renderProfilePage(w http.ResponseWriter, userID int, editMode bool, errorMsg, successMsg string) {
	user, err := models.GetUserByID(userID)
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
*/