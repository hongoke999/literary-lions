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

/*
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
*/

func ProfileHandler(w http.ResponseWriter, r *http.Request, data map[string]interface{}) {

	if data == nil {
		data = map[string]interface{}{}
	}

	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}

	view := r.URL.Query().Get("view")
	if view == "" {
		view = "overview"
	}
	sort := r.URL.Query().Get("sort")
	if sort == "" {
		sort = "new"
	}
	editMode := r.URL.Query().Get("edit") == "true"

	data["User"] = user
	data["ActiveView"] = view
	data["Sort"] = sort
	data["EditMode"] = editMode

	RenderProfilePage(w, r, data)
}


/*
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
*/

func UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}
	userID := user.ID

	if r.Method != http.MethodPost {
		errors.HandleError(w, errors.NewHTTPError(http.StatusMethodNotAllowed, "Method not allowed", nil))
		return
	}

	err := r.ParseMultipartForm(10 << 20) // 10MB
	if err != nil {
		data := map[string]interface{}{
			"EditMode":  true,
			"Flash":     fmt.Sprintf("Failed to parse form data: %v", err),
			"FlashType": "error",
			"User":      user,
		}
		RenderProfilePage(w, r, data)
		return
	}

	bio := r.FormValue("bio")
	removeAvatar := r.FormValue("remove_avatar") == "true"

	var avatarURL string
	file, handler, err := r.FormFile("avatar")
	if err == nil {
		defer file.Close()

		if handler.Size > 2<<20 {
			data := map[string]interface{}{
				"EditMode":  true,
				"Flash":     "Avatar too large (max 2MB)",
				"FlashType": "error",
				"User":      user,
			}
			RenderProfilePage(w, r, data)
			return
		}

		allowedTypes := map[string]bool{
			"image/jpeg": true,
			"image/png":  true,
			"image/gif":  true,
		}
		if !allowedTypes[handler.Header.Get("Content-Type")] {
			data := map[string]interface{}{
				"EditMode":  true,
				"Flash":     "Only JPG, PNG, or GIF images allowed",
				"FlashType": "error",
				"User":      user,
			}
			RenderProfilePage(w, r, data)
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
			data := map[string]interface{}{
				"EditMode":  true,
				"Flash":     "Failed to save avatar",
				"FlashType": "error",
				"User":      user,
			}
			RenderProfilePage(w, r, data)
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			data := map[string]interface{}{
				"EditMode":  true,
				"Flash":     "Failed to save avatar",
				"FlashType": "error",
				"User":      user,
			}
			RenderProfilePage(w, r, data)
			return
		}

		avatarURL = "/static/uploads/" + newFilename
		removeAvatar = false
	} else if err != http.ErrMissingFile {
		data := map[string]interface{}{
			"EditMode":  true,
			"Flash":     "Error processing avatar",
			"FlashType": "error",
			"User":      user,
		}
		RenderProfilePage(w, r, data)
		return
	}

	tx, err := db.DB.Begin()
	if err != nil {
		data := map[string]interface{}{
			"EditMode":  true,
			"Flash":     "Database error",
			"FlashType": "error",
			"User":      user,
		}
		RenderProfilePage(w, r, data)
		return
	}
	defer tx.Rollback()

	if removeAvatar && user.AvatarURL != "" {
		filePath := filepath.Join(".", user.AvatarURL)
		if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
			data := map[string]interface{}{
				"EditMode":  true,
				"Flash":     "Failed to remove avatar",
				"FlashType": "error",
				"User":      user,
			}
			RenderProfilePage(w, r, data)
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
		data := map[string]interface{}{
			"EditMode":  true,
			"Flash":     "Failed to update profile",
			"FlashType": "error",
			"User":      user,
		}
		RenderProfilePage(w, r, data)
		return
	}

	if err := tx.Commit(); err != nil {
		data := map[string]interface{}{
			"EditMode":  true,
			"Flash":     "Failed to save changes",
			"FlashType": "error",
			"User":      user,
		}
		RenderProfilePage(w, r, data)
		return
	}

	// ✅ Update in-memory user object
	if avatarURL != "" || removeAvatar {
		user.AvatarURL = avatarURL
	}
	user.Bio = bio

	data := map[string]interface{}{
		"EditMode":  false,
		"Flash":     "Profile updated successfully",
		"FlashType": "success",
		"User":      user,
	}
	RenderProfilePage(w, r, data)
}




// Enhanced renderProfilePage helper

func RenderProfilePage(w http.ResponseWriter, r *http.Request, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}

	viewer := auth.UserFromRequest(r)

	// Extract user
	user, ok := data["User"].(*models.User)
	if !ok || user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "User not found in context", nil))
		return
	}
	userID := user.ID

	// Extract edit mode, view, and sort
	editMode, _ := data["EditMode"].(bool)
	view, _ := data["ActiveView"].(string)
	if view == "" {
		view = "overview"
	}
	sort, _ := data["Sort"].(string)
	if sort == "" {
		sort = "new"
	}
	isOwner := viewer != nil && viewer.ID == user.ID

	if !isOwner && (view == "drafts" || view == "trash") {
	view = "overview"
	}


	// Load posts
	var posts []models.Post
	var err error
	switch view {
	case "overview", "posts":
		posts, err = models.GetProfilePosts(userID, view, sort)
	case "liked":
		posts, err = models.GetPostsWithFilters(userID, 0, "liked", sort)
	case "drafts":
		posts, err = models.GetPostsWithFilters(userID, 0, "drafts", sort)
	case "trash":
		posts, err = models.GetPostsWithFilters(userID, 0, "trash", sort)
	}
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch posts", err))
		return
	}

	for i := range posts {
		if u, err := models.GetUserByID(posts[i].UserID); err == nil {
			posts[i].AuthorAvatar = u.AvatarURL
		}
	}

	// Load comments
	if view == "overview" || view == "comments" {
		comments, err := models.GetProfileComments(userID, sort)
		if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch comments", err))
			return
		}

		var commentData []map[string]interface{}
		for _, c := range comments {
			commentData = append(commentData, map[string]interface{}{
				"ID":        c.ID,
				"Username":  c.Username,
				"Avatar":    c.UserAvatar,
				"Content":   c.Content,
				"CreatedAt": c.CreatedAt.Format("Jan 2, 2006"),
				"Likes":     c.Likes,
				"Dislikes":  c.Dislikes,
				"NetScore":  c.NetScore(),
				"UserID":    c.UserID,
				"IsOwner":   viewer != nil && viewer.ID == c.UserID,
				"PostID":    c.PostID,
				"PostTitle": c.PostTitle,
				"Context": 	 "profile",
			})
		}

		data["Comments"] = commentData

	}

	// Add counts and stats
	postCount, _ := models.CountUserPosts(userID)
	commentCount, _ := models.CountUserComments(userID)
	likesReceived, _ := models.CountUserReceivedLikes(userID)

	stats := map[string]interface{}{
		"PostCount":     postCount,
		"CommentCount":  commentCount,
		"LikesReceived": likesReceived,
	}

	// Flash messages
	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}

	// Populate all necessary fields
	for i := range posts {
    posts[i].Context = "profile"
	posts[i].IsOwner = viewer != nil && viewer.ID == posts[i].UserID
	}

	data["Title"] = user.Username + "'s Profile"
	data["User"] = user
	data["Posts"] = posts
	data["Stats"] = stats
	data["EditMode"] = editMode
	data["IsOwner"] = isOwner
	data["ActiveView"] = view
	data["Sort"] = sort
	data["IsProfilePage"] = true

	data["Context"] = "profile"

	ui.Render(w, "profile", data)
}

func ProfileRouterHandler(w http.ResponseWriter, r *http.Request) {
	// Get the profile ID from the path
	id, err := extractIDFromPath(r.URL.Path, "profile")
	if err != nil || id <= 0 {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid profile ID", err))
		return
	}

	// Get the logged-in user
	viewer := auth.UserFromRequest(r)
	if viewer == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}

	// If it's the viewer's own profile, call the existing handler
	if viewer.ID == id {
		ProfileHandler(w, r, nil)
		return
	}

	// Look up the profile user by ID
	targetUser, err := models.GetUserByID(id)
	if err != nil || targetUser == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusNotFound, "User not found", err))
		return
	}

	// Render the public profile view
	PublicProfileHandler(w, r, targetUser, nil)
}

func PublicProfileHandler(w http.ResponseWriter, r *http.Request, user *models.User, data map[string]interface{}) {
	if data == nil {
		data = map[string]interface{}{}
	}
	// Get the logged-in viewer
	viewer := auth.UserFromRequest(r)

	// Parse query parameters
	view := r.URL.Query().Get("view")
	if view == "" {
		view = "overview"
	}

	sort := r.URL.Query().Get("sort")
	if sort == "" {
		sort = "new"
	}

	
	data["User"] = user
	data["Viewer"] = viewer
	data["ActiveView"] = view
	data["Sort"] = sort
	data["EditMode"] = false
	data["IsOwner"] = false
	// Set up data for rendering

	// Render the profile page
	RenderProfilePage(w, r, data)
}

