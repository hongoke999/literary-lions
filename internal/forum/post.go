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
    posts, err := models.GetPosts()
    if err != nil {
        http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
        return
    }

    data := map[string]interface{}{
        "Title":          "All Posts",
        "Posts":         posts,
        "IsAuthenticated": auth.IsAuthenticated(r),
        "Username": "",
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
	post := map[string]interface{}{
		"ID":        postID,
		"Title":     "Sample Post Title",
		"Content":   "This is a sample post content for post " + postID,
		"Username":  "booklover42",
		"CreatedAt": time.Now(),
		"Likes":     15,
		"Dislikes":  2,
	}

	comments := []map[string]interface{}{
		{
			"ID":        "1",
			"Content":   "Great post! I completely agree with your analysis.",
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