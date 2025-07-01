package auth

import (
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
	if r.Method == http.MethodGet {
		ui.Render(w, "register.html", nil)
		return
	}

	email := r.FormValue("email")
	username := r.FormValue("username")
	password := r.FormValue("password")

	if email == "" || username == "" || password == "" {
		ui.Render(w, "register.html", map[string]string{"Error": "All fields are required"})
		return
	}

	if userExists(email, username) {
		ui.Render(w, "register.html", map[string]string{"Error": "Email or username already exists"})
		return
	}

	hash, err := HashPassword(password)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to hash password", err))
		return
	}

	err = models.CreateUser(email, username, hash)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Registration failed", err))
		return
	}

	user, err := models.GetUserByEmail(email)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to retrieve user", err))
		return
	}

	token := uuid.NewString()
	err = models.CreateVerificationToken(user.ID, token)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to create verification token", err))
		return
	}

	err = mailer.SendVerificationEmail(email, username, token)
	if err != nil {
		log.Printf("Failed to send verification email: %v", err)
	}

	ui.Render(w, "register_success.html", map[string]interface{}{
		"Success":         "Registration successful! Please check your email to verify your account.",
		"IsAuthenticated": false,
	})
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

	user, err := models.GetUserByID(userID)
	if err != nil {
		errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Error verifying account", err))
		return
	}

	ui.Render(w, "verification_success.html", map[string]interface{}{
		"Success":         "Email verified successfully! You can now log in.",
		"Username":        user.Username,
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
		ui.Render(w, "forgot_password_success.html", nil)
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

	ui.Render(w, "forgot_password_success.html", nil)
}

func ResetPasswordHandler(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	
	if r.Method == http.MethodGet {
		if token == "" {
			errors.HandleError(w, errors.NewHTTPError(http.StatusBadRequest, "Reset token is required", nil))
			return
		}
		
		ui.Render(w, "reset_password.html", map[string]interface{}{"Token": token})
		return
	}

	newPassword := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")
	token = r.FormValue("token")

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

	ui.Render(w, "reset_password_success.html", nil)
}

/* func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
			ui.Render(w, "login.html", map[string]interface{}{
					"IsAuthenticated": IsAuthenticated(r),
			})
			return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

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
					"Email":           email,
			})
			return
	}

	if !CheckPasswordHash(password, user.PasswordHash) {
			ui.Render(w, "login.html", map[string]interface{}{
					"Error":           "Invalid credentials",
					"IsAuthenticated": false,
					"Email":           email,
			})
			return
	}

	if !user.IsVerified {
			ui.Render(w, "login.html", map[string]interface{}{
					"Error":           "Please verify your email before logging in",
					"IsAuthenticated": false,
					"Email":           email,
			})
			return
	}

	sessionToken := CreateSession(user.ID)
	http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    sessionToken,
			Path:     "/",
			HttpOnly: true,
			Secure:   false,
			Expires:  time.Now().Add(24 * time.Hour),
	})

	// Get all categories for the filter dropdown
	categories, err := models.GetAllCategories()
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch categories", err))
			return
	}

	// Get posts with no filters initially
	posts, err := models.GetPostsWithFilters(user.ID, 0, "")
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to load posts", err))
			return
	}

	// Create a category map for easy lookup
	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
			categoryMap[cat.ID] = cat
	}

	data := map[string]interface{}{
			"Title":           "All Posts",
			"Posts":           posts,
			"Categories":      categories,
			"CategoryMap":     categoryMap,
			"CurrentCategory": 0,
			"CurrentFilter":   "",
			"IsAuthenticated": true,
			"Success":         "Login successful! Welcome back, " + user.Username + "!",
			"Username":        user.Username,
	}

	ui.Render(w, "post_list.html", data)
} */

/* func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
			ui.Render(w, "login.html", map[string]interface{}{
					"IsAuthenticated": IsAuthenticated(r),
			})
			return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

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
					"Email":           email,
			})
			return
	}

	if !CheckPasswordHash(password, user.PasswordHash) {
			ui.Render(w, "login.html", map[string]interface{}{
					"Error":           "Invalid credentials",
					"IsAuthenticated": false,
					"Email":           email,
			})
			return
	}

	if !user.IsVerified {
			ui.Render(w, "login.html", map[string]interface{}{
					"Error":           "Please verify your email before logging in",
					"IsAuthenticated": false,
					"Email":           email,
			})
			return
	}

	sessionToken := CreateSession(user.ID)
	http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    sessionToken,
			Path:     "/",
			HttpOnly: true,
			Secure:   false,
			Expires:  time.Now().Add(24 * time.Hour),
	})

	// Get draft count
	draftCount, err := models.CountUserDrafts(user.ID)
	if err != nil {
		log.Printf("Failed to count drafts: %v", err)
		// Continue with draftCount = 0
	}

	// Get all categories for the filter dropdown
	categories, err := models.GetAllCategories()
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch categories", err))
			return
	}

	// Get posts with no filters initially
	posts, err := models.GetPostsWithFilters(user.ID, 0, "")
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to load posts", err))
			return
	}

	// Create a category map for easy lookup
	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
			categoryMap[cat.ID] = cat
	}

	data := map[string]interface{}{
			"Title":           "All Posts",
			"Posts":           posts,
			"Categories":      categories,
			"CategoryMap":     categoryMap,
			"CurrentCategory": 0,
			"CurrentFilter":   "",
			"IsAuthenticated": true,
			"Success":         "Login successful! Welcome back, " + user.Username + "!",
			"Username":        user.Username,
			"DraftCount":      draftCount,
	}

	ui.Render(w, "post_list.html", data)
} */

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
			ui.Render(w, "login.html", map[string]interface{}{
					"IsAuthenticated": IsAuthenticated(r),
			})
			return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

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
					"Email":           email,
			})
			return
	}

	if !CheckPasswordHash(password, user.PasswordHash) {
			ui.Render(w, "login.html", map[string]interface{}{
					"Error":           "Invalid credentials",
					"IsAuthenticated": false,
					"Email":           email,
			})
			return
	}

	if !user.IsVerified {
			ui.Render(w, "login.html", map[string]interface{}{
					"Error":           "Please verify your email before logging in",
					"IsAuthenticated": false,
					"Email":           email,
			})
			return
	}

	sessionToken := CreateSession(user.ID)
	http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    sessionToken,
			Path:     "/",
			HttpOnly: true,
			Secure:   false,
			Expires:  time.Now().Add(24 * time.Hour),
	})

	// Get draft and trash counts
	draftCount, err := models.CountUserDrafts(user.ID)
	if err != nil {
		log.Printf("Failed to count drafts: %v", err)
		// Continue with draftCount = 0
	}
	trashCount, err := models.CountUserTrash(user.ID)
	if err != nil {
		log.Printf("Failed to count trash: %v", err)
		// Continue with trashCount = 0
	}

	// Get all categories for the filter dropdown
	categories, err := models.GetAllCategories()
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch categories", err))
			return
	}

	// Get posts with no filters initially
	posts, err := models.GetPostsWithFilters(user.ID, 0, "")
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to load posts", err))
			return
	}

	// Create a category map for easy lookup
	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
			categoryMap[cat.ID] = cat
	}

	data := map[string]interface{}{
			"Title":           "All Posts",
			"Posts":           posts,
			"Categories":      categories,
			"CategoryMap":     categoryMap,
			"CurrentCategory": 0,
			"CurrentFilter":   "",
			"IsAuthenticated": true,
			"Success":         "Login successful! Welcome back, " + user.Username + "!",
			"Username":        user.Username,
			"DraftCount":      draftCount,
			"TrashCount":      trashCount,
	}

	ui.Render(w, "post_list.html", data)
}

