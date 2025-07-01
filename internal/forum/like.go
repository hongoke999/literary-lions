package forum

import (
	"literary-lions/internal/middleware"
	"log"
	"net/http"
	"strings"
)

// LikePostHandler handles liking a post
func LikePostHandler(w http.ResponseWriter, r *http.Request) {
    pathParts := strings.Split(r.URL.Path, "/")
    if len(pathParts) < 4 {
        http.Error(w, "Invalid post ID", http.StatusBadRequest)
        return
    }
    postID := pathParts[3]

    userID := middleware.GetUserIDFromContext(r)
    if userID == 0 {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }
    
    // TODO: Replace with actual database implementation
    log.Printf("User %d liked post %s", userID, postID)
    
    // Redirect back to the post
    http.Redirect(w, r, "/posts/view/"+postID, http.StatusFound)
}

// DislikePostHandler handles disliking a post
func DislikePostHandler(w http.ResponseWriter, r *http.Request) {
    pathParts := strings.Split(r.URL.Path, "/")
    if len(pathParts) < 4 {
        http.Error(w, "Invalid post ID", http.StatusBadRequest)
        return
    }
    postID := pathParts[3]

    userID := middleware.GetUserIDFromContext(r)
    if userID == 0 {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }
    
    // TODO: Replace with actual database implementation
    log.Printf("User %d disliked post %s", userID, postID)
    
    // Redirect back to the post
    http.Redirect(w, r, "/posts/view/"+postID, http.StatusFound)
}

// LikeCommentHandler handles liking a comment
func LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
    pathParts := strings.Split(r.URL.Path, "/")
    if len(pathParts) < 4 {
        http.Error(w, "Invalid comment ID", http.StatusBadRequest)
        return
    }
    commentID := pathParts[3]

    userID := middleware.GetUserIDFromContext(r)
    if userID == 0 {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }
    
    // TODO: Replace with actual database implementation
    log.Printf("User %d liked comment %s", userID, commentID)
    
    // Redirect back to the post (we'll need to get the post ID from the comment)
    // For now, redirect to home - in real implementation, we'd look up the comment's post
    http.Redirect(w, r, "/", http.StatusFound)
}

// DislikeCommentHandler handles disliking a comment
func DislikeCommentHandler(w http.ResponseWriter, r *http.Request) {
    pathParts := strings.Split(r.URL.Path, "/")
    if len(pathParts) < 4 {
        http.Error(w, "Invalid comment ID", http.StatusBadRequest)
        return
    }
    commentID := pathParts[3]

    userID := middleware.GetUserIDFromContext(r)
    if userID == 0 {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }
    
    // TODO: Replace with actual database implementation
    log.Printf("User %d disliked comment %s", userID, commentID)
    
    // Redirect back to the post (we'll need to get the post ID from the comment)
    // For now, redirect to home - in real implementation, we'd look up the comment's post
    http.Redirect(w, r, "/", http.StatusFound)
}

// Helper function to extract ID from URL path
// func extractIDFromURL(path, prefix string) string {
//     parts := strings.Split(path, "/")
//     for i, part := range parts {
//         if part == prefix && i+1 < len(parts) {
//             return parts[i+1]
//         }
//     }
//     return ""
// }
