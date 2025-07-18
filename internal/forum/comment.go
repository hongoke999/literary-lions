package forum

import (
	"literary-lions/internal/auth"
	"literary-lions/internal/models"
    "literary-lions/internal/errors"
    "literary-lions/internal/ui"
    "literary-lions/internal/contextutil"
	"net/http"
	"strconv"
	"strings"
    "database/sql"
    "log"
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
		// ✅ CHANGED: Re-render post view instead of throwing hard error
		data := map[string]interface{}{
			"Flash":     "Comment cannot be empty",
			"FlashType": "error",
		}
		RenderPostDetailPage(w, r, postID, data)
		return
	}

	err = models.CreateComment(postID, userID, content)
	if err != nil {
		data := map[string]interface{}{
			"Flash":     "Failed to create comment: " + err.Error(),
			"FlashType": "error",
		}
		RenderPostDetailPage(w, r, postID, data)
		return
	}

	// ✅ CHANGED: No redirect, render post page with flash
	data := map[string]interface{}{
		"Flash":     "Comment added successfully!",
		"FlashType": "success",
	}
	RenderPostDetailPage(w, r, postID, data)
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

	comment, err := models.GetCommentByID(commentID)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusNotFound, "Comment not found", err))
		return
	}
	if comment.UserID != userID {
		errors.HandleError(w, errors.NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil))
		return
	}

	content := r.FormValue("content")
	if content == "" {
		// ✅ CHANGED: Re-render post with flash instead of error
		data := map[string]interface{}{
			"Flash":     "Comment cannot be empty",
			"FlashType": "error",
		}
		RenderPostDetailPage(w, r, comment.PostID, data)
		return
	}

	err = models.UpdateComment(commentID, userID, content)
	if err != nil {
		data := map[string]interface{}{
			"Flash":     "Failed to update comment: " + err.Error(),
			"FlashType": "error",
		}
		RenderPostDetailPage(w, r, comment.PostID, data)
		return
	}

	// ✅ CHANGED: Render post page with success message
	data := map[string]interface{}{
		"Flash":     "Comment updated successfully!",
		"FlashType": "success",
	}
	RenderPostDetailPage(w, r, comment.PostID, data)
}



func DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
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
		data := map[string]interface{}{
			"Flash":     "Failed to delete comment: " + err.Error(),
			"FlashType": "error",
		}
		RenderPostDetailPage(w, r, comment.PostID, data)
		return
	}

	// ✅ CHANGED: Render post page with success message instead of redirect
	data := map[string]interface{}{
		"Flash":     "Comment deleted successfully!",
		"FlashType": "success",
	}
	RenderPostDetailPage(w, r, comment.PostID, data)
}


func RenderPostDetailPage(w http.ResponseWriter, r *http.Request, postID int, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}

	user := auth.UserFromRequest(r)

	post, err := models.GetPostByID(postID)
	if err != nil {
		if err == sql.ErrNoRows {
			errors.HandleError(w, errors.NewHTTPError(http.StatusNotFound, "Post not found", err))
		} else {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Internal server error", err))
			log.Printf("Error fetching post: %v", err)
		}
		return
	}
	post.Context = "post"

	// Format post timestamp
	post.Timestamp = post.CreatedAt.Format("Jan 2, 2006")

	// Load post author and enrich post with avatar/username
	author, err := models.GetUserByID(post.UserID)
	if err == nil {
		post.AuthorAvatar = author.AvatarURL
		post.Username = author.Username
		post.IsOwner = user != nil && author.ID == user.ID
	}

	// Fetch comments and enrich each
	comments, err := models.GetCommentsByPost(postID)
	if err != nil {
		log.Printf("Error fetching comments: %v", err)
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to load comments", err))
		return
	}

	var commentData []map[string]interface{}
	for _, c := range comments {
		commentUser, err := models.GetUserByID(c.UserID)
		username := "unknown"
		avatar := "/static/uploads/account.png"
		if err == nil {
			username = commentUser.Username
			avatar = commentUser.AvatarURL
		}

		likes, dislikes, _ := models.CountLikes("comment", c.ID)

		commentData = append(commentData, map[string]interface{}{
			"ID":        c.ID,
			"Username":  username,
			"Avatar":    avatar,
			"Content":   c.Content,
			"CreatedAt": c.CreatedAt.Format("Jan 2, 2006"),
			"Likes":     likes,
			"Dislikes":  dislikes,
			"NetScore":  c.NetScore(),
			"UserID":    c.UserID,
			"IsOwner":   user != nil && user.ID == c.UserID,
			"Context":   "post",
		})
	}

	// Check if logged-in user liked/disliked the post
	var userLikeStatus int // 0 = none, 1 = like, -1 = dislike
	isOwner := false
	if user != nil {
		isOwner = post.UserID == user.ID
		likeStatus, err := models.GetUserLikeStatus("post", postID, user.ID)
		if err == nil {
			if likeStatus {
				userLikeStatus = 1
			} else {
				userLikeStatus = -1
			}
		}
	}

	// Inject core data
	data["Title"] = post.Title
	data["Post"] = post
	data["Comments"] = commentData
	data["User"] = user
	data["UserLikeStatus"] = userLikeStatus
	data["IsOwner"] = isOwner
	data["Context"] = "post" 

	// Optionally pull flash from context if not already in data
	if _, ok := data["Flash"]; !ok {
		flashMsg, flashType := contextutil.GetFlashFromContext(r)
		if flashMsg != "" {
			data["Flash"] = flashMsg
			data["FlashType"] = flashType
		}
	}

	ui.Render(w, "post", data)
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