package forum

import (
	"literary-lions/internal/auth"
	"literary-lions/internal/errors"
	"literary-lions/internal/models"
	"log"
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

/*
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
*/

func handlePostReaction(w http.ResponseWriter, r *http.Request, isLike bool) {
	// NEW: Parse context from form data
	context := r.FormValue("context")

	user := auth.UserFromRequest(r)
	if user == nil {
		// MODERNIZED: Prepare data and render page instead of redirecting
		data := map[string]interface{}{
			"Flash": "Log in to like/dislike posts",
			"FlashType":    "error",
		}
		renderContextPage(w, r, context, 0, data) // postID not needed if unauthenticated
		return
	}

	// UNCHANGED: Extract post ID from the URL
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

	post, err := models.GetPostByID(postID)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Post not found", err))
		return
	}

	data := make(map[string]interface{})

	// if err == nil {
	// 	author, err := models.GetUserByID(post.UserID)
	// 	if err == nil {
	// 		data["User"] = author
	// 	}
	// }

	author, authorErr := models.GetUserByID(post.UserID)
	if authorErr == nil {
			data["User"] = author
	} else {
			log.Printf("Failed to fetch author for post %d: %v", post.ID, authorErr)
	}

	if post.UserID == user.ID {
		renderContextPage(w, r, context, postID, data)
		return
	}


	// UNCHANGED: Perform the like/dislike action
	err = models.SetLike(user.ID, "post", postID, isLike)
	if err != nil {
		// MODERNIZED: Inject error flash into data and re-render
		data := map[string]interface{}{
			"Flash": "Failed to process your reaction",
			"FlashType":    "error",
		}
		renderContextPage(w, r, context, postID, data)
		return
	}

	// MODERNIZED: Success flash message into data
	msg := "Post disliked"
	if isLike {
		msg = "Post liked"
	}

	data["Flash"] = msg
	data["FlashType"] = "success"

	// MODERNIZED: Render page based on context instead of redirect
	renderContextPage(w, r, context, postID, data)
}



func LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
    handleCommentReaction(w, r, true)
}

func DislikeCommentHandler(w http.ResponseWriter, r *http.Request) {
    handleCommentReaction(w, r, false)
}

/*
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
*/

func handleCommentReaction(w http.ResponseWriter, r *http.Request, isLike bool) {
	// Parse context from form input
	context := r.FormValue("context")
	if context == "" {
		context = "index" // default context if missing
	}

	data := map[string]interface{}{}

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

	comment, err := models.GetCommentByID(commentID)
	if err != nil {
		log.Printf("Failed to fetch comment %d: %v", commentID, err) // ADD THIS
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Comment not found", err))
		return
	}

	user := auth.UserFromRequest(r)
	if user == nil {
		data["Flash"] = "Log in to like/dislike comments"
		data["FlashType"] = "error"
		renderContextPage(w, r, context, comment.PostID, data)
		return
	}

	log.Printf("Fetched comment: %+v", comment) // ADD THIS

	// if err == nil {
	// 	author, err := models.GetUserByID(comment.UserID)
	// 	if err == nil {
	// 		data["User"] = author
	// 	} else {
	// 		log.Printf("Failed to fetch user %d for comment %d: %v", comment.UserID, comment.ID, err) // ADD THIS
	// 	}
	// }

	author, authorErr := models.GetUserByID(comment.UserID)
if authorErr == nil {
    data["User"] = author
} else {
    log.Printf("Failed to fetch user %d for comment %d: %v", comment.UserID, comment.ID, authorErr)
}

	if comment.UserID == user.ID {
		renderContextPage(w, r, context, comment.PostID, map[string]interface{}{})
		return
	}


	err = models.SetLike(user.ID, "comment", commentID, isLike)
	if err != nil {
		data["Flash"] = "Failed to process your reaction"
		data["FlashType"] = "error"
		renderContextPage(w, r, context, comment.PostID, data)
		return
	}

	if isLike {
		data["Flash"] = "Comment liked"
	} else {
		data["Flash"] = "Comment disliked"
	}

	data["FlashType"] = "success"

	renderContextPage(w, r, context, comment.PostID, data)
}


func extractIDFromPath(path, action string) (int, error) {
    parts := strings.Split(path, "/")
	log.Println("DEBUG extractIDFromPath:")
    log.Println("  Path:", path)
    log.Println("  Action:", action)
    log.Println("  Parts:", parts)
    for i, part := range parts {
        if part == action && i+1 < len(parts) {
            return strconv.Atoi(parts[i+1])
        }
    }
	log.Println("  Failed to extract ID")
    return 0, strconv.ErrSyntax
}

func ReportPostHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	context := r.FormValue("context")

	postID, err := extractIDFromPath(r.URL.Path, "report")
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid post ID", err))
		return
	}

	if user == nil {
		data := map[string]interface{}{
			"Flash":     "You must be logged in to report a post.",
			"FlashType": "error",
		}
		renderContextPage(w, r, context, postID, data)
		return
	}

	// Fake report success – no DB call
	data := map[string]interface{}{
		"Flash":     "Post reported.",
		"FlashType": "success",
	}
	renderContextPage(w, r, context, postID, data)
}

func ReportCommentHandler(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromRequest(r)
	context := r.FormValue("context")

	commentID, err := extractIDFromPath(r.URL.Path, "report")
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid comment ID", err))
		return
	}

	// Fetch post ID associated with the comment
	postID, err := models.GetPostIDForComment(commentID)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to find parent post", err))
		return
	}

	if user == nil {
		data := map[string]interface{}{
			"Flash":     "You must be logged in to report a comment.",
			"FlashType": "error",
		}
		renderContextPage(w, r, context, postID, data)
		return
	}

	// Fake report success – no DB call
	data := map[string]interface{}{
		"Flash":     "Comment reported.",
		"FlashType": "success",
	}
	renderContextPage(w, r, context, postID, data)
}



func renderContextPage(w http.ResponseWriter, r *http.Request, context string, postID int, data map[string]interface{}) {
	switch context {
	case "index":
		auth.RenderIndexPage(w, r, data) // existing render logic for index page

	case "profile":
			userFromData, ok := data["User"].(*models.User)
	if ok && userFromData != nil {
		viewer := auth.UserFromRequest(r)
		if viewer != nil && viewer.ID == userFromData.ID {
			// Same user – show your own profile
			ProfileHandler(w, r, data)
		} else {
			// Different user – show public profile
			PublicProfileHandler(w, r, userFromData, data)
		}
	} else {
		// Fallback if no user info provided – assume self-profile
		ProfileHandler(w, r, data)
	}

	case "post":
		RenderPostDetailPage(w, r, postID, data) // post detail view requires post ID

	default:
		// Fallback: render 400 error if context is unknown
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Unknown rendering context", nil))
	}
}
