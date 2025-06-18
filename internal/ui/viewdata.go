package ui

import "literary-lions/internal/models"

// PostFormData contains all data needed for post creation form
type PostFormData struct {
    Categories      []models.Category
    Title           string
    Content         string
    Error           string
    IsAuthenticated bool
    FormData        map[string]string // For repopulating form fields
}

// Can add other view data structures here as needed
type HomePageData struct {
    Posts      []models.Post
    Categories []models.Category
}