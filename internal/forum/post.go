package forum

import (
	"database/sql"
	"literary-lions/internal/auth"
	"literary-lions/internal/middleware"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"literary-lions/internal/utils"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// GET /posts
/* func ListPostsHandler(w http.ResponseWriter, r *http.Request) {
	categoryID, _ := strconv.Atoi(r.URL.Query().Get("category"))
	filter := r.URL.Query().Get("filter")

	var userID int
	if auth.IsAuthenticated(r) {
		userID = auth.UserIDFromRequest(r)
	}

	categories, err := models.GetAllCategories()
	if err != nil {
		log.Printf("Failed to fetch categories: %v", err)
		http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
		return
	}

	posts, err := models.GetPostsWithFilters(userID, categoryID, filter)
	if err != nil {
		log.Printf("Failed to fetch posts: %v", err)
		http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
		return
	}

	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
		categoryMap[cat.ID] = cat
	}

	data := map[string]interface{}{
		"Title":          "All Posts",
		"Posts":          posts,
		"Categories":     categories,
		"CategoryMap":    categoryMap,
		"CurrentCategory": categoryID,
		"CurrentFilter":   filter,
		"IsAuthenticated": auth.IsAuthenticated(r),
		"Username":       "",
	}

	utils.AddUserGreetingToData(data, r)
	ui.Render(w, "post_list.html", data)
} */

/* func ListPostsHandler(w http.ResponseWriter, r *http.Request) {
	categoryID, _ := strconv.Atoi(r.URL.Query().Get("category"))
	filter := r.URL.Query().Get("filter")

	var userID int
	var draftCount int
	if auth.IsAuthenticated(r) {
		userID = auth.UserIDFromRequest(r)
		// Get draft count for authenticated users
		var err error
		draftCount, err = models.CountUserDrafts(userID)
		if err != nil {
			log.Printf("Failed to count drafts: %v", err)
			// Continue without draft count
		}
	}

	categories, err := models.GetAllCategories()
	if err != nil {
		log.Printf("Failed to fetch categories: %v", err)
		http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
		return
	}

	posts, err := models.GetPostsWithFilters(userID, categoryID, filter)
	if err != nil {
		log.Printf("Failed to fetch posts: %v", err)
		http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
		return
	}

	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
		categoryMap[cat.ID] = cat
	}

	data := map[string]interface{}{
		"Title":          "All Posts",
		"Posts":          posts,
		"Categories":     categories,
		"CategoryMap":    categoryMap,
		"CurrentCategory": categoryID,
		"CurrentFilter":   filter,
		"IsAuthenticated": auth.IsAuthenticated(r),
		"Username":       "",
		"DraftCount":     draftCount,
	}

	utils.AddUserGreetingToData(data, r)
	ui.Render(w, "post_list.html", data)
} */
 
func ListPostsHandler(w http.ResponseWriter, r *http.Request) {
	categoryID, _ := strconv.Atoi(r.URL.Query().Get("category"))
	filter := r.URL.Query().Get("filter")
	
	var userID int
	var draftCount, trashCount int
	if auth.IsAuthenticated(r) {
		userID = auth.UserIDFromRequest(r)
		// Get draft count for authenticated users
		var err error
		draftCount, err = models.CountUserDrafts(userID)
		if err != nil {
			log.Printf("Failed to count drafts: %v", err)
			// Continue without draft count
		}
		// Get trash count for authenticated users
		trashCount, err = models.CountUserTrash(userID)
		if err != nil {
			log.Printf("Failed to count trash: %v", err)
			// Continue without trash count
		}
	}

	categories, err := models.GetAllCategories()
	if err != nil {
		log.Printf("Failed to fetch categories: %v", err)
		http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
		return
	}

	posts, err := models.GetPostsWithFilters(userID, categoryID, filter)
	if err != nil {
		log.Printf("Failed to fetch posts: %v", err)
		http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
		return
	}

	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
		categoryMap[cat.ID] = cat
	}

	data := map[string]interface{}{
		"Title":          "All Posts",
		"Posts":          posts,
		"Categories":     categories,
		"CategoryMap":    categoryMap,
		"CurrentCategory": categoryID,
		"CurrentFilter":   filter,
		"IsAuthenticated": auth.IsAuthenticated(r),
		"Username":       "",
		"DraftCount":     draftCount,
		"TrashCount":     trashCount,
	}

	utils.AddUserGreetingToData(data, r)
	ui.Render(w, "post_list.html", data)
}

