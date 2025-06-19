package forum

// Handlers for posts
import (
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
    
    // Create a map with "Content" key that matches your layout expectation
    data := map[string]interface{}{
        // "Posts": posts, // This will be available as .Content in your template
        "Title":          "All Posts",
        "Posts":         posts,
        "IsAuthenticated": auth.IsAuthenticated(r),
    }

    ui.Render(w, "post_list.html", data)
}

// GET and POST /posts/create
func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        categories, _ := models.GetAllCategories()
        log.Println(categories)

        data := ui.PostFormData{
            Categories: categories,
            Title:     "Create New Post",
            IsAuthenticated: true,
        }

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
    // http.Redirect(w, r, "/posts", http.StatusSeeOther)
    // ui.Render(w, "post_list.html", nil)
    ListPostsHandler(w, r)
}

// func RedirectToPostList(w http.ResponseWriter, r *http.Request) {
//     posts, err := models.GetPosts()
//     if err != nil {
//         http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
//         return
//     }
    
//     // Create a map with "Content" key that matches your layout expectation
//     data := map[string]interface{}{
//         "Title":          "All Posts",
//         "Posts":         posts,
//         "IsAuthenticated": auth.IsAuthenticated(r),
//     }
//     ui.Render(w, "post_list.html", data)
// }
