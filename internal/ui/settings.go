package ui

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/d4ve-p/clonis/internal/scheduler"
	"github.com/robfig/cron/v3"
)

type SettingsHandler struct {
	UI        *Handler
	Scheduler *scheduler.Service
}

func (h *SettingsHandler) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	interval := strings.TrimSpace(r.FormValue("backup_interval"))
	retention := strings.TrimSpace(r.FormValue("retention_count"))

	retentionInt, err := strconv.Atoi(retention)
	if err != nil {
		h.UI.RenderError(w, "Retention count must be a whole number.", err)
		return
	}

	if retentionInt < 1 {
		h.UI.RenderError(w, "Retention count must be at least 1.", nil)
		return
	}

	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	if _, err := parser.Parse(interval); err != nil {
		h.UI.RenderError(w, "Invalid cron format. Example: 0 3 * * *", err)
		return
	}

	if err := h.UI.Store.UpdateSetting("backup_interval", interval); err != nil {
		h.UI.RenderError(w, "Failed to save schedule to database.", err)
		return
	}
	if err := h.UI.Store.UpdateSetting("retention_count", strconv.Itoa(retentionInt)); err != nil {
		h.UI.RenderError(w, "Failed to save retention count to database.", err)
		return
	}

	if h.Scheduler != nil {
		h.Scheduler.Restart()
	}

	w.Header().Set("HX-Redirect", "/?saved=1")
	w.WriteHeader(http.StatusOK)
}