// GET and POST /posts/create
func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method == http.MethodGet {
		categories, _ := models.GetAllCategories()

		data := map[string]interface{}{
			"Categories":     categories,
			"Title":          "Create New Post",
			"IsAuthenticated": true,
			"Username":       "",
			"IsEdit":         false,
		}

		utils.AddUserGreetingToData(data, r)
		ui.Render(w, "create_post.html", data)
		return
	}

	// Handle POST
	title := r.FormValue("title")
	content := r.FormValue("content")
	categoryID, _ := strconv.Atoi(r.FormValue("category_id"))
	action := r.FormValue("action") // "publish" or "save_draft"

	if title == "" || content == "" {
		categories, _ := models.GetAllCategories()
		ui.Render(w, "create_post.html", map[string]interface{}{
			"Error":          "Title and content required",
			"Categories":     categories,
			"Title":          "Create New Post",
			"IsAuthenticated": true,
			"IsEdit":         false,
		})
		return
	}

	status := "published"
	if action == "save_draft" {
		status = "draft"
	}

	err := models.CreatePost(userID, categoryID, title, content, status)
	if err != nil {
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	// Render post list with updated data
	ListPostsHandler(w, r)
}

// GET and POST /posts/edit/{postID}
func EditPostHandler(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Extract post ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodGet {
		// Get the post to edit
		post, err := models.GetPostByID(postID)
		if err != nil {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}

		// Verify the user owns the post
		if post.UserID != userID {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		categories, _ := models.GetAllCategories()

		data := map[string]interface{}{
			"Post":           post,
			"Categories":     categories,
			"Title":          "Edit Post",
			"IsAuthenticated": true,
			"Username":       "",
			"IsEdit":         true,
		}

		utils.AddUserGreetingToData(data, r)
		ui.Render(w, "create_post.html", data)
		return
	}

	// Handle POST (update)
	title := r.FormValue("title")
	content := r.FormValue("content")
	categoryID, _ := strconv.Atoi(r.FormValue("category_id"))
	action := r.FormValue("action") // "publish" or "save_draft"

	if title == "" || content == "" {
		http.Error(w, "Title and content required", http.StatusBadRequest)
		return
	}

	status := "published"
	if action == "save_draft" {
		status = "draft"
	}

	err = models.UpdatePost(postID, userID, categoryID, title, content, status)
	if err != nil {
		http.Error(w, "Failed to update post", http.StatusInternalServerError)
		return
	}

	// Render the updated post detail
	post, _ := models.GetPostByID(postID)
	comments := []map[string]interface{}{} // You should fetch actual comments here

	data := map[string]interface{}{
		"Title":          post.Title,
		"Post":          post,
		"Comments":      comments,
		"IsAuthenticated": true,
		"IsOwner":       true,
	}
	utils.AddUserGreetingToData(data, r)
	ui.Render(w, "post_detail.html", data)
}

// POST /posts/delete/{postID}
func DeletePostHandler(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Extract post ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	err = models.DeletePost(postID, userID)
	if err != nil {
		http.Error(w, "Failed to delete post", http.StatusInternalServerError)
		return
	}

	// Render post list with updated data
	ListPostsHandler(w, r)
}

func PostDetailHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/posts/")
	if path == "" {
			http.Error(w, "Missing post ID", http.StatusBadRequest)
			return
	}

	postID, err := strconv.Atoi(path)
	if err != nil || postID <= 0 {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
	}

	post, err := models.GetPostByID(postID)
	if err != nil {
			if err == sql.ErrNoRows {
					http.Error(w, "Post not found", http.StatusNotFound)
			} else {
					log.Printf("Error fetching post: %v", err)
					http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
	}

	// Fetch actual comments for the post
	comments, err := models.GetCommentsByPost(postID)
	if err != nil {
			log.Printf("Error fetching comments: %v", err)
			http.Error(w, "Failed to load comments", http.StatusInternalServerError)
			return
	}

	// Convert comments to the format expected by the template
	var commentData []map[string]interface{}
	for _, c := range comments {
			// Get username for each comment
			user, err := models.GetUserByID(c.UserID)
			username := "unknown"
			if err == nil {
					username = user.Username
			}

			// Get like/dislike counts for each comment
			likes, dislikes, err := models.CountLikes("comment", c.ID)
			if err != nil {
					log.Printf("Error counting likes for comment %d: %v", c.ID, err)
					likes, dislikes = 0, 0
			}

			commentData = append(commentData, map[string]interface{}{
					"ID":        c.ID,
					"Username":  username,
					"Content":   c.Content,
					"CreatedAt": c.CreatedAt,
					"Likes":     likes,
					"Dislikes":  dislikes,
					"UserID":    c.UserID,
			})
	}

	data := map[string]interface{}{
			"Title":          post.Title,
			"Post":          post,
			"Comments":      commentData,
			"IsAuthenticated": auth.IsAuthenticated(r),
	}

	if auth.IsAuthenticated(r) {
			userID := auth.UserIDFromRequest(r)
			data["UserID"] = userID
			data["IsOwner"] = (post.UserID == userID)
	}

	utils.AddUserGreetingToData(data, r)
	ui.Render(w, "post_detail.html", data)
}

func RestorePostHandler(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
	}

	// Extract post ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
	}
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
	}

	err = models.RestorePost(postID, userID)
	if err != nil {
			ui.Render(w, "post_list.html", map[string]interface{}{
					"Error":          "Failed to restore post",
					"IsAuthenticated": true,
			})
			return
	}

	// Get updated data for rendering
	categories, err := models.GetAllCategories()
	if err != nil {
			log.Printf("Failed to fetch categories: %v", err)
			http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
			return
	}

	// Get trash count
	trashCount, err := models.CountUserTrash(userID)
	if err != nil {
			log.Printf("Failed to count trash: %v", err)
			// Continue with trashCount = 0
	}

	// Get posts with trash filter
	posts, err := models.GetPostsWithFilters(userID, 0, "trash")
	if err != nil {
			log.Printf("Failed to fetch posts: %v", err)
			http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
			return
	}

	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
			categoryMap[cat.ID] = cat
	}

	user, err := models.GetUserByID(userID)
	username := ""
	if err == nil {
			username = user.Username
	}

	data := map[string]interface{}{
			"Title":          "Trash",
			"Posts":          posts,
			"Categories":     categories,
			"CategoryMap":    categoryMap,
			"CurrentCategory": 0,
			"CurrentFilter":  "trash",
			"IsAuthenticated": true,
			"Username":       username,
			"TrashCount":     trashCount,
			"Success":        "Post restored successfully!",
	}

	// Get draft count if needed
	draftCount, err := models.CountUserDrafts(userID)
	if err == nil {
			data["DraftCount"] = draftCount
	}

	ui.Render(w, "post_list.html", data)
}

