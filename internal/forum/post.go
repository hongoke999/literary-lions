package forum

import (
	"fmt"
	"literary-lions/internal/auth"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"literary-lions/internal/errors"
	"literary-lions/internal/contextutil"
	"log"
	"net/http"
	"strconv"
    "strings"
)

// GET /posts
/*
func ListPostsHandler(w http.ResponseWriter, r *http.Request) {
	categoryID, _ := strconv.Atoi(r.URL.Query().Get("category"))
	filter := r.URL.Query().Get("filter")
	sort := r.URL.Query().Get("sort")

	user := auth.GetCurrentUser(r)
	userID := auth.GetUserID(user)

	// Load all categories
	categories, err := models.GetAllCategories()
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch categories", err))
		return
	}

	// Build map for lookup by ID
	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
			categoryMap[cat.ID] = cat
	}

	// Get posts with filter
	posts, err := models.GetPostsWithFilters(userID, categoryID, filter, sort)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch posts", err))
		return
	}

	// Enrich posts with avatars, comment counts, timestamps, category names
	for i := range posts {
		// Avatar
		if u, err := models.GetUserByID(posts[i].UserID); err == nil {
			posts[i].AuthorAvatar = u.AvatarURL
		}

		// Timestamp
		posts[i].Timestamp = posts[i].CreatedAt.Format("Jan 2, 2006")

		// Comment count
		if count, err := models.CountCommentsForPost(posts[i].ID); err == nil {
			posts[i].CommentCount = count
		}

		// Category name
		if cat, ok := categoryMap[posts[i].CategoryID]; ok {
			posts[i].CategoryName = cat.Name
		}
	}

	// Render
	data := map[string]interface{}{
		"Title":           "All Posts",
		"Posts":           posts,
		"Categories":      categories,
		"CategoryMap":     categoryMap,
		"CurrentCategory": categoryID,
		"CurrentFilter":   filter,
		"CurrentSort":     sort,
	}
	if user != nil {
	data["User"] = user
	}

	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}

	ui.Render(w, "index", data)
}
*/

func ListPostsHandler(w http.ResponseWriter, r *http.Request) {
	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	data := make(map[string]interface{})

	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}
	auth.RenderIndexPage(w, r, data)
}

// GET and POST /posts/create
func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}
	userID := user.ID
	categories, err := models.GetAllCategories()
	if err != nil {
		log.Printf("Failed to fetch categories: %v", err)
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch categories", err))
		return
	}

	data := map[string]interface{}{
		"User":        user,
		"Categories":  categories,
		"Title":       "Create New Post",
		"IsEdit":      false,
	}
	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}

	if r.Method == http.MethodGet {
		ui.Render(w, "create_post", data)
		return
	}

	// Handle POST
	title := r.FormValue("title")
	content := r.FormValue("content")
	data["Title"] = title
	data["Content"] = content
	categoryID, _ := strconv.Atoi(r.FormValue("category_id"))
	data["CategoryID"] = categoryID
	action := r.FormValue("action") // "publish" or "save_draft"

	if title == "" || content == "" {
		data["Flash"] = "Title and content required"
		data["FlashType"] = "error"
		ui.Render(w, "create_post", data)
		return
	}

	status := "published"
	if action == "save_draft" {
		status = "draft"
	}

	err = models.CreatePost(userID, categoryID, title, content, status)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to create post", err))
		return
	}

	if status == "draft" {
		data["Flash"] = "Post saved as draft"
		data["FlashType"] = "success"
	} else {
	data["Flash"] = "Post has been published"
	data["FlashType"] = "success"
	}

	auth.RenderIndexPage(w, r, data)
}



// GET and POST /posts/edit/{postID}
func EditPostHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}
	userID := user.ID

	pathParts := strings.Split(r.URL.Path, "/")
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", err))
		return
	}

	post, err := models.GetPostByID(postID)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusNotFound, "Post not found", err))
		return
	}

	if post.UserID != userID {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}

	categories, _ := models.GetAllCategories()

	data := map[string]interface{}{
		"Post":           post,
		"Categories":     categories,
		"Title":          "Edit Post",
		"User":				user,
		"IsEdit":         true,
	}

	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}

	if r.Method == http.MethodGet {
		ui.Render(w, "create_post", data)
		return
	}

	// Handle POST (update)
	title := r.FormValue("title")
	content := r.FormValue("content")
	categoryID, _ := strconv.Atoi(r.FormValue("category_id"))
	action := r.FormValue("action") // "publish" or "save_draft"

	if title == "" || content == "" {
		data["Flash"] =  "Title and content required"
		data["FlashType"] = "error"
		ui.Render(w, "create_post", data)
		return
	}

	status := "published"
	if action == "save_draft" {
		status = "draft"
	}

	err = models.UpdatePost(postID, userID, categoryID, title, content, status)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to update post", err))
		return
	}

	comments, err := models.GetCommentsByPost(postID)
	if err != nil {
		log.Printf("Error fetching comments: %v", err)
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to load comments", err))
		return
	}

	var commentData []map[string]interface{}
	for _, c := range comments {
		user, err := models.GetUserByID(c.UserID)
		username := "unknown"
		avatar := ""
		if err == nil {
			username = user.Username
			avatar = user.AvatarURL
		}

		likes, dislikes, _ := models.CountLikes("comment", c.ID)

		commentData = append(commentData, map[string]interface{}{
			"ID":        c.ID,
			"Username":  username,
			"Avatar":    avatar,
			"Content":   c.Content,
			"CreatedAt": c.CreatedAt.Format("Jan 2, 2006"),
			"Likes":     likes,
			"Dislikes":  dislikes,
			"UserID":    c.UserID,
			"IsOwner":   user != nil && user.ID == c.UserID, 
		})
	}

		// Track if logged-in user has liked/disliked the post
	userLikeStatus := 0 // 0 = no vote, 1 = like, -1 = dislike
	likeStatus, err := models.GetUserLikeStatus("post", postID, user.ID)
	if err == nil {
		if likeStatus {
			userLikeStatus = 1
		} else {
			userLikeStatus = -1
		}
	}

	// Format timestamp
	post.Timestamp = post.CreatedAt.Format("Jan 2, 2006")

	// Get post author's name + avatar
	author, err := models.GetUserByID(post.UserID)
	if err == nil {
		post.AuthorAvatar = author.AvatarURL
		post.Username = author.Username
	}

	// Category name (optional, fallback blank)
	for _, cat := range categories {
		if cat.ID == post.CategoryID {
			post.CategoryName = cat.Name
			break
		}
	}

	// Post likes + comment count
	likeCount, dislikeCount, _ := models.CountLikes("post", post.ID)
	post.LikeCount = likeCount
	post.DislikeCount = dislikeCount

	commentCount, _ := models.CountCommentsForPost(post.ID)
	post.CommentCount = commentCount


	data["Flash"] =  "Post has been edited"
	data["FlashType"] = "success"
	data["Title"] = post.Title
	data["IsOwner"] = userID == post.UserID
	data["comments"] = commentData
	data["UserLikeStatus"] = userLikeStatus
	data["IsEdit"] = false
	ui.Render(w, "post", data)
}

