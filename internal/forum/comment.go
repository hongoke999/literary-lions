package forum

import (
	"literary-lions/internal/auth"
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

    renderPostDetail(w, r, postID, "Comment added successfully!")
}

func EditCommentHandler(w http.ResponseWriter, r *http.Request) {
    userID := auth.UserIDFromRequest(r)
    if userID == 0 {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    pathParts := strings.Split(r.URL.Path, "/")
    if len(pathParts) < 4 {
        http.Error(w, "Invalid comment ID", http.StatusBadRequest)
        return
    }
    commentID, err := strconv.Atoi(pathParts[3])
    if err != nil {
        http.Error(w, "Invalid comment ID", http.StatusBadRequest)
        return
    }

    if r.Method == http.MethodGet {
        comment, err := models.GetCommentByID(commentID)
        if err != nil {
            http.Error(w, "Comment not found", http.StatusNotFound)
            return
        }

        if comment.UserID != userID {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }

        post, err := models.GetPostByID(comment.PostID)
        if err != nil {
            http.Error(w, "Post not found", http.StatusNotFound)
            return
        }

        var draftCount, trashCount int
        if auth.IsAuthenticated(r) {
            draftCount, _ = models.CountUserDrafts(userID)
            trashCount, _ = models.CountUserTrash(userID)
        }

        data := map[string]interface{}{
            "Title":          "Edit Comment",
            "Post":          post,
            "Comment":       comment,
            "IsAuthenticated": true,
            "DraftCount":    draftCount,
            "TrashCount":    trashCount,
        }

        utils.AddUserGreetingToData(data, r)
        ui.Render(w, "edit_comment.html", data)
        return
    }

    // Handle POST (update)
    content := r.FormValue("content")
    if content == "" {
        http.Error(w, "Comment cannot be empty", http.StatusBadRequest)
        return
    }

    err = models.UpdateComment(commentID, userID, content)
    if err != nil {
        http.Error(w, "Failed to update comment", http.StatusInternalServerError)
        return
    }

    comment, err := models.GetCommentByID(commentID)
    if err != nil {
        http.Error(w, "Failed to load comment", http.StatusInternalServerError)
        return
    }

    renderPostDetail(w, r, comment.PostID, "Comment updated successfully!")
}

func DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
    userID := auth.UserIDFromRequest(r)
    if userID == 0 {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    pathParts := strings.Split(r.URL.Path, "/")
    if len(pathParts) < 4 {
        http.Error(w, "Invalid comment ID", http.StatusBadRequest)
        return
    }
    commentID, err := strconv.Atoi(pathParts[3])
    if err != nil {
        http.Error(w, "Invalid comment ID", http.StatusBadRequest)
        return
    }

    comment, err := models.GetCommentByID(commentID)
    if err != nil {
        http.Error(w, "Comment not found", http.StatusNotFound)
        return
    }

    if comment.UserID != userID {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    err = models.DeleteComment(commentID, userID)
    if err != nil {
        http.Error(w, "Failed to delete comment", http.StatusInternalServerError)
        return
    }

    renderPostDetail(w, r, comment.PostID, "Comment deleted successfully!")
}

func renderPostDetail(w http.ResponseWriter, r *http.Request, postID int, successMsg string) {
    post, err := models.GetPostByID(postID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Error": "Failed to load post",
            "IsAuthenticated": auth.IsAuthenticated(r),
        })
        return
    }

    var draftCount, trashCount int
    userID := auth.UserIDFromRequest(r)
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
        "Success":       successMsg,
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