package ui

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/d4ve-p/clonis/internal/database"
	"github.com/robfig/cron/v3"
)

type Handler struct {
	Store *database.Store
}

func New(store *database.Store) *Handler {
	return &Handler{
		Store: store,
	}
}

func (h *Handler) RenderError(w http.ResponseWriter, msg string, err error) {
	if err != nil {
		log.Printf("App Error: %s - %v", msg, err)
	}
	h.renderToast(w, msg, "error")
}

func (h *Handler) RenderSuccess(w http.ResponseWriter, msg string) {
	h.renderToast(w, msg, "success")
}

func (h *Handler) renderToast(w http.ResponseWriter, msg string, kind string) {
	w.Header().Set("HX-Retarget", "#toast")
	w.Header().Set("HX-Reswap", "innerHTML")
	w.Header().Set("X-Clonis-Toast", kind)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	tmpl, templateError := template.ParseFiles("templates/fragments/error_toast.html")
	if templateError != nil {
		log.Printf("Critical error: Missing error_toast.html template: %v", templateError)
		status := http.StatusInternalServerError
		if kind == "success" {
			status = http.StatusOK
		}
		http.Error(w, msg, status)
		return
	}

	data := struct {
		Message string
		Kind    string
	}{
		Message: msg,
		Kind:    kind,
	}

	if executeErr := tmpl.Execute(w, data); executeErr != nil {
		log.Printf("Error rendering toast template: %v", executeErr)
	}
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < 0 {
		return "0 B"
	}
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit && exp < 5; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}

func getRootFolder() string {
	root := strings.TrimSpace(os.Getenv("ROOT_FOLDER"))
	if root == "" {
		root = "/hostfs"
	}
	return filepath.Clean(root)
}

func isWithinRoot(targetPath, rootPath string) bool {
	cleanTarget := filepath.Clean(targetPath)
	cleanRoot := filepath.Clean(rootPath)

	rel, err := filepath.Rel(cleanRoot, cleanTarget)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

func parseCronNext(expr string) (string, bool) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return "Not scheduled", false
	}
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	sched, err := parser.Parse(expr)
	if err != nil {
		return "Invalid cron", true
	}
	next := sched.Next(time.Now())
	if next.IsZero() {
		return "Not scheduled", false
	}
	return next.Format("Jan 02, 15:04"), false
}
