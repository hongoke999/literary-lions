package forum

import (
	"literary-lions/internal/auth"
	"literary-lions/internal/models"
    "literary-lions/internal/errors"
	"net/http"
	"strconv"
	"strings"
)

func LikePostHandler(w http.ResponseWriter, r *http.Request) {
    handlePostReaction(w, r, true)
}

func DislikePostHandler(w http.ResponseWriter, r *http.Request) {
    handlePostReaction(w, r, false)
}

func handlePostReaction(w http.ResponseWriter, r *http.Request, isLike bool) {
    referer := r.Referer()
	if referer == "" {
		referer = "/" // fallback if missing
	}
    
    user := auth.UserFromRequest(r)
	if user == nil {
        auth.SetFlashMessage(w, "Log in to like/dislike posts", "error")
        http.Redirect(w, r, referer, http.StatusSeeOther)
		return
	}
	postID, err := extractIDFromPath(r.URL.Path, func() string {
		if isLike {
			return "like"
		}
		return "dislike"
	}())
	if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", err))
		return
	}

	err = models.SetLike(user.ID, "post", postID, isLike)
	if err != nil {
        auth.SetFlashMessage(w, "Failed to process your reaction", "error")
        http.Redirect(w, r, referer, http.StatusSeeOther)
		return
	}

    if isLike {
        auth.SetFlashMessage(w, "Post liked", "success")
    } else {
        auth.SetFlashMessage(w, "Post disliked", "success")
    }
    
	http.Redirect(w, r, referer, http.StatusSeeOther)
}


func LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
    handleCommentReaction(w, r, true)
}

func DislikeCommentHandler(w http.ResponseWriter, r *http.Request) {
    handleCommentReaction(w, r, false)
}

func handleCommentReaction(w http.ResponseWriter, r *http.Request, isLike bool) {

    referer := r.Referer()
	if referer == "" {
		referer = "/" // fallback if missing
	}
    
    user := auth.UserFromRequest(r)
	if user == nil {
        auth.SetFlashMessage(w, "Log in to like/dislike comments", "error")
        http.Redirect(w, r, referer, http.StatusSeeOther)
		return
	}
	commentID, err := extractIDFromPath(r.URL.Path, func() string {
		if isLike {
			return "like"
		}
		return "dislike"
	}())
	if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid comment ID", err))
		return
	}

    err = models.SetLike(user.ID, "comment", commentID, isLike)
    if err != nil {
        auth.SetFlashMessage(w, "Failed to process your reaction", "error")
        http.Redirect(w, r, referer, http.StatusSeeOther)
		return
    }

    if isLike {
        auth.SetFlashMessage(w, "Comment liked", "success")
    } else {
        auth.SetFlashMessage(w, "Comment disliked", "success")
    }
    
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

func extractIDFromPath(path, action string) (int, error) {
    parts := strings.Split(path, "/")
    for i, part := range parts {
        if part == action && i+1 < len(parts) {
            return strconv.Atoi(parts[i+1])
        }
    }
    return 0, strconv.ErrSyntax
}