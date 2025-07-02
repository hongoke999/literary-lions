package forum

import (
	"literary-lions/internal/auth"
	"literary-lions/internal/db"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"literary-lions/internal/utils"
	"net/http"
	"strconv"
	"strings"
)

func AddCommentHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Method not allowed",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    postID, err := strconv.Atoi(r.FormValue("post_id"))
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Invalid post ID",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    content := r.FormValue("content")
    userID := auth.UserIDFromRequest(r)

    if content == "" {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Comment cannot be empty",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    err = models.CreateComment(postID, userID, content)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Failed to create comment",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    // Get updated post data with counts
    post, err := models.GetPostByID(postID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Failed to load post",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    // Get counts for authenticated users
    var draftCount, trashCount int
    if auth.IsAuthenticated(r) {
        draftCount, _ = models.CountUserDrafts(userID)
        trashCount, _ = models.CountUserTrash(userID)
    }

    comments, err := models.GetCommentsByPost(postID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Failed to load comments",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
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
        "IsAuthenticated": auth.IsAuthenticated(r),
        "Success":       "Comment added successfully!",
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

func DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Method not allowed",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    pathParts := strings.Split(r.URL.Path, "/")
    if len(pathParts) < 4 {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Invalid comment ID",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    commentID, err := strconv.Atoi(pathParts[3])
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Invalid comment ID",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    userID := auth.UserIDFromRequest(r)
    if userID == 0 {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // Get the comment to find its post ID
    var postID int
    err = db.DB.QueryRow("SELECT post_id FROM comments WHERE id = ?", commentID).Scan(&postID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Comment not found",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    // Delete the comment
    err = models.DeleteComment(commentID, userID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Failed to delete comment",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    // Get updated post data
    post, err := models.GetPostByID(postID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Failed to load post",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    // Get counts for authenticated users
    var draftCount, trashCount int
    if auth.IsAuthenticated(r) {
        draftCount, _ = models.CountUserDrafts(userID)
        trashCount, _ = models.CountUserTrash(userID)
    }

    comments, err := models.GetCommentsByPost(postID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Failed to load comments",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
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
        "IsAuthenticated": auth.IsAuthenticated(r),
        "Success":       "Comment deleted successfully!",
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