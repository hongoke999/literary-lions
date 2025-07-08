package auth

import (
	"literary-lions/internal/models"
	"literary-lions/internal/ui"
	"net/http"
	"strconv"
)

func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromRequest(r)
	users, err := models.GetAllUsers()
	if err != nil {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Failed to load users: " + err.Error(),
		})
		return
	}

	categories, err := models.GetAllCategories()
	if err != nil {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Failed to load categories: " + err.Error(),
		})
		return
	}

	user, err := models.GetUserByID(userID)
	if err != nil {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Failed to load admin: " + err.Error(),
		})
		return
	}

	data := map[string]interface{}{
		"Title":      "Admin Dashboard",
		"Users":      users,
		"Categories": categories,
		"IsAuthenticated": IsAuthenticated(r),
		"UserID":          userID,
		"IsAdmin":		user.IsAdmin,
		"Username": 	user.Username,
		"IsAdminPage": true,
	}

	ui.Render(w, "admin_dashboard.html", data)
}

func HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Invalid request method",
		})
		return
	}

	userID, err := strconv.Atoi(r.FormValue("user_id"))
	if err != nil {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Invalid user ID",
		})
		return
	}

	if err := models.DeleteUser(userID); err != nil {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Failed to delete user: " + err.Error(),
		})
		return
	}

	// Reload the data and show success message
	users, _ := models.GetAllUsers()
	categories, _ := models.GetAllCategories()
	ui.Render(w, "admin_dashboard.html", map[string]interface{}{
		"Success":    "User deleted successfully",
		"Users":      users,
		"Categories": categories,
	})
}

func HandleCreateCategory(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Invalid request method",
		})
		return
	}

	name := r.FormValue("name")
	if name == "" {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Category name cannot be empty",
		})
		return
	}

	if err := models.CreateCategory(name); err != nil {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Failed to create category: " + err.Error(),
		})
		return
	}

	// Reload the data and show success message
	users, _ := models.GetAllUsers()
	categories, _ := models.GetAllCategories()
	ui.Render(w, "admin_dashboard.html", map[string]interface{}{
		"Success":    "Category created successfully",
		"Users":      users,
		"Categories": categories,
	})
}

func HandleDeleteCategory(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Invalid request method",
		})
		return
	}

	categoryID, err := strconv.Atoi(r.FormValue("category_id"))
	if err != nil {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Invalid category ID",
		})
		return
	}

	if err := models.DeleteCategory(categoryID); err != nil {
		ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Error": "Failed to delete category: " + err.Error(),
		})
		return
	}

	// Reload the data and show success message
	users, _ := models.GetAllUsers()
	categories, _ := models.GetAllCategories()
	ui.Render(w, "admin_dashboard.html", map[string]interface{}{
		"Success":    "Category deleted successfully",
		"Users":      users,
		"Categories": categories,
	})
}

func HandleMakeAdmin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
			ui.Render(w, "admin_dashboard.html", map[string]interface{}{
					"Error": "Invalid request method",
			})
			return
	}

	userID, err := strconv.Atoi(r.FormValue("user_id"))
	if err != nil {
			ui.Render(w, "admin_dashboard.html", map[string]interface{}{
					"Error": "Invalid user ID",
			})
			return
	}

	isAdmin := r.FormValue("is_admin") == "on"

	if err := models.MakeAdmin(userID, isAdmin); err != nil {
			ui.Render(w, "admin_dashboard.html", map[string]interface{}{
					"Error": "Failed to update admin status: " + err.Error(),
			})
			return
	}

	currentUserID := UserIDFromRequest(r)
	currentUser, err := models.GetUserByID(currentUserID)
	if err != nil {
			ui.Render(w, "admin_dashboard.html", map[string]interface{}{
					"Error": "Failed to load user info: " + err.Error(),
			})
			return
	}

	// Reload data and show success
	users, _ := models.GetAllUsers()
	categories, _ := models.GetAllCategories()
	ui.Render(w, "admin_dashboard.html", map[string]interface{}{
			"Success":    "Admin status updated successfully",
			"Users":      users,
			"Categories": categories,
			"IsAuthenticated": IsAuthenticated(r),
			"UserID":        currentUserID,
			"IsAdmin":       currentUser.IsAdmin,
			"Username":     currentUser.Username,
			"IsAdminPage":  true,
	})
}