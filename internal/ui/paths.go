package ui

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/d4ve-p/clonis/internal/database"
)

func (h *Handler) AddPathHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rawPath := strings.TrimSpace(r.FormValue("path"))
	if rawPath == "" {
		h.RenderError(w, "Path is required.", nil)
		return
	}

	pathStr := filepath.Clean(rawPath)
	root := getRootFolder()
	if !isWithinRoot(pathStr, root) {
		h.RenderError(w, "Path must be inside the allowed backup root.", nil)
		return
	}

	info, err := os.Stat(pathStr)
	if err != nil {
		h.RenderError(w, "Path does not exist or permission denied.", err)
		return
	}

	pathType := "file"
	if info.IsDir() {
		pathType = "folder"
	}

	if err := h.Store.AddPath(pathStr, pathType); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			h.RenderError(w, "That path is already in your backup manifest.", err)
			return
		}
		h.RenderError(w, "Failed to add path to backup manifest.", err)
		return
	}

	h.renderPathsList(w)
}

func (h *Handler) DeletePathHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		h.RenderError(w, "Invalid path ID.", err)
		return
	}

	if err := h.Store.DeletePath(id); err != nil {
		h.RenderError(w, "Failed to remove path from manifest.", err)
		return
	}

	h.renderPathsList(w)
}

func (h *Handler) renderPathsList(w http.ResponseWriter) {
	paths, err := h.Store.GetPaths()
	if err != nil {
		h.RenderError(w, "Failed to fetch backup paths.", err)
		return
	}

	data := struct{ Paths []database.Path }{Paths: paths}

	tmpl, err := template.ParseFiles("templates/fragments/path_list.html")
	if err != nil {
		log.Printf("Path list template parse error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Render error: %v", err)
	}
}
