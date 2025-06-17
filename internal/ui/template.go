package ui

import (
	"html/template"
	"net/http"
	"path/filepath"
)

func Render(w http.ResponseWriter, name string, data any) {
    files := []string{
        filepath.Join("templates", "layout.html"),
        filepath.Join("templates", name),
    }

    tmpl, err := template.ParseFiles(files...)
    if err != nil {
        http.Error(w, "Template parse error: "+err.Error(), http.StatusInternalServerError)
        return
    }

    err = tmpl.ExecuteTemplate(w, "layout.html", data)
    if err != nil {
        http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
    }
}

