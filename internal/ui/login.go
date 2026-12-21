package ui

import (
	"html/template"
	"log"
	"net/http"

	uimodel "github.com/d4ve-p/clonis/internal/ui-model"
)

func (h *Handler) ShowLogin(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/login.html",
	)
	if err != nil {
		log.Printf("Login template parse error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	errMsg := ""
	if r.URL.Query().Get("error") != "" {
		errMsg = "Invalid password. Please try again."
	}

	data := uimodel.LoginData{
		Meta: uimodel.PageMeta{
			Title:       "Clonis — Lightweight Google Drive Backup Manager",
			Description: "A lightweight, simple, minimal Google Drive backup manager for Linux and Docker servers.",
			Robots:      "index, follow",
		},
		User:  false,
		Error: errMsg,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("Login template execute error: %v", err)
	}
}
