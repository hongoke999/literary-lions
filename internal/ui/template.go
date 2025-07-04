package ui

import (
	"net/http"
    "literary-lions/internal/view"
)


func Render(w http.ResponseWriter, name string, data any) {
    err := view.Templates.ExecuteTemplate(w, "base.html", data)
    if err != nil {
        http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
    }
}


//old version
/*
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
*/
