package forum

import (
	"literary-lions/internal/auth"
	"literary-lions/internal/middleware"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"literary-lions/internal/utils"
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
    postID, err := extractIDFromPath(r.URL.Path, func() string {
        if isLike {
            return "like"
        }
        return "dislike"
    }())
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error":          "Invalid post ID",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    userID := middleware.GetUserIDFromContext(r)
    if userID == 0 {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error":          "Unauthorized",
            "IsAuthenticated": false,
        })
        return
    }

    err = models.SetLike(userID, "post", postID, isLike)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error":          "Failed to process your reaction",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    // Get updated post data
    post, err := models.GetPostByID(postID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error":          "Failed to load post",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    // Get comments for the post
    comments, err := models.GetCommentsByPost(postID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error":          "Failed to load comments",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    // Prepare comment data
    var commentData []map[string]interface{}
    for _, c := range comments {
        user, err := models.GetUserByID(c.UserID)
        username := "unknown"
        if err == nil {
            username = user.Username
        }

        likes, dislikes, _ := models.CountLikes("comment", c.ID)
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

    // Get user's like status for the post
    var userLikeStatus int // 0 = no vote, 1 = like, -1 = dislike
    likeStatus, err := models.GetUserLikeStatus("post", postID, userID)
    if err == nil {
        if likeStatus {
            userLikeStatus = 1
        } else {
            userLikeStatus = -1
        }
    }

    // Get draft and trash counts if authenticated
    var draftCount, trashCount int
    if auth.IsAuthenticated(r) {
        draftCount, _ = models.CountUserDrafts(userID)
        trashCount, _ = models.CountUserTrash(userID)
    }

    data := map[string]interface{}{
        "Title":          post.Title,
        "Post":          post,
        "Comments":      commentData,
        "IsAuthenticated": auth.IsAuthenticated(r),
        "UserLikeStatus": userLikeStatus,
        "DraftCount":    draftCount,
        "TrashCount":    trashCount,
    }

    if auth.IsAuthenticated(r) {
        data["UserID"] = userID
        data["IsOwner"] = (post.UserID == userID)
    }

    utils.AddUserGreetingToData(data, r)
    ui.Render(w, "post_detail.html", data)
}

func LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
    handleCommentReaction(w, r, true)
}

func DislikeCommentHandler(w http.ResponseWriter, r *http.Request) {
    handleCommentReaction(w, r, false)
}

func handleCommentReaction(w http.ResponseWriter, r *http.Request, isLike bool) {
    commentID, err := extractIDFromPath(r.URL.Path, func() string {
        if isLike {
            return "like"
        }
        return "dislike"
    }())
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error":          "Invalid comment ID",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    userID := middleware.GetUserIDFromContext(r)
    if userID == 0 {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error":          "Unauthorized",
            "IsAuthenticated": false,
        })
        return
    }

    // First get the comment to find its post ID
    comment, err := models.GetCommentByID(commentID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error":          "Comment not found",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    err = models.SetLike(userID, "comment", commentID, isLike)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error":          "Failed to process your reaction",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    // Get updated post data
    post, err := models.GetPostByID(comment.PostID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error":          "Failed to load post",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    // Get comments for the post
    comments, err := models.GetCommentsByPost(comment.PostID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error":          "Failed to load comments",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    // Prepare comment data with updated like status
    var commentData []map[string]interface{}
    for _, c := range comments {
        user, err := models.GetUserByID(c.UserID)
        username := "unknown"
        if err == nil {
            username = user.Username
        }

        likes, dislikes, _ := models.CountLikes("comment", c.ID)
        
        // Get user's like status for this specific comment
        var commentUserLikeStatus int
        if userID != 0 {
            likeStatus, err := models.GetUserLikeStatus("comment", c.ID, userID)
            if err == nil {
                if likeStatus {
                    commentUserLikeStatus = 1
                } else {
                    commentUserLikeStatus = -1
                }
            }
        }

        commentData = append(commentData, map[string]interface{}{
            "ID":             c.ID,
            "Username":       username,
            "Content":        c.Content,
            "CreatedAt":      c.CreatedAt,
            "Likes":         likes,
            "Dislikes":      dislikes,
            "UserID":        c.UserID,
            "UserLikeStatus": commentUserLikeStatus,
        })
    }

    // Get user's like status for the post
    var userLikeStatus int
    if userID != 0 {
        likeStatus, err := models.GetUserLikeStatus("post", comment.PostID, userID)
        if err == nil {
            if likeStatus {
                userLikeStatus = 1
            } else {
                userLikeStatus = -1
            }
        }
    }

    // Get draft and trash counts if authenticated
    var draftCount, trashCount int
    if auth.IsAuthenticated(r) {
        draftCount, _ = models.CountUserDrafts(userID)
        trashCount, _ = models.CountUserTrash(userID)
    }

    data := map[string]interface{}{
        "Title":          post.Title,
        "Post":          post,
        "Comments":      commentData,
        "IsAuthenticated": auth.IsAuthenticated(r),
        "UserLikeStatus": userLikeStatus,
        "DraftCount":    draftCount,
        "TrashCount":    trashCount,
    }

    if auth.IsAuthenticated(r) {
        data["UserID"] = userID
        data["IsOwner"] = (post.UserID == userID)
    }

    utils.AddUserGreetingToData(data, r)
    ui.Render(w, "post_detail.html", data)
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