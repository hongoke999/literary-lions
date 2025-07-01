package forum

import (
	"database/sql"
	"fmt"
	"literary-lions/internal/auth"
	"literary-lions/internal/middleware"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// GET /posts
func ListPostsHandler(w http.ResponseWriter, r *http.Request) {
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

	addUserGreetingToData(data, r)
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

		addUserGreetingToData(data, r)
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

		addUserGreetingToData(data, r)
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
	addUserGreetingToData(data, r)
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

	// Dummy comments data with dislike counts
	comments := []map[string]interface{}{
		{
			"ID":        1,
			"Username":  "bookworm",
			"Content":   "Great post!",
			"CreatedAt": time.Now().Add(-2 * time.Hour),
			"Likes":     5,
			"Dislikes":  1,
		},
	}

	data := map[string]interface{}{
		"Title":          post.Title,
		"Post":          post,
		"Comments":      comments,
		"IsAuthenticated": auth.IsAuthenticated(r),
	}

	if auth.IsAuthenticated(r) {
		userID := auth.UserIDFromRequest(r)
		data["IsOwner"] = (post.UserID == userID)
	}

	addUserGreetingToData(data, r)
	ui.Render(w, "post_detail.html", data)
}

func addUserGreetingToData(data map[string]interface{}, r *http.Request) {
	if auth.IsAuthenticated(r) {
		userID := auth.UserIDFromRequest(r)
		user, err := models.GetUserByID(userID) 
		if err == nil {
			data["Username"] = fmt.Sprintf("%v!", user.Username)
		}
	}
}