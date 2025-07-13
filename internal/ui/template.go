package ui

import (
	"net/http"
	"html/template"
	"strings"
	"log"
	"fmt"
	//"path/filepath"
)


var Templates *template.Template

var standalonePages = map[string]bool{
    "login":           true,
    "forgot_password": true,
    "reset_password":  true,
}



// LoadTemplates parses only your base layout and any shared partials.
func LoadTemplates() {
    Templates = template.New("").Funcs(templateFuncs)

    // Parse the base layout
    if _, err := Templates.ParseGlob("templates/base/*.html"); err != nil {
        log.Fatal("Template parsing error (base):", err)
    }

    // Parse any header/footer/partials
    for _, dir := range []string{"templates/layout/*.html", "templates/partials/*.html"} {
        if _, err := Templates.ParseGlob(dir); err != nil {
            log.Fatal("Template parsing error (partials):", err)
        }
    }

    log.Printf("Loaded base templates: %q\n", Templates.DefinedTemplates())
}

// Render clones the shared templates, parses the specific page, then executes base.
func Render(w http.ResponseWriter, name string, data any) {
    // Inject PageCSS if possible
    if m, ok := data.(map[string]interface{}); ok {
        m["PageCSS"] = "pages/" + name + ".css"
    }
    fmt.Println("Rendering layout:", name)


    // 1) Clone the shared Templates (so we don't overwrite them)
    t, err := Templates.Clone()
    if err != nil {
        http.Error(w, "Template clone error: "+err.Error(), http.StatusInternalServerError)
        return
    }

    // 2) Parse just the one page file on demand
    pageFile := fmt.Sprintf("templates/pages/%s.html", name)
    if _, err := t.ParseFiles(pageFile); err != nil {
        http.Error(w, "Template parsing error: "+err.Error(), http.StatusInternalServerError)
        return
    }

    if standalonePages[name] {
        err = t.ExecuteTemplate(w, name+".html", data)       
    } else {
        err = t.ExecuteTemplate(w, "base", data)
    }

    if err != nil {
        http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
    }
}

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