package forum

import (
	"literary-lions/internal/auth"
	"literary-lions/internal/models"
    "literary-lions/internal/errors"
	"net/http"
	"strconv"
	"strings"
)

func AddCommentHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        errors.HandleError(w, errors.NewHTTPError(http.StatusMethodNotAllowed, "Method not allowed", nil))
        return
    }

    postID, err := strconv.Atoi(r.FormValue("post_id"))
    if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", err))
        return
    }

    content := r.FormValue("content")
    userID := auth.UserIDFromRequest(r)

    if content == "" {
        errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Comment cannot be empty", nil))
        return
    }

    err = models.CreateComment(postID, userID, content)
    if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to create comment", err))
        return
    }

    auth.SetFlashMessage(w, "Comment added successfully!", "success")
    http.Redirect(w, r, "/posts/"+strconv.Itoa(postID), http.StatusSeeOther)
}

func EditCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errors.HandleError(w, errors.NewHTTPError(http.StatusMethodNotAllowed, "Method not allowed", nil))
		return
	}

	userID := auth.UserIDFromRequest(r)
	if userID == 0 {
        errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
        errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid comment ID", nil))
		return
	}
	commentID, err := strconv.Atoi(pathParts[3])
	if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid comment ID", err))
		return
	}

	// Authorization: user must own the comment
	comment, err := models.GetCommentByID(commentID)
	if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusNotFound, "Comment not found", err))
		return
	}
	if comment.UserID != userID {
        errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}

	// Validate content
	content := r.FormValue("content")
	if content == "" {
        errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Comment cannot be empty", nil))
		return
	}

	// Update comment
	err = models.UpdateComment(commentID, userID, content)
	if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to update comment", err))
		return
	}

    auth.SetFlashMessage(w, "Comment updated successfully!", "success")
    http.Redirect(w, r, "/posts/"+strconv.Itoa(comment.PostID), http.StatusSeeOther)
}


func DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
    userID := auth.UserIDFromRequest(r)
    if userID == 0 {
        errors.HandleError(w, errors.NewHTTPError( http.StatusUnauthorized,"Unauthorized", nil))
        return
    }

    pathParts := strings.Split(r.URL.Path, "/")
    if len(pathParts) < 4 {
        errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid comment ID", nil))
        return
    }
    commentID, err := strconv.Atoi(pathParts[3])
    if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid comment ID", err))
        return
    }

    comment, err := models.GetCommentByID(commentID)
    if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusNotFound, "Comment not found", err))
        return
    }

    if comment.UserID != userID {
        errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
        return
    }

    err = models.DeleteComment(commentID, userID)
    if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to delete comment", err))
        return
    }

    auth.SetFlashMessage(w, "Comment deleted successfully!", "success")
    http.Redirect(w, r, "/posts/"+strconv.Itoa(comment.PostID), http.StatusSeeOther)
}


// obsolete
/*
func renderPostDetail(w http.ResponseWriter, r *http.Request, postID int) {
    post, err := models.GetPostByID(postID)
    if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusNotFound, "Failed to load post", err))
        return
    }

    comments, err := models.GetCommentsByPost(postID)
    if err != nil {
        errors.HandleError(w, errors.NewHTTPError(http.StatusNotFound, "Failed to load comments", err))
        return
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

    data := map[string]interface{}{
        "Title":          post.Title,
        "Post":          post,
        "Comments":      commentData,
        "User": auth.UserFromRequest(r),
    }
    flash := contextutil.GetFlashFromContext(r)
    if flash != "" {
        data["Flash"] = flash
        data["FlashType"] = "success"
    }


    ui.Render(w, "post", data)
}
*/