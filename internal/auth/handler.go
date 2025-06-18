package auth

// Register, login, logout

import (
	"literary-lions/internal/db"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"net/http"
	"time"
)

// GET /register and POST /register
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        ui.Render(w, "register.html", nil)
        return
    }

    email := r.FormValue("email")
    username := r.FormValue("username")
    password := r.FormValue("password")

    // Validate inputs
    if email == "" || username == "" || password == "" {
        ui.Render(w, "register.html", map[string]string{"Error": "All fields are required"})
        return
    }

    // Check if email or username exists
    if userExists(email, username) {
        ui.Render(w, "register.html", map[string]string{"Error": "Email or username already exists"})
        return
    }

    hash, err := HashPassword(password)
    if err != nil {
        http.Error(w, "Internal error", http.StatusInternalServerError)
        return
    }

    err = models.CreateUser(email, username, hash)
    if err != nil {
        ui.Render(w, "register.html", map[string]string{"Error": "Registration failed"})
        return
    }

    // http.Redirect(w, r, "/login", http.StatusOK)
    ui.Render(w, "login.html", nil)
}

func userExists(email, username string) bool {
    var count int
    err := db.DB.QueryRow(`
        SELECT COUNT(*) FROM users 
        WHERE email = ? OR username = ?`, 
        email, username).Scan(&count)
    return err == nil && count > 0
}

// GET /login and POST /login
// auth/handler.go
/* func LoginHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        ui.Render(w, "login.html", nil)
        return
    }

    email := r.FormValue("email")
    password := r.FormValue("password")

    user, err := models.GetUserByEmail(email)
    if err != nil {
        ui.Render(w, "login.html", map[string]string{"Error": "Invalid credentials"})
        return
    }

    if !CheckPasswordHash(password, user.PasswordHash) {
        ui.Render(w, "login.html", map[string]string{"Error": "Invalid credentials"})
        return
    }

    sessionToken := CreateSession(user.ID)
    http.SetCookie(w, &http.Cookie{
        Name:     "session_token",
        Value:    sessionToken,
        Path:     "/",
        HttpOnly: true,
        Secure:   false, // Enable in production with HTTPS
        Expires:  time.Now().Add(24 * time.Hour),
    })

    // Redirect the user to /posts
    // http.Redirect(w, r, "/posts", http.StatusSeeOther)
    RedirectToPosts(w)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    cookie, err := r.Cookie("session_token")
    if err == nil {
        // Remove from DB
        db.DB.Exec("DELETE FROM sessions WHERE token = ?", cookie.Value)

        // Expire cookie
        http.SetCookie(w, &http.Cookie{
            Name:    "session_token",
            Value:   "",
            Path:    "/",
            MaxAge:  -1,
            Expires: time.Unix(0, 0),
        })
    }
    // Force the browser to ignore cached redirects
    // w.Header().Set("Cache-Control", "no-store, must-revalidate")
    // http.Redirect(w, r, "/posts", http.StatusSeeOther)
    RedirectToPosts(w)
}
 */

 // Updated LoginHandler
func LoginHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        ui.Render(w, "login.html", map[string]interface{}{
            "IsAuthenticated": IsAuthenticated(r),
        })
        return
    }

    email := r.FormValue("email")
    password := r.FormValue("password")

    user, err := models.GetUserByEmail(email)
    if err != nil {
        ui.Render(w, "login.html", map[string]interface{}{
            "Error":           "Invalid credentials",
            "IsAuthenticated": false,
        })
        return
    }

    if !CheckPasswordHash(password, user.PasswordHash) {
        ui.Render(w, "login.html", map[string]interface{}{
            "Error":           "Invalid credentials",
            "IsAuthenticated": IsAuthenticated(r),
        })
        return
    }

    sessionToken := CreateSession(user.ID)
    http.SetCookie(w, &http.Cookie{
        Name:     "session_token",
        Value:    sessionToken,
        Path:     "/",
        HttpOnly: true,
        Secure:   false, // Enable in production with HTTPS
        Expires:  time.Now().Add(24 * time.Hour),
    })

    // Redirect to posts with auth status
    // http.Redirect(w, r, "/posts", http.StatusSeeOther)
    RedirectToPosts(w, true)
}

// Updated LogoutHandler
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
    cookie, err := r.Cookie("session_token")
    if err == nil {
        // Remove from DB
        db.DB.Exec("DELETE FROM sessions WHERE token = ?", cookie.Value)
        
        // Expire cookie
        http.SetCookie(w, &http.Cookie{
            Name:    "session_token",
            Value:   "",
            Path:    "/",
            MaxAge:  -1,
            Expires: time.Unix(0, 0),
        })
    }
    
    // Redirect to home page after logout
    // http.Redirect(w, r, "/posts", http.StatusSeeOther)
    RedirectToPosts(w, false)
}

// Helper function to check authentication
func IsAuthenticated(r *http.Request) bool {
    return UserIDFromRequest(r) != 0
}

func RedirectToPosts(w http.ResponseWriter, isAuthenticated bool) {
    posts, err := models.GetPosts()
    if err != nil {
        http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
        return
    }
    
    // Create a map with "Posts" key that matches your layout expectation
    data := map[string]interface{}{
        "Title":          "All Posts",
        "Posts":         posts,
        "IsAuthenticated": isAuthenticated, // Explicitly set to true after login
    }    
    ui.Render(w, "post_list.html", data)
}