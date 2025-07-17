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
	"strconv"
	"sync"
	"os"

	"github.com/google/uuid"
)

// Singleton mailer instance with sync.Once
var (
	mailerInstance *mail.Mailer
	mailerOnce     sync.Once
)

func mailer() *mail.Mailer {
	mailerOnce.Do(func() {
		// Get mailer configuration from environment
		host := os.Getenv("SMTP_HOST")
		portStr := os.Getenv("SMTP_PORT")
		user := os.Getenv("SMTP_USER")
		pass := os.Getenv("SMTP_PASS")
		from := os.Getenv("MAIL_FROM")

		log.Printf("Initializing mailer with config - Host: %s, Port: %s, User: %s, From: %s", host, portStr, user, from)

		// Convert port and handle errors
		port := 1025 // Default MailHog port
		if portStr != "" {
			var err error
			port, err = strconv.Atoi(portStr)
			if err != nil {
				log.Printf("Invalid SMTP_PORT '%s', using default 1025: %v", portStr, err)
			}
		}

		// Initialize mailer instance
		mailerInstance = mail.NewMailer(
			host,
			port,
			user,
			pass,
			from,
		)
	})
	return mailerInstance
}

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
		if layout == "index" {
			RenderIndexPage(w, r, data)
		} else {
			ui.Render(w, layout, data)
		}
		return
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 || parts[0] == "" {
		data["Flash"] = "Invalid email format"
		data["FlashType"] = "error"
		if layout == "index" {
			RenderIndexPage(w, r, data)
		} else {
			ui.Render(w, layout, data)
		}
		return
	}
	domainParts := strings.Split(parts[1], ".")
	if len(domainParts) < 2 || domainParts[0] == "" || domainParts[1] == "" {
		data["Flash"] = "Invalid email format"
		data["FlashType"] = "error"
		if layout == "index" {
			RenderIndexPage(w, r, data)
		} else {
			ui.Render(w, layout, data)
		}
		return
	}


	if userExists(email, username) {
		data["Flash"] = "Email or username already exists"
		data["FlashType"] = "error"
		if layout == "index" {
			RenderIndexPage(w, r, data)
		} else {
			ui.Render(w, layout, data)
		}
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

	if err := mailer().SendVerificationEmail(email, username, token); err != nil {
		log.Printf("Failed to send verification email: %v", err)
	}

	data["ShowSuccessModal"] = true
	data["Title"] = "Registration successfull"
	data["Flash"] = "Registration successful! Please check your email to verify your account."
	data["FlashType"] = "success"
	data["Layout"] = "login"
	data["DontShowCloseButton"] = true
	ui.Render(w, "login", data)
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

	data := map[string]interface{}{
		"Flash": "Email verified successfully! You can now log in.",
		"FlashType": "success",
	}
	data["Title"] = "Login"
	data["ShowLoginModal"] = true
	data["Layout"] = "login"
	data["DontShowCloseButton"] = true

	ui.Render(w, "login", data)
}

func ResendVerificationHandler(w http.ResponseWriter, r *http.Request) {
	// Parse the form to access posted values
	r.ParseForm()

	// Create a base data map with layout and title
	data := map[string]interface{}{
		"Title":             "Register",
		"ShowSuccessModal":  true,
		"Layout":            "login",
		"DontShowCloseButton": true,
	}

	// Extract email and username from the form (from hidden inputs)
	email := r.FormValue("email")
	username := r.FormValue("username")

	// Preserve these in the template data for reuse
	data["Email"] = email
	data["username"] = username

	// Try to find the user in the database
	user, err := models.GetUserByEmail(email)
	if err != nil {
		data["Flash"] = "Account not found"
		data["FlashType"] = "error"
		ui.Render(w, "login", data)
		return
	}

	// If the user is already verified, no need to resend
	if user.IsVerified {
		data["Flash"] = "Your account is already verified. You can now log in."
		data["FlashType"] = "success"
		data["Title"] = "Login"
		data["ShowSuccessModal"] = false
		data["ShowLoginModal"] = true
		ui.Render(w, "login", data)
		return
	}

	// Create a new verification token for the user
	token := uuid.NewString()
	err = models.CreateVerificationToken(user.ID, token)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to generate token", err))
		return
	}

	// Attempt to send the verification email
	err = mailer().SendVerificationEmail(email, username, token)
	if err != nil {
		// Log the error but still show a success message to the user
		log.Printf("Failed to resend verification email: %v", err)
		data["Flash"] = "Could not send email. Please try again later."
		data["FlashType"] = "error"
		ui.Render(w, "login", data)
		return
	}

	// Show confirmation that a new email has been sent
	data["Flash"] = "Verification email resent. Please check your inbox or spam folder."
	data["FlashType"] = "success"
	ui.Render(w, "login", data)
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
		data["Flash"] = "Email is required"
		data["FlashType"] = "error"
		ui.Render(w, "forgot_password", data)
		return
	}

	user, err := models.GetUserByEmail(email)
	if err != nil {
		data["Flash"] = "If an account with that email exists, a password reset link has been sent."
		data["FlashType"] = "success"
		ui.Render(w, "forgot_password", data)
		return
	}

	token := uuid.NewString()
	err = models.CreatePasswordResetToken(user.ID, token)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Error processing request", err))
		return
	}

	err = mailer().SendPasswordResetEmail(user.Email, user.Username, token)
	if err != nil {
		log.Printf("Failed to send password reset email: %v", err)
	}

	data["Flash"] = "If an account with that email exists, a password reset link has been sent."
	data["FlashType"] = "success"
	ui.Render(w, "forgot_password", data)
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
		data["Flash"] = "Both password fields are required"
		data["FlashType"] = "error"
		ui.Render(w, "reset_password", data)
		return
	}

	if newPassword != confirmPassword {
		data["Flash"] = "Passwords do not match"
		data["FlashType"] = "error"
		ui.Render(w, "reset_password", data)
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

	data["Flash"] = "Your password has been reset. You can now log in."
	data["FlashType"] = "success"
	data["Title"] = "Login"
	data["ShowLoginModal"] = true
	data["DontShowCloseButton"] = true
	ui.Render(w, "login", data)
}


func LoginHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	
	layout := "index"
	if r.URL.Path == "/login" || r.FormValue("layout") == "login" {
		layout = "login"
	}
	data := make(map[string]interface{})

	data["Title"] = "Login"
	data["ShowLoginModal"] = true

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
		if layout == "index" {
			RenderIndexPage(w, r, data)
		} else {
			ui.Render(w, layout, data)
		}
		return
	}

	user, err := models.GetUserByEmail(email)
	if err != nil || !CheckPasswordHash(password, user.PasswordHash) {
		data["Flash"] = "Invalid credentials"
		data["FlashType"] = "error"
		if layout == "index" {
			RenderIndexPage(w, r, data)
		} else {
			ui.Render(w, layout, data)
		}
		return
	}

	if !user.IsVerified {
		token := uuid.NewString()
		err := models.CreateVerificationToken(user.ID, token)
		if err == nil {
			_ = mailer().SendVerificationEmail(user.Email, user.Username, token)
		} else {
			log.Printf("Failed to create verification token during login: %v", err)
		}

		data["Flash"] = "Please verify your email before logging in. We've sent a new verification email."
		data["FlashType"] = "error"
		if layout == "index" {
			RenderIndexPage(w, r, data)
		} else {
			ui.Render(w, layout, data)
		}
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

	

	data["ShowLoginModal"] = false
	data["User"] = user
	data["Flash"] = "Login successful! Welcome back, " + user.Username + "!"
	data["FlashType"] = "success"
	RenderIndexPage(w, r, data)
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
	
	data := make(map[string]interface{})

	data["Flash"] = "You have been successfully logged out."
	data["FlashType"] = "success"
	RenderIndexPage(w, r, data)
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

func RenderIndexPage(w http.ResponseWriter, r *http.Request, data map[string]interface{}) {
	if data == nil {
	data = make(map[string]interface{})
	}

	
	categoryID, _ := strconv.Atoi(r.URL.Query().Get("category"))
	filter := r.URL.Query().Get("filter")
	sort := r.URL.Query().Get("sort")

	user := GetCurrentUser(r)
	userID := GetUserID(user)

	categories, err := models.GetAllCategories()
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch categories", err))
		return
	}

	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
		categoryMap[cat.ID] = cat
	}

	posts, err := models.GetPostsWithFilters(userID, categoryID, filter, sort)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch posts", err))
		return
	}

	for i := range posts {
		if u, err := models.GetUserByID(posts[i].UserID); err == nil {
			posts[i].AuthorAvatar = u.AvatarURL
		}
		posts[i].Timestamp = posts[i].CreatedAt.Format("Jan 2, 2006")
		if count, err := models.CountCommentsForPost(posts[i].ID); err == nil {
			posts[i].CommentCount = count
		}
		if cat, ok := categoryMap[posts[i].CategoryID]; ok {
			posts[i].CategoryName = cat.Name
		}
	}
	
	for i := range posts {
    posts[i].Context = "index"
	}


	data["Title"] = "All Posts"
	data["Posts"] = posts
	data["Categories"] = categories
	data["CategoryMap"] = categoryMap
	data["CurrentCategory"] = categoryID
	data["CurrentFilter"] = filter
	data["CurrentSort"] = sort
	data["Context"] = "index"

	if user != nil {
		data["User"] = user
	}

	ui.Render(w, "index", data)
}
