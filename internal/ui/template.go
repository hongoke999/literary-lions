package ui

import (
	"html/template"
	"net/http"
)

var templates = template.Must(template.ParseGlob("templates/*.html"))

func Render(w http.ResponseWriter, name string, data any) {
    err := templates.ExecuteTemplate(w, name, data)
    if err != nil {
        http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
    }
}
