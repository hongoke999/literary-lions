package forum

// Handlers for posts
import (
	"fmt"
	"literary-lions/internal/auth"
	"literary-lions/internal/middleware"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"log"
	"net/http"
	"strconv"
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

    // If authenticated, get the username
    addRegisteredUsernameToData(data, r)

    ui.Render(w, "post_list.html", data)
}

// GET and POST /posts/create
func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        categories, _ := models.GetAllCategories()
        log.Println(categories)

        data := map[string]interface{}{
            "Categories":   categories,
            "Title":        "Create New Post",
            "IsAuthenticated": auth.IsAuthenticated(r),
            "Username": "",
        }

        // If authenticated, get the username
        addRegisteredUsernameToData(data, r)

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

func addRegisteredUsernameToData(data map[string]interface{}, r *http.Request) {
    if auth.IsAuthenticated(r) {
        userID := auth.UserIDFromRequest(r)
        user, err := models.GetUserByID(userID) 
        if err == nil {
            data["Username"] = fmt.Sprintf("hello  %v!", user.Username)
        }
    }
}
