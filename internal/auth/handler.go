package auth

// Register, login, logout

import (
	"literary-lions/internal/models"
	"time"

	// "literary-lions/internal/auth"
	"literary-lions/internal/db"
	"literary-lions/internal/ui"
	"net/http"
)

// GET /register and POST /register
// func RegisterHandler(w http.ResponseWriter, r *http.Request) {
//     if r.Method == http.MethodGet {
//         ui.Render(w, "register.html", nil)
//         return
//     }

//     email := r.FormValue("email")
//     username := r.FormValue("username")
//     password := r.FormValue("password")

//     hash, err := HashPassword(password)
//     if err != nil {
//         http.Error(w, "Internal error", http.StatusInternalServerError)
//         return
//     }

//     err = models.CreateUser(email, username, hash)
//     if err != nil {
//         ui.Render(w, "register.html", map[string]string{"Error": "User exists or DB error"})
//         return
//     }

//     http.Redirect(w, r, "/login", http.StatusSeeOther)
// }

// auth/handler.go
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

    http.Redirect(w, r, "/login", http.StatusSeeOther)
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
// func LoginHandler(w http.ResponseWriter, r *http.Request) {
//     if r.Method == http.MethodGet {
//         ui.Render(w, "login.html", nil)
//         return
//     }

//     email := r.FormValue("email")
//     password := r.FormValue("password")

//     user, err := models.GetUserByEmail(email)
//     if err != nil || !CheckPasswordHash(password, user.PasswordHash) {
//         ui.Render(w, "login.html", map[string]string{"Error": "Invalid credentials"})
//         return
//     }

//     sessionToken := CreateSession(user.ID)
//     http.SetCookie(w, &http.Cookie{
//         Name:  "session_token",
//         Value: sessionToken,
//         Path:  "/",
//     })

//     http.Redirect(w, r, "/", http.StatusSeeOther)
// }

// Logout
// func LogoutHandler(w http.ResponseWriter, r *http.Request) {
// 	cookie, err := r.Cookie("session_token")
// 	if err == nil {
// 			// Remove from DB
// 			db.DB.Exec("DELETE FROM sessions WHERE token = ?", cookie.Value)

// 			// Expire cookie
// 			http.SetCookie(w, &http.Cookie{
// 					Name:   "session_token",
// 					Value:  "",
// 					MaxAge: -1,
// 					Path:   "/",
// 			})
// 	}

// 	http.Redirect(w, r, "/", http.StatusSeeOther)
// }

// auth/handler.go
func LoginHandler(w http.ResponseWriter, r *http.Request) {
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
        Secure:   true, // Enable in production with HTTPS
        Expires:  time.Now().Add(24 * time.Hour),
    })

    http.Redirect(w, r, "/posts", http.StatusSeeOther)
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

    http.Redirect(w, r, "/", http.StatusSeeOther)
}
