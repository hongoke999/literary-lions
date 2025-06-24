package auth

// Register, login, logout

import (
	"literary-lions/internal/db"
	"literary-lions/internal/mail"
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

var mailer = mail.NewMailer(
    "localhost",  // SMTP host
    1025,         // SMTP port
    "",           // username (empty for MailHog)
    "",           // password (empty for MailHog)
    "no-reply@literarylions.dev", // from address
)

// GET /register and POST /register
/* func RegisterHandler(w http.ResponseWriter, r *http.Request) {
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
} */

// var mailer *mail.Mailer // Initialize this in main.go with your SMTP settings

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

    // Get the new user to get their ID
    user, err := models.GetUserByEmail(email)
    if err != nil {
        ui.Render(w, "register.html", map[string]string{"Error": "Registration failed"})
        return
    }

    // Create verification token
    token := uuid.NewString()
    err = models.CreateVerificationToken(user.ID, token)
    if err != nil {
        ui.Render(w, "register.html", map[string]string{"Error": "Registration failed"})
        return
    }

    // Send verification email
    err = mailer.SendVerificationEmail(email, username, token)
    if err != nil {
        log.Printf("Failed to send verification email: %v", err)
    }

    // Render success page (not login page)
    ui.Render(w, "register_success.html", map[string]interface{}{
        "Success": "Registration successful! Please check your email to verify your account.",
        "IsAuthenticated": false,
    })
}

// Add new handlers
func VerifyEmailHandler(w http.ResponseWriter, r *http.Request) {
    token := r.URL.Query().Get("token")
    if token == "" {
        ui.Render(w, "error.html", map[string]interface{}{
            "Code":    400,
            "Message": "Verification token is required",
        })
        return
    }

    userID, err := models.ValidateVerificationToken(token)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Code":    400,
            "Message": "Invalid or expired verification token",
        })
        return
    }

    // Get user details for success message
    user, err := models.GetUserByID(userID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Code":    500,
            "Message": "Error verifying account",
        })
        return
    }

    ui.Render(w, "verification_success.html", map[string]interface{}{
        "Success": "Email verified successfully! You can now log in.",
        "Username": user.Username,
        "IsAuthenticated": false,
    })
}

func ForgotPasswordHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        ui.Render(w, "forgot_password.html", nil)
        return
    }

    email := r.FormValue("email")
    if email == "" {
        ui.Render(w, "forgot_password.html", map[string]string{"Error": "Email is required"})
        return
    }

    user, err := models.GetUserByEmail(email)
    if err != nil {
        // Don't reveal whether email exists or not
        ui.Render(w, "forgot_password_success.html", nil)
        return
    }

    // Create password reset token
    token := uuid.NewString()
    err = models.CreatePasswordResetToken(user.ID, token)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Code":    500,
            "Message": "Error processing request",
        })
        return
    }
    
    // Send password reset email
    err = mailer.SendPasswordResetEmail(user.Email, user.Username, token)
    if err != nil {
        log.Printf("Failed to send password reset email: %v", err)
    }

    ui.Render(w, "forgot_password_success.html", nil)
}

func ResetPasswordHandler(w http.ResponseWriter, r *http.Request) {
    // Get token from URL first (when clicking email link)
    token := r.URL.Query().Get("token")
    
    if r.Method == http.MethodGet {
        if token == "" {
            ui.Render(w, "error.html", map[string]interface{}{
                "Code":    400,
                "Message": "Reset token is required",
            })
            return
        }
        
        // Render the form with the token in a hidden field
        ui.Render(w, "reset_password.html", map[string]interface{}{
            "Token": token,
        })
        return
    }

    // POST method - process password reset
    newPassword := r.FormValue("password")
    confirmPassword := r.FormValue("confirm_password")
    token = r.FormValue("token") // Now getting from form submission

    if newPassword == "" || confirmPassword == "" {
        ui.Render(w, "reset_password.html", map[string]interface{}{
            "Token": token,
            "Error": "Both password fields are required",
        })
        return
    }

    if newPassword != confirmPassword {
        ui.Render(w, "reset_password.html", map[string]interface{}{
            "Token": token,
            "Error": "Passwords do not match",
        })
        return
    }

    userID, err := models.ValidatePasswordResetToken(token)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Code":    400,
            "Message": "Invalid or expired reset token",
        })
        return
    }

    // Update password
    hash, err := HashPassword(newPassword)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Code":    500,
            "Message": "Error processing request",
        })
        return
    }

    _, err = db.DB.Exec("UPDATE users SET password_hash = ? WHERE id = ?", hash, userID)
    if err != nil {
        ui.Render(w, "error.html", map[string]interface{}{
            "Code":    500,
            "Message": "Error processing request",
        })
        return
    }

    ui.Render(w, "reset_password_success.html", nil)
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

    if !user.IsVerified {
        ui.Render(w, "login.html", map[string]interface{}{
            "Error":           "Please verify your email before logging in",
            "IsAuthenticated": false,
            "Email":          email,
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

func IsAuthenticated(r *http.Request) bool {
    return UserIDFromRequest(r) != 0
}