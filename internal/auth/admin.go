package auth

import (
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"literary-lions/internal/contextutil"
	"net/http"
	"strconv"
)

/*
func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	user := UserFromRequest(r)

	data := map[string]interface{}{
	"Title":       "Admin Dashboard",
	"IsAdminPage": true,
	"User":        user,
	}

	users, err := models.GetAllUsers()
	if err != nil {
		data["Flash"] = "Failed to load users: " + err.Error()
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}
	data["Users"] = users

	// Try loading categories
	categories, err := models.GetAllCategories()
	if err != nil {
		data["Flash"] = "Failed to load categories: " + err.Error()
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}
	data["Categories"] = categories

	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	if flashMsg != "" {
		data["Flash"] = flashMsg
		data["FlashType"] = flashType
	}

	ui.Render(w, "admin_dashboard", data)
}

func HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	user := UserFromRequest(r)
	data := map[string]interface{}{
		"Title":       "Admin Dashboard",
		"IsAdminPage": true,
		"User":        user,
	}

	if r.Method != http.MethodPost {
		data["Flash"] = "Invalid request method"
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	userID, err := strconv.Atoi(r.FormValue("user_id"))
	if err != nil {
		data["Flash"] = "Invalid user ID"
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	if err := models.DeleteUser(userID); err != nil {
		data["Flash"] = "Failed to delete user: " + err.Error()
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	data["Flash"] = "User deleted successfully"
	data["FlashType"] = "success"
	ui.Render(w, "admin_dashboard", data)
}

func HandleCreateCategory(w http.ResponseWriter, r *http.Request) {
	user := UserFromRequest(r)
	data := map[string]interface{}{
		"Title":       "Admin Dashboard",
		"IsAdminPage": true,
		"User":        user,
	}

	if r.Method != http.MethodPost {
		data["Flash"] = "Invalid request method"
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		data["Flash"] = "Category name cannot be empty"
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	if err := models.CreateCategory(name); err != nil {
		data["Flash"] = "Failed to create category: " + err.Error()
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	data["Flash"] = "Category created successfully"
	data["FlashType"] = "success"
	ui.Render(w, "admin_dashboard", data)
}

func HandleDeleteCategory(w http.ResponseWriter, r *http.Request) {
	user := UserFromRequest(r)
	data := map[string]interface{}{
		"Title":       "Admin Dashboard",
		"IsAdminPage": true,
		"User":        user,
	}

	if r.Method != http.MethodPost {
		data["Flash"] = "Invalid request method"
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	categoryID, err := strconv.Atoi(r.FormValue("category_id"))
	if err != nil {
		data["Flash"] = "Invalid category ID"
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	if err := models.DeleteCategory(categoryID); err != nil {
		data["Flash"] = "Failed to delete category: " + err.Error()
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	data["Flash"] = "Category deleted successfully"
	data["FlashType"] = "success"
	ui.Render(w, "admin_dashboard", data)
}

func HandleMakeAdmin(w http.ResponseWriter, r *http.Request) {
	user := UserFromRequest(r)
	data := map[string]interface{}{
		"Title":       "Admin Dashboard",
		"IsAdminPage": true,
		"User":        user,
	}

	if r.Method != http.MethodPost {
		data["Flash"] = "Invalid request method"
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	userID, err := strconv.Atoi(r.FormValue("user_id"))
	if err != nil {
		data["Flash"] = "Invalid user ID"
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	isAdmin := r.FormValue("is_admin") == "on"
	if err := models.MakeAdmin(userID, isAdmin); err != nil {
		data["Flash"] = "Failed to update admin status: " + err.Error()
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}

	data["Flash"] = "User admin status updated successfully."
	data["FlashType"] = "success"
	ui.Render(w, "admin_dashboard", data)
}
*/

func renderAdminDashboard(w http.ResponseWriter, r *http.Request, flash, flashType string) {
	user := UserFromRequest(r)
	data := map[string]interface{}{
		"Title":       "Admin Dashboard",
		"IsAdminPage": true,
		"User":        user,
		"Flash":       flash,
		"FlashType":   flashType,
	}

	users, err := models.GetAllUsers()
	if err != nil {
		data["Flash"] = "Failed to load users: " + err.Error()
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}
	data["Users"] = users

	categories, err := models.GetAllCategories()
	if err != nil {
		data["Flash"] = "Failed to load categories: " + err.Error()
		data["FlashType"] = "error"
		ui.Render(w, "admin_dashboard", data)
		return
	}
	data["Categories"] = categories

	ui.Render(w, "admin_dashboard", data)
}

func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	flashMsg, flashType := contextutil.GetFlashFromContext(r)
	renderAdminDashboard(w, r, flashMsg, flashType)
}

func HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderAdminDashboard(w, r, "Invalid request method", "error")
		return
	}

	userID, err := strconv.Atoi(r.FormValue("user_id"))
	if err != nil {
		renderAdminDashboard(w, r, "Invalid user ID", "error")
		return
	}

	if err := models.DeleteUser(userID); err != nil {
		renderAdminDashboard(w, r, "Failed to delete user: "+err.Error(), "error")
		return
	}

	renderAdminDashboard(w, r, "User deleted successfully", "success")
}

func HandleCreateCategory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderAdminDashboard(w, r, "Invalid request method", "error")
		return
	}

	name := r.FormValue("name")
	if name == "" {
		renderAdminDashboard(w, r, "Category name cannot be empty", "error")
		return
	}

	if err := models.CreateCategory(name); err != nil {
		renderAdminDashboard(w, r, "Failed to create category: "+err.Error(), "error")
		return
	}

	renderAdminDashboard(w, r, "Category created successfully", "success")
}

func HandleDeleteCategory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderAdminDashboard(w, r, "Invalid request method", "error")
		return
	}

	categoryID, err := strconv.Atoi(r.FormValue("category_id"))
	if err != nil {
		renderAdminDashboard(w, r, "Invalid category ID", "error")
		return
	}

	if err := models.DeleteCategory(categoryID); err != nil {
		renderAdminDashboard(w, r, "Failed to delete category: "+err.Error(), "error")
		return
	}

	renderAdminDashboard(w, r, "Category deleted successfully", "success")
}

func HandleMakeAdmin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderAdminDashboard(w, r, "Invalid request method", "error")
		return
	}

	userID, err := strconv.Atoi(r.FormValue("user_id"))
	if err != nil {
		renderAdminDashboard(w, r, "Invalid user ID", "error")
		return
	}

	isAdmin := r.FormValue("is_admin") == "on"
	if err := models.MakeAdmin(userID, isAdmin); err != nil {
		renderAdminDashboard(w, r, "Failed to update admin status: "+err.Error(), "error")
		return
	}

	renderAdminDashboard(w, r, "User admin status updated successfully.", "success")
}
