package views

import (
	"html/template"
	"net/http"
)

// fungsi untuk me-render template HTML
func RenderTemplate(w http.ResponseWriter, path string, data interface{}) {
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}
