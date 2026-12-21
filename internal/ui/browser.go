package ui

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/d4ve-p/clonis/internal/browser"
)

func (h *Handler) BrowseHandler(w http.ResponseWriter, r *http.Request) {
	root := getRootFolder()
	rawPath := strings.TrimSpace(r.URL.Query().Get("path"))

	var path string
	if rawPath == "" {
		path = root
	} else {
		path = filepath.Clean(rawPath)
		if !isWithinRoot(path, root) {
			path = root
		}
	}

	entries, err := browser.GetPath(path)
	if err != nil {
		log.Printf("Browser error for %q: %v", path, err)
		http.Error(w, "Permission denied or invalid path", http.StatusForbidden)
		return
	}

	tmpl, err := template.ParseFiles("templates/fragments/browser.html")
	if err != nil {
		log.Printf("Browser template parse error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := struct {
		Current string
		Root    string
		Items   []browser.FileItem
	}{
		Current: path,
		Root:    root,
		Items:   entries,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Browser template execute error: %v", err)
	}
}
