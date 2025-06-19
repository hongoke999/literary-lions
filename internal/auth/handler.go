package auth

// Register, login, logout

import (
	"literary-lions/internal/db"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"log"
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

    // Render login page with success message
    ui.Render(w, "login.html", map[string]interface{}{
        "Success": "Registration successful! Please log in.",
        "IsAuthenticated": false,
    })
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
func LoginHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        ui.Render(w, "login.html", map[string]interface{}{
            "IsAuthenticated": IsAuthenticated(r),
        })
        return
    }

    email := r.FormValue("email")
    password := r.FormValue("password")

    // Basic validation
    if email == "" || password == "" {
        ui.Render(w, "login.html", map[string]interface{}{
            "Error":           "Email and password are required",
            "IsAuthenticated": false,
        })
        return
    }

    user, err := models.GetUserByEmail(email)
    if err != nil {
        ui.Render(w, "login.html", map[string]interface{}{
            "Error":           "Invalid credentials",
            "IsAuthenticated": false,
            "Email":          email, // Preserve the email for better UX
        })
        return
    }

    if !CheckPasswordHash(password, user.PasswordHash) {
        ui.Render(w, "login.html", map[string]interface{}{
            "Error":           "Invalid credentials",
            "IsAuthenticated": false,
            "Email":          email, // Preserve the email for better UX
        })
        return
    }

    // Create session
    sessionToken := CreateSession(user.ID)
    http.SetCookie(w, &http.Cookie{
        Name:     "session_token",
        Value:    sessionToken,
        Path:     "/",
        HttpOnly: true,
        Secure:   false, // Enable in production with HTTPS
        Expires:  time.Now().Add(24 * time.Hour),
    })

    // Get posts and render with success message
    posts, err := models.GetPosts()
    if err != nil {
        ui.Render(w, "post_list.html", map[string]interface{}{
            "Error":          "Failed to load posts",
            "IsAuthenticated": true,
        })
        return
    }
    
    data := map[string]interface{}{
        "Title":            "All Posts",
        "Posts":            posts,
        "IsAuthenticated":  true,
        "Success":          "Login successful! Welcome back, " + user.Username + "!",
    }
    
    ui.Render(w, "post_list.html", data)
}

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

    posts, err := models.GetPosts()
    if err != nil {
        http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
        return
    }
    
    data := map[string]interface{}{
        "Title":          "All Posts",
        "Posts":         posts,
        "IsAuthenticated": false, 
    }    
    ui.Render(w, "post_list.html", data)
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
    log.Println("Root handler called")
    userID := UserIDFromRequest(r)
    log.Printf("User ID from request: %d", userID)

    posts, err := models.GetPosts()
    if err != nil {
        http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
        return
    }
    
    data := map[string]interface{}{
        "Title":          "All Posts",
        "Posts":         posts,
        "IsAuthenticated": false, 
    }    
    ui.Render(w, "post_list.html", data)
}

// Helper function to check authentication
func IsAuthenticated(r *http.Request) bool {
    return UserIDFromRequest(r) != 0
}