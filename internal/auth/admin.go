package auth

import (
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"literary-lions/internal/contextutil"
	"net/http"
	"strconv"
)

func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	user := UserFromRequest(r)

	users, err := models.GetAllUsers()
	if err != nil {
		SetFlashMessage(w, "Failed to load users: " + err.Error(), "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	categories, err := models.GetAllCategories()
	if err != nil {
		SetFlashMessage(w, "Failed to load categories: " + err.Error(), "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	data := map[string]interface{}{
		"Title":       "Admin Dashboard",
		"Users":       users,
		"Categories":  categories,
		"IsAdminPage": true,
		"User":        user,
	}

	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}

	ui.Render(w, "admin_dashboard", data)
}


func HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		SetFlashMessage(w, "Invalid request method", "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	userID, err := strconv.Atoi(r.FormValue("user_id"))
	if err != nil {
		SetFlashMessage(w, "Invalid user ID", "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	if err := models.DeleteUser(userID); err != nil {
		SetFlashMessage(w, "Failed to delete user: " + err.Error(), "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	SetFlashMessage(w, "User deleted successfully", "success")
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}



func HandleCreateCategory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		SetFlashMessage(w, "Invalid request method", "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		SetFlashMessage(w, "Category name cannot be empty", "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	if err := models.CreateCategory(name); err != nil {
		SetFlashMessage(w, "Failed to create category: " + err.Error(), "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	SetFlashMessage(w, "Category created successfully", "success")
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}


func HandleDeleteCategory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		SetFlashMessage(w, "Invalid request method", "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	categoryID, err := strconv.Atoi(r.FormValue("category_id"))
	if err != nil {
		SetFlashMessage(w, "Invalid category ID", "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	if err := models.DeleteCategory(categoryID); err != nil {
		SetFlashMessage(w, "Failed to delete category: " + err.Error(), "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	SetFlashMessage(w, "Category deleted successfully", "success")
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}



func HandleMakeAdmin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		SetFlashMessage(w, "Invalid request method", "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	userID, err := strconv.Atoi(r.FormValue("user_id"))
	if err != nil {
		SetFlashMessage(w, "Invalid user ID", "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	isAdmin := r.FormValue("is_admin") == "on"

	if err := models.MakeAdmin(userID, isAdmin); err != nil {
		SetFlashMessage(w, "Failed to update admin status: " + err.Error(), "error")
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	SetFlashMessage(w, "User admin status updated successfully.", "success")
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

