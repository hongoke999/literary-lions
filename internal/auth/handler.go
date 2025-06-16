package auth

// Register, login, logout

import (
	"literary-lions/internal/models"
	// "literary-lions/internal/auth"
	"literary-lions/internal/db"
	"literary-lions/internal/ui"
	"net/http"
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

    hash, err := HashPassword(password)
    if err != nil {
        http.Error(w, "Internal error", http.StatusInternalServerError)
        return
    }

    err = models.CreateUser(email, username, hash)
    if err != nil {
        ui.Render(w, "register.html", map[string]string{"Error": "User exists or DB error"})
        return
    }

    http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// GET /login and POST /login
func LoginHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        ui.Render(w, "login.html", nil)
        return
    }

    email := r.FormValue("email")
    password := r.FormValue("password")

    user, err := models.GetUserByEmail(email)
    if err != nil || !CheckPasswordHash(password, user.PasswordHash) {
        ui.Render(w, "login.html", map[string]string{"Error": "Invalid credentials"})
        return
    }

    sessionToken := CreateSession(user.ID)
    http.SetCookie(w, &http.Cookie{
        Name:  "session_token",
        Value: sessionToken,
        Path:  "/",
    })

    http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Logout
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err == nil {
			// Remove from DB
			db.DB.Exec("DELETE FROM sessions WHERE token = ?", cookie.Value)

			// Expire cookie
			http.SetCookie(w, &http.Cookie{
					Name:   "session_token",
					Value:  "",
					MaxAge: -1,
					Path:   "/",
			})
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