func DeletePermanentlyHandler(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r)
	if userID == 0 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
	}

	// Extract post ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
	}
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
	}

	err = models.DeletePermanently(postID, userID)
	if err != nil {
			ui.Render(w, "post_list.html", map[string]interface{}{
					"Error":          "Failed to delete post permanently",
					"IsAuthenticated": true,
			})
			return
	}

	// Get updated data for rendering
	categories, err := models.GetAllCategories()
	if err != nil {
			log.Printf("Failed to fetch categories: %v", err)
			http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
			return
	}

	// Get trash count
	trashCount, err := models.CountUserTrash(userID)
	if err != nil {
			log.Printf("Failed to count trash: %v", err)
			trashCount = 0
	}

	// Get posts with trash filter
	posts, err := models.GetPostsWithFilters(userID, 0, "trash")
	if err != nil {
			log.Printf("Failed to fetch posts: %v", err)
			http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
			return
	}

	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
			categoryMap[cat.ID] = cat
	}

	user, err := models.GetUserByID(userID)
	username := ""
	if err == nil {
			username = user.Username
	}

	data := map[string]interface{}{
			"Title":          "Trash",
			"Posts":          posts,
			"Categories":     categories,
			"CategoryMap":    categoryMap,
			"CurrentCategory": 0,
			"CurrentFilter":  "trash",
			"IsAuthenticated": true,
			"Username":       username,
			"TrashCount":     trashCount,
			"Success":        "Post deleted permanently!",
	}

	// Get draft count if needed
	draftCount, err := models.CountUserDrafts(userID)
	if err == nil {
			data["DraftCount"] = draftCount
	}

	ui.Render(w, "post_list.html", data)
}