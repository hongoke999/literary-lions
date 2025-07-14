package forum

import (
	"database/sql"
	"fmt"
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
func ListPostsHandler(w http.ResponseWriter, r *http.Request) {
	categoryID, _ := strconv.Atoi(r.URL.Query().Get("category"))
	filter := r.URL.Query().Get("filter")
	sort := r.URL.Query().Get("sort")
	
	var userID int
	var draftCount, trashCount int
	var isAdmin bool
	var username string
	isAuthenticated := auth.IsAuthenticated(r)
	
	if isAuthenticated {
			userID = auth.UserIDFromRequest(r)
			
			// Get user details including admin status
			user, err := models.GetUserByID(userID)
			if err != nil {
					log.Printf("Failed to fetch user details: %v", err)
			} else {
					isAdmin = user.IsAdmin
					username = user.Username
			}

			draftCount, err = models.CountUserDrafts(userID)
			if err != nil {
					log.Printf("Failed to count drafts: %v", err)
			}
			
			trashCount, err = models.CountUserTrash(userID)
			if err != nil {
					log.Printf("Failed to count trash: %v", err)
			}
	}

	categories, err := models.GetAllCategories()
	if err != nil {
			log.Printf("Failed to fetch categories: %v", err)
			http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
			return
	}

	posts, err := models.GetPostsWithFilters(userID, categoryID, filter, sort)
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
			"Title":           "All Posts",
			"Posts":           posts,
			"Categories":      categories,
			"CategoryMap":     categoryMap,
			"CurrentCategory": categoryID,
			"CurrentFilter":   filter,
			"CurrentSort":     sort,
			"IsAuthenticated": isAuthenticated,
			"UserID":          userID,
			"DraftCount":      draftCount,
			"TrashCount":      trashCount,
			"IsAdmin":         isAdmin,
			"Username":        username,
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
		draftCount, _ := models.CountUserDrafts(userID)
		trashCount, _ := models.CountUserTrash(userID)
		user, _:= models.GetUserByID(userID)

		data := map[string]interface{}{
			"Categories":     categories,
			"Title":          "Create New Post",
			"IsAuthenticated": true,
			"UserID":          userID,
			"DraftCount":     draftCount,
			"TrashCount":     trashCount,
			"IsAdmin":        user.IsAdmin,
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

	pathParts := strings.Split(r.URL.Path, "/")
	postID, err := strconv.Atoi(pathParts[3])
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodGet {
		post, err := models.GetPostByID(postID)
		if err != nil {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}

		if post.UserID != userID {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		draftCount, _ := models.CountUserDrafts(userID)
		trashCount, _ := models.CountUserTrash(userID)
		categories, _ := models.GetAllCategories()

		data := map[string]interface{}{
			"Post":           post,
			"Categories":     categories,
			"Title":          "Edit Post",
			"IsAuthenticated": true,
			"DraftCount":     draftCount,
			"TrashCount":     trashCount,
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
	comments, err := models.GetCommentsByPost(postID)
	if err != nil {
			log.Printf("Failed to fetch comments: %v", err)
			comments = []models.Comment{} // Empty slice if error occurs
	}

	var commentData []map[string]interface{}
	for _, c := range comments {
			user, err := models.GetUserByID(c.UserID)
			username := "unknown"
			if err == nil {
					username = user.Username
			}

			likes, dislikes, err := models.CountLikes("comment", c.ID)
			if err != nil {
					likes, dislikes = 0, 0
			}

			// Get user's like status for this comment
			var userLikeStatus int
			if userID != 0 {
					likeStatus, err := models.GetUserLikeStatus("comment", c.ID, userID)
					if err == nil {
							if likeStatus {
									userLikeStatus = 1
							} else {
									userLikeStatus = -1
							}
					}
			}

			commentData = append(commentData, map[string]interface{}{
					"ID":             c.ID,
					"Username":       username,
					"Content":        c.Content,
					"CreatedAt":      c.CreatedAt,
					"Likes":         likes,
					"Dislikes":      dislikes,
					"UserID":        c.UserID,
					"UserLikeStatus": userLikeStatus,
			})
	}

	draftCount, _ := models.CountUserDrafts(userID)
	trashCount, _ := models.CountUserTrash(userID)
	categories, _ := models.GetAllCategories()

	data := map[string]interface{}{
		"Title":          post.Title,
		"Post":          post,
		"Comments":      commentData,
		"IsAuthenticated": true,
		"DraftCount":     draftCount,
		"TrashCount":     trashCount,
		"Categories": 		categories,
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

	var draftCount, trashCount int
	if auth.IsAuthenticated(r) {
			userID := auth.UserIDFromRequest(r)
			draftCount, _ = models.CountUserDrafts(userID)
			trashCount, _ = models.CountUserTrash(userID)
	}

	comments, err := models.GetCommentsByPost(postID)
	if err != nil {
			log.Printf("Error fetching comments: %v", err)
			http.Error(w, "Failed to load comments", http.StatusInternalServerError)
			return
	}

	var commentData []map[string]interface{}
	for _, c := range comments {
			user, err := models.GetUserByID(c.UserID)
			username := "unknown"
			if err == nil {
					username = user.Username
			}

			likes, dislikes, _ := models.CountLikes("comment", c.ID)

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

	// Get user's like status for the post
	var userLikeStatus int // 0 = no vote, 1 = like, -1 = dislike
	if auth.IsAuthenticated(r) {
			userID := auth.UserIDFromRequest(r)
			likeStatus, err := models.GetUserLikeStatus("post", postID, userID)
			if err == nil {
					if likeStatus {
							userLikeStatus = 1
					} else {
							userLikeStatus = -1
					}
			}
	}

	data := map[string]interface{}{
			"Title":          post.Title,
			"Post":          post,
			"Comments":      commentData,
			"IsAuthenticated": auth.IsAuthenticated(r),
			"DraftCount":     draftCount,
			"TrashCount":     trashCount,
			"UserLikeStatus": userLikeStatus, // Add user's like status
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

	// Get posts with trash filter and default sort
	posts, err := models.GetPostsWithFilters(userID, 0, "trash", "latest")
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
			"CurrentSort":    "latest",
			"IsAuthenticated": true,
			"UserID": 		  	userID,
			"IsAdmin":				user.IsAdmin,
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

	// Get posts with trash filter and default sort
	posts, err := models.GetPostsWithFilters(userID, 0, "trash", "latest")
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
			"CurrentSort":    "latest",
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

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
			ListPostsHandler(w, r)
			return
	}

	var userID int
	var draftCount, trashCount int
	isAuthenticated := auth.IsAuthenticated(r)
	
	if isAuthenticated {
			userID = auth.UserIDFromRequest(r)
			var err error
			draftCount, err = models.CountUserDrafts(userID)
			if err != nil {
					log.Printf("Failed to count drafts: %v", err)
			}
			
			trashCount, err = models.CountUserTrash(userID)
			if err != nil {
					log.Printf("Failed to count trash: %v", err)
			}
	}

	posts, err := models.SearchPosts(query, userID)
	if err != nil {
			log.Printf("Search failed: %v", err)
			http.Error(w, "Search failed", http.StatusInternalServerError)
			return
	}

	categories, err := models.GetAllCategories()
	if err != nil {
			log.Printf("Failed to fetch categories: %v", err)
			// Continue with empty categories
	}

	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
			categoryMap[cat.ID] = cat
	}

	data := map[string]interface{}{
			"Title":           fmt.Sprintf("Search Results for '%s'", query),
			"Posts":           posts,
			"Categories":      categories,
			"CategoryMap":     categoryMap,
			"CurrentCategory": 0,
			"CurrentFilter":   "",
			"CurrentSort":     "latest",
			"SearchQuery":     query,
			"IsAuthenticated": isAuthenticated,
			"UserID":          userID,
			"DraftCount":      draftCount,
			"TrashCount":      trashCount,
	}

	utils.AddUserGreetingToData(data, r)
	ui.Render(w, "post_list.html", data)
}