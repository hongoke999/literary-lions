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
    "strings"
    "database/sql"
    "errors"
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
    }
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
            "IsAuthenticated": true,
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
    ListPostsHandler(w, r)
}

func PostDetailHandler(w http.ResponseWriter, r *http.Request) {

parts := strings.SplitN(r.URL.Path, "/", 3)
if len(parts) < 3 {
    http.NotFound(w, r)
    return
}

id, err := strconv.Atoi(parts[2])
if err != nil {
    http.NotFound(w, r)
    return
}

post, err := models.GetPostByID(id)
if err != nil {
    if errors.Is(err, sql.ErrNoRows) {
        http.NotFound(w, r)
        return
    }
    middleware.RenderServerError(w)
    return
}

comments, err := models.GetCommentsByPost(id)
if err != nil {
    middleware.RenderServerError(w)
    return
}

for i := range comments {
    likes, dislikes, err := models.CountLikes("comment", comments[i].ID)
    if err != nil {
        middleware.RenderServerError(w)
        return
    }
    comments[i].Likes = likes
    comments[i].Dislikes = dislikes
}

likes, dislikes, err := models.CountLikes("post", id)
if err != nil {
    middleware.RenderServerError(w)
    return
}

data := map[string]interface{}{
    "Title": post.Title,
    "Post": post,
    "Comments": comments,
    "IsAuthenticated": auth.IsAuthenticated(r),
    "Likes": likes,
    "Dislikes": dislikes,
}

ui.Render(w, "post_detail.html", data)
}