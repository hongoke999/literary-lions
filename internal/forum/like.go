package forum

// Like/dislike logic
import (
	"literary-lions/internal/auth"
	"literary-lions/internal/models"
	"net/http"
	"strconv"
)

func LikeHandler(w http.ResponseWriter, r *http.Request) {
    userID := auth.UserIDFromRequest(r)
    targetType := r.FormValue("type")
    targetID, _ := strconv.Atoi(r.FormValue("id"))
    action := r.FormValue("action")

    isLike := action == "like"
    _ = models.SetLike(userID, targetType, targetID, isLike)

    http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
}
