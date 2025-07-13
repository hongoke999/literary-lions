package auth

import (
	"literary-lions/internal/contextutil"
	"literary-lions/internal/db"
	"literary-lions/internal/errors"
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

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	layout := "index"
	if r.URL.Path == "/register" || r.FormValue("layout") == "login" {
		layout = "login"
	}

	data := map[string]interface{}{
		"Title":             "Register",
		"ShowRegisterModal": true,
	}

	if layout == "login" {
		data["DontShowCloseButton"] = true
	}

	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}
	if layout == "login" {
		data["Layout"] = "login"
	}

	if r.Method == http.MethodGet {
		ui.Render(w, layout, data)
		return
	}

	email := r.FormValue("email")
	username := r.FormValue("username")
	password := r.FormValue("password")
	data["Email"] = email
	data["username"] = username

	if email == "" || username == "" || password == "" {
		data["Flash"] = "All fields are required"
		data["FlashType"] = "error"
		ui.Render(w, layout, data)
		return
	}

	if userExists(email, username) {
		data["Flash"] = "Email or username already exists"
		data["FlashType"] = "error"
		ui.Render(w, layout, data)
		return
	}

	hash, err := HashPassword(password)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to hash password", err))
		return
	}

	if err := models.CreateUser(email, username, hash); err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Registration failed", err))
		return
	}

	user, err := models.GetUserByEmail(email)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to retrieve user", err))
		return
	}

	token := uuid.NewString()
	if err := models.CreateVerificationToken(user.ID, token); err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to create verification token", err))
		return
	}

	if err := mailer.SendVerificationEmail(email, username, token); err != nil {
		log.Printf("Failed to send verification email: %v", err)
	}

	SetFlashMessage(w, "Registration successful! Please check your email to verify your account.", "success")
	http.Redirect(w, r, "/login?justRegistered=1", http.StatusSeeOther)

}



func VerifyEmailHandler(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Verification token is required", nil))
		return
	}

	userID, err := models.ValidateVerificationToken(token)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid or expired verification token", err))
		return
	}

	// ✅ Update user to mark as verified
	_, err = db.DB.Exec("UPDATE users SET is_verified = 1 WHERE id = ?", userID)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to verify account", err))
		return
	}

	SetFlashMessage(w, "Email verified successfully! You can now log in.", "success")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}



func ForgotPasswordHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Title": "Forgot Password",
	}

	// Inject flash for GET or errors
	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}

	if r.Method == http.MethodGet {
		ui.Render(w, "forgot_password", data)
		return
	}

	email := r.FormValue("email")
	if email == "" {
		SetFlashMessage(w, "Email is required", "error")
		http.Redirect(w, r, "/forgot-password", http.StatusSeeOther)
		return
	}

	user, err := models.GetUserByEmail(email)
	if err != nil {
		// Still redirect with success message — don't leak account existence
		SetFlashMessage(w, "If an account with that email exists, a password reset link has been sent.", "success")
		http.Redirect(w, r, "/forgot-password", http.StatusSeeOther)
		return
	}

	token := uuid.NewString()
	err = models.CreatePasswordResetToken(user.ID, token)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Error processing request", err))
		return
	}

	err = mailer.SendPasswordResetEmail(user.Email, user.Username, token)
	if err != nil {
		log.Printf("Failed to send password reset email: %v", err)
	}

	SetFlashMessage(w, "If an account with that email exists, a password reset link has been sent.", "success")
	http.Redirect(w, r, "/forgot-password", http.StatusSeeOther)
}


func ResetPasswordHandler(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")

	data := map[string]interface{}{
		"Title": "Reset Password",
		"Token": token,
	}

	// Flash for GET render (e.g., coming from redirect)
	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}

	// Show form
	if r.Method == http.MethodGet {
		if token == "" {
			errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Reset token is required", nil))
			return
		}
		ui.Render(w, "reset_password", data)
		return
	}

	// POST form handling
	newPassword := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")
	token = r.FormValue("token")
	data["Token"] = token

	if newPassword == "" || confirmPassword == "" {
		SetFlashMessage(w, "Both password fields are required", "error")
		http.Redirect(w, r, "/reset-password", http.StatusSeeOther)
		return
	}

	if newPassword != confirmPassword {
		SetFlashMessage(w, "Passwords do not match", "error")
		http.Redirect(w, r, "/reset-password", http.StatusSeeOther)
		return
	}

	userID, err := models.ValidatePasswordResetToken(token)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Invalid or expired reset token", err))
		return
	}

	hash, err := HashPassword(newPassword)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Error processing request", err))
		return
	}

	_, err = db.DB.Exec("UPDATE users SET password_hash = ? WHERE id = ?", hash, userID)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Error processing request", err))
		return
	}

	SetFlashMessage(w, "Your password has been reset. You can now log in.", "success")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}


func LoginHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	
	layout := "index"
	if r.URL.Path == "/login" || r.FormValue("layout") == "login" {
		layout = "login"
	}
	data := make(map[string]interface{})

	if r.URL.Query().Get("justRegistered") == "1" {
		data["Title"] = "Registration Successful"
		data["ShowSuccessModal"] = true
		
	} else {
		data["Title"] = "Login"
		data["ShowLoginModal"] = true
	}
	


	if layout == "login" {
		data["Layout"] = "login"
		data["DontShowCloseButton"] = true
	}

	// Inject flash from redirect if present
	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}
	if r.Method == http.MethodGet {
		ui.Render(w, layout, data)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")
	data["Email"] = email

	if email == "" || password == "" {
		data["Flash"] = "Email and password are required"
		data["FlashType"] = "error"
		ui.Render(w, layout, data)
		return
	}

	user, err := models.GetUserByEmail(email)
	if err != nil || !CheckPasswordHash(password, user.PasswordHash) {
		data["Flash"] = "Invalid credentials"
		data["FlashType"] = "error"
		ui.Render(w, layout, data)
		return
	}

	if !user.IsVerified {
		data["Flash"] = "Please verify your email before logging in"
		data["FlashType"] = "error"
		ui.Render(w, layout, data)
		return
	}

	// ✅ Create session and set cookie
	sessionToken := CreateSession(user.ID)
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		Expires:  time.Now().Add(24 * time.Hour),
	})

	// ✅ Set success flash and redirect to home
	SetFlashMessage(w, "Login successful! Welcome back, " + user.Username + "!", "success")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}



func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// Clear the session cookie and remove the session from DB
	cookie, err := r.Cookie("session_token")
	if err == nil {
		db.DB.Exec("DELETE FROM sessions WHERE token = ?", cookie.Value)
		http.SetCookie(w, &http.Cookie{
			Name:    "session_token",
			Value:   "",
			Path:    "/",
			MaxAge:  -1,
			Expires: time.Unix(0, 0),
		})
	}

	SetFlashMessage(w, "You have been successfully logged out.", "success")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// now redundant
/*
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// Step 1: Get category filter from query
	categoryIDStr := r.URL.Query().Get("category")
	sort := r.URL.Query().Get("sort") // e.g., "new", "oldest", "top"
	categoryID := 0
	if categoryIDStr != "" {
		if cid, err := strconv.Atoi(categoryIDStr); err == nil {
			categoryID = cid
		}
	}

	// Step 2: Fetch posts with category filter
	posts, err := models.GetPostsWithFilters(0, categoryID, "", sort)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch posts", err))
		return
	}

	// Step 3: Enrich each post (avatar, comment count, timestamp)
	for i := range posts {
		user, err := models.GetUserByID(posts[i].UserID)
		if err == nil {
			posts[i].AuthorAvatar = user.AvatarURL
		}
		posts[i].Timestamp = posts[i].CreatedAt.Format("Jan 2, 2006")

		count, err := models.CountCommentsForPost(posts[i].ID)
		if err == nil {
			posts[i].CommentCount = count
		}
	}

	// Step 4: Load categories
	categories, err := models.GetAllCategories()
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to load categories", err))
		return
	}

	// Step 5: Render with data
	data := map[string]interface{}{
		"Title":           "All Posts",
		"Posts":           posts,
		"Categories":      categories,
		"SelectedCategory": categoryID,
		"Sort":             sort,
		"IsAuthenticated": IsAuthenticated(r),
	}

	ui.Render(w, "post_list.html", data)
}
*/

func userExists(email, username string) bool {
	var count int
	err := db.DB.QueryRow(`
		SELECT COUNT(*) FROM users 
		WHERE email = ? OR username = ?`, 
		email, username).Scan(&count)
	return err == nil && count > 0
}

func IsAuthenticated(r *http.Request) bool {
	return UserIDFromRequest(r) != 0
}