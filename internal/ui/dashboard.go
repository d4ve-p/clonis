package ui

import (
	"html/template"
	"log"
	"net/http"
	"strings"

	"github.com/d4ve-p/clonis/internal/gdrive"
	uimodel "github.com/d4ve-p/clonis/internal/ui-model"
)

func (h *Handler) DashboardHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	paths, err := h.Store.GetPaths()
	if err != nil {
		log.Printf("Dashboard error loading paths: %v", err)
		http.Error(w, "Failed to load backup paths", http.StatusInternalServerError)
		return
	}

	logs, err := h.Store.GetRecentLogs(10)
	if err != nil {
		log.Printf("Dashboard error loading logs: %v", err)
		http.Error(w, "Failed to load activity logs", http.StatusInternalServerError)
		return
	}

	settings, err := h.Store.GetSettings()
	if err != nil {
		log.Printf("Dashboard error loading settings: %v", err)
		http.Error(w, "Failed to load settings", http.StatusInternalServerError)
		return
	}
	if settings == nil {
		settings = map[string]string{}
	}

	driveService := gdrive.Get(h.Store)
	isConnected := driveService != nil && driveService.IsConnected()

	lastRun := "Never"
	latestStatus := "IDLE"
	if len(logs) > 0 {
		lastRun = logs[0].StartedAt.Format("Jan 02, 15:04")
		latestStatus = strings.ToUpper(strings.TrimSpace(logs[0].Status))
		if latestStatus == "" {
			latestStatus = "IDLE"
		}
	}

	nextRun, nextRunErr := parseCronNext(settings["backup_interval"])

	flashType, flashMsg := resolveFlash(r)

	data := uimodel.DashboardData{
		Meta: uimodel.PageMeta{
			Title:       "Dashboard — Clonis Backup Manager",
			Description: "Lightweight, minimal Google Drive backup manager for your server.",
			Robots:      "noindex, nofollow",
		},
		User:         true,
		Paths:        paths,
		PathCount:    len(paths),
		Logs:         logs,
		Settings:     settings,
		DriveLinked:  isConnected,
		LastRun:      lastRun,
		LatestStatus: latestStatus,
		NextRun:      nextRun,
		NextRunError: nextRunErr,
		FlashType:    flashType,
		FlashMessage: flashMsg,
	}

	funcMap := template.FuncMap{
		"formatBytes": formatBytes,
		"statusClass": func(status string) string {
			switch strings.ToUpper(strings.TrimSpace(status)) {
			case "SUCCESS":
				return "badge-success"
			case "IN_PROGRESS", "RUNNING":
				return "badge-running"
			case "SKIPPED":
				return "badge-warning"
			case "CANCELED", "CANCELLED":
				return "badge-neutral"
			case "IDLE":
				return "badge-neutral"
			default:
				return "badge-error"
			}
		},
		"statusLabel": func(status string) string {
			switch strings.ToUpper(strings.TrimSpace(status)) {
			case "IN_PROGRESS":
				return "Running"
			case "SUCCESS":
				return "Success"
			case "SKIPPED":
				return "Skipped"
			case "CANCELED", "CANCELLED":
				return "Canceled"
			case "FAILED", "ERROR":
				return "Failed"
			case "IDLE":
				return "Idle"
			default:
				return status
			}
		},
	}

	tmpl, err := template.New("layout.html").Funcs(funcMap).ParseFiles(
		"templates/layout.html",
		"templates/dashboard.html",
		"templates/fragments/path_list.html",
	)
	if err != nil {
		log.Printf("Template parse error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err = tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("Template execute error: %v", err)
	}
}

func resolveFlash(r *http.Request) (string, string) {
	q := r.URL.Query()
	switch q.Get("saved") {
	case "1":
		return "success", "Configuration saved and scheduler updated."
	}
	switch q.Get("backup") {
	case "started":
		return "success", "Backup started in the background."
	}
	switch q.Get("drive") {
	case "connected":
		return "success", "Google Drive connected successfully."
	case "disconnected":
		return "success", "Google Drive disconnected."
	case "folder_error":
		return "error", "Connected to Google Drive, but failed to initialize backup folders. Check server logs."
	case "auth_error":
		return "error", "Failed to connect Google Drive. Please try again."
	case "denied":
		return "error", "Google Drive authorization was canceled or denied."
	}
	return "", ""
}