/* func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// Clear the session cookie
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

	// Get all categories for the filter dropdown
	categories, err := models.GetAllCategories()
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch categories", err))
			return
	}

	// Get posts with no filters applied
	posts, err := models.GetPostsWithFilters(0, 0, "")
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch posts", err))
			return
	}

	// Create a category map for template lookups
	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
			categoryMap[cat.ID] = cat
	}

	// Prepare all required template data
	data := map[string]interface{}{
			"Title":           "All Posts",
			"Posts":           posts,
			"Categories":      categories,        // For category filter dropdown
			"CategoryMap":     categoryMap,       // For displaying category names
			"CurrentCategory": 0,                 // No category filter
			"CurrentFilter":   "",                // No additional filter
			"IsAuthenticated": false,             // User is logged out
			"Success":         "You have been successfully logged out.",
	}

	ui.Render(w, "post_list.html", data)
} */

/* func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// Clear the session cookie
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

	// Get all categories for the filter dropdown
	categories, err := models.GetAllCategories()
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch categories", err))
			return
	}

	// Get posts with no filters applied
	posts, err := models.GetPostsWithFilters(0, 0, "")
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch posts", err))
			return
	}

	// Create a category map for template lookups
	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
			categoryMap[cat.ID] = cat
	}

	// Prepare all required template data
	data := map[string]interface{}{
			"Title":           "All Posts",
			"Posts":           posts,
			"Categories":      categories,        // For category filter dropdown
			"CategoryMap":     categoryMap,       // For displaying category names
			"CurrentCategory": 0,                 // No category filter
			"CurrentFilter":   "",                // No additional filter
			"IsAuthenticated": false,             // User is logged out
			"Success":         "You have been successfully logged out.",
			"DraftCount":      0,                 // No drafts for logged out users
	}

	ui.Render(w, "post_list.html", data)
} */

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// Clear the session cookie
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

	// Get all categories for the filter dropdown
	categories, err := models.GetAllCategories()
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch categories", err))
			return
	}

	// Get posts with no filters applied
	posts, err := models.GetPostsWithFilters(0, 0, "")
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch posts", err))
			return
	}

	// Create a category map for template lookups
	categoryMap := make(map[int]models.Category)
	for _, cat := range categories {
			categoryMap[cat.ID] = cat
	}

	// Prepare all required template data
	data := map[string]interface{}{
			"Title":           "All Posts",
			"Posts":           posts,
			"Categories":      categories,        // For category filter dropdown
			"CategoryMap":     categoryMap,       // For displaying category names
			"CurrentCategory": 0,                 // No category filter
			"CurrentFilter":   "",                // No additional filter
			"IsAuthenticated": false,             // User is logged out
			"Success":         "You have been successfully logged out.",
			"DraftCount":      0,                 // No drafts for logged out users
			"TrashCount":      0,                 // No trash for logged out users
	}

	ui.Render(w, "post_list.html", data)
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	posts, err := models.GetPostsWithFilters(0, 0, "") // No filters for home page
	if err != nil {
			errors.HandleError(w, errors.NewHTTPError(http.StatusInternalServerError, "Failed to fetch posts", err))
			return
	}
	
	data := map[string]interface{}{
			"Title":           "All Posts",
			"Posts":           posts,
			"IsAuthenticated": IsAuthenticated(r), 
	}    
	ui.Render(w, "post_list.html", data)
}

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