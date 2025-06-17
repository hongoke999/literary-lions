package forum

// Handlers for posts
import (
	"literary-lions/internal/middleware"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"net/http"
	"strconv"
)

// GET /posts
func ListPostsHandler(w http.ResponseWriter, r *http.Request) {
    // posts, _ := models.GetPosts()
    ui.Render(w, "post_list.html", nil)
}

// GET and POST /posts/create
func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        categories, _ := models.GetAllCategories()
        ui.Render(w, "create_post.html", categories)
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
    http.Redirect(w, r, "/posts", http.StatusSeeOther)
}
