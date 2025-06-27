package forum

import (
	"fmt"
	"literary-lions/internal/auth"
	"literary-lions/internal/middleware"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// GET /posts
func ListPostsHandler(w http.ResponseWriter, r *http.Request) {
    // Get filter parameters from query string
    categoryID, _ := strconv.Atoi(r.URL.Query().Get("category"))
    filter := r.URL.Query().Get("filter")
    
    // Get current user ID if authenticated
    var userID int
    if auth.IsAuthenticated(r) {
        userID = auth.UserIDFromRequest(r)
    }

    // Get all categories for the filter dropdown
    categories, err := models.GetAllCategories()
    if err != nil {
        http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
        return
    }

    // Get posts with filters applied
    posts, err := models.GetPostsWithFilters(userID, categoryID, filter)
    if err != nil {
        http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
        return
    }

    // Create a category map for easy lookup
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
    if r.Method == http.MethodGet {
        categories, _ := models.GetAllCategories()

        data := map[string]interface{}{
            "Categories":   categories,
            "Title":        "Create New Post",
            "IsAuthenticated": auth.IsAuthenticated(r),
            "Username": "",
        }

        addUserGreetingToData(data, r)

        ui.Render(w, "create_post.html", data)
        return
    }

    userID := middleware.GetUserIDFromContext(r)
    title := r.FormValue("title")
    content := r.FormValue("content")
    categoryID, _ := strconv.Atoi(r.FormValue("category_id"))

    if title == "" || content == "" {
        ui.Render(w, "create_post.html", map[string]string{"Error": "Title and content required"})
        return
    }

    _ = models.CreatePost(userID, categoryID, title, content)
    ListPostsHandler(w, r)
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

// This handler currently returns dummy data. Replace this with the actual implementation.
func PostDetailHandler(w http.ResponseWriter, r *http.Request) {
	// Extract post ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}
	postID := pathParts[2]

	// Convert to int if needed (assuming your DB uses integer IDs)
	_, err := strconv.Atoi(postID)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// For now, use the dummy data - replace with DB lookup later
    content := `Lately, I’ve been realizing how important it is to slow down and appreciate the little things - like a quiet morning, a deep conversation, or a walk without distractions. Life moves fast, and it’s easy to get caught up in routines and responsibilities. But when we pause, even briefly, we can reconnect with what truly matters and find clarity in the chaos. Here's to making more space for mindfulness and meaning in everyday life.`
    
	post := map[string]interface{}{
		"ID":        postID,
		"Title":     "Taking a Moment to Reflect",
		"Content":   content,
		"Username":  "booklover42",
		"CreatedAt": time.Now(),
		"Likes":     15,
		"Dislikes":  2,
	}

    response := `Great post! It's amazing how much peace we can find in the smallest moments when we just slow down and become present. Thanks for the reminder!`
	comments := []map[string]interface{}{
		{
			"ID":        "1",
			"Content":   response,
			"Username":  "literaryfan",
			"CreatedAt": time.Now().Add(-time.Hour * 2),
			"Likes":     5,
			"Dislikes":  0,
		},
	}

	data := map[string]interface{}{
		"Title":         "Post Details",
		"Post":          post,
		"Comments":      comments,
		"IsAuthenticated": auth.IsAuthenticated(r),
	}

	ui.Render(w, "post_detail.html", data)
}