// POST /posts/delete/{postID}
/*
func DeletePostHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}
	userID := user.ID

	// Extract post ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", nil))
		return
	}
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", err))
		return
	}

	err = models.DeletePost(postID, userID)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to delete post", err))
		return
	}

	referer := r.Referer()
	if referer == "" {
		referer = "/profile?view=posts" // Fallback default
	}

	auth.SetFlashMessage(w, "Post deleted successfully", "success")
	http.Redirect(w, r, referer, http.StatusSeeOther)
}
*/

func DeletePostHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}
	userID := user.ID
	data := map[string]interface{}{"User": user}

	// Extract post ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", nil))
		return
	}
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", err))
		return
	}

	err = models.DeletePost(postID, userID)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to delete post", err))
		return
	}

	data["Flash"] = "Post deleted successfully"
	data["FlashType"] = "success"
	RenderProfilePage(w, r, data)
}


func PostDetailHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/posts/")
	postID, err := strconv.Atoi(path)
	if err != nil || postID <= 0 {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", err))
		return
	}

	RenderPostDetailPage(w, r, postID, nil)
}


/*
func RestorePostHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}
	userID := user.ID

	// Extract post ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", nil))
		return
	}
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", nil))
		return
	}

	err = models.RestorePost(postID, userID)
	if err != nil {
		auth.SetFlashMessage(w, fmt.Sprintf("Failed to restore post: %v",err), "error")
		http.Redirect(w, r, "/profile?view=trash", http.StatusSeeOther)
		return
	}

	auth.SetFlashMessage(w, "Post restored successfully", "success")
	http.Redirect(w, r, "/profile?view=trash", http.StatusSeeOther)
}
*/

func RestorePostHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}
	userID := user.ID
	data := map[string]interface{}{"User": user}

	// Extract post ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", nil))
		return
	}
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", err))
		return
	}

	err = models.RestorePost(postID, userID)
	if err != nil {
		data["Flash"] = fmt.Sprintf("Failed to restore post: %v", err)
		data["FlashType"] = "error"
		RenderProfilePage(w, r, data)
		return
	}

	data["Flash"] = "Post restored successfully"
	data["FlashType"] = "success"
	RenderProfilePage(w, r, data)
}

/*
func DeletePermanentlyHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}
	userID := user.ID

	// Extract post ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", nil))
		return
	}
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", err))
		return
	}

	err = models.DeletePermanently(postID, userID)
	if err != nil {
		auth.SetFlashMessage(w, fmt.Sprintf("Failed to delete post permanently: %v",err), "error")
		http.Redirect(w, r, "/profile?view=trash", http.StatusSeeOther)
		return
	}

	auth.SetFlashMessage(w, "Post deleted permanently", "success")
	http.Redirect(w, r, "/profile?view=trash", http.StatusSeeOther)
}
*/

func DeletePermanentlyHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	if user == nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}
	userID := user.ID
	data := map[string]interface{}{"User": user}

	// Extract post ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", nil))
		return
	}
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", err))
		return
	}

	err = models.DeletePermanently(postID, userID)
	if err != nil {
		data["Flash"] = fmt.Sprintf("Failed to delete post permanently: %v", err)
		data["FlashType"] = "error"
		RenderProfilePage(w, r, data)
		return
	}

	data["Flash"] = "Post deleted permanently"
	data["FlashType"] = "success"
	RenderProfilePage(w, r, data)
}



func SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		ListPostsHandler(w, r)
		return
	}

	user := auth.GetCurrentUser(r)
	userID := 0
	if user != nil {
		userID = user.ID
	}

	posts, err := models.SearchPosts(query, userID)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Search failed", err))
		return
	}

	categories, err := models.GetAllCategories()

	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch categories", err))
		return
	}

	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
		categoryMap[cat.ID] = cat
	}

	data := map[string]interface{}{
		"Title":           fmt.Sprintf("Search Results for '%s'", query),
		"User":            user,
		"Posts":           posts,
		"Categories":      categories,
		"CategoryMap":     categoryMap,
		"CurrentCategory": 0,
		"CurrentFilter":   "",
		"CurrentSort":     "latest",
		"SearchQuery":     query,
	}

	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}	

	ui.Render(w, "index", data)
}
