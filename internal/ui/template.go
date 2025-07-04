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
	"path/filepath"
	"strings"
)

// templateFuncs holds our custom template functions
var templateFuncs = template.FuncMap{
	"substr": func(s string, start, length int) string {
		if start > len(s) {
			return ""
		}
		if start+length > len(s) {
			return s[start:]
		}
		return s[start : start+length]
	},
	"truncate": func(s string, length int) string {
		if len(s) <= length {
			return s
		}
		return s[:length] + "..."
	},
	"upper": strings.ToUpper,
}

func Render(w http.ResponseWriter, name string, data any) {
	files := []string{
		filepath.Join("templates", "layout.html"),
		filepath.Join("templates", name),
	}

	tmpl := template.New(name).Funcs(templateFuncs)
	tmpl, err := tmpl.ParseFiles(files...)
	if err != nil {
		http.Error(w, "Template parse error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "layout.html", data)
	if err != nil {
		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
	}
}
