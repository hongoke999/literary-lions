package forum

// Handlers for comments
import (
	"literary-lions/internal/auth"
	"literary-lions/internal/models"
	"net/http"
	"strconv"
)

func AddCommentHandler(w http.ResponseWriter, r *http.Request) {
    postID, _ := strconv.Atoi(r.FormValue("post_id"))
    content := r.FormValue("content")
    userID := auth.UserIDFromRequest(r)

    if content == "" {
        http.Error(w, "Empty comment", http.StatusBadRequest)
        return
    }

    _ = models.CreateComment(postID, userID, content)
    http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
}
