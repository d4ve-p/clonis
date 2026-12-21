package ui

import (
	"log"
	"net/http"

	"github.com/d4ve-p/clonis/internal/gdrive"
)

type DriveHandler struct {
	UI      *Handler
	Service *gdrive.Service
}

func (h *DriveHandler) Connect(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		http.Redirect(w, r, "/?drive=auth_error", http.StatusSeeOther)
		return
	}
	url := h.Service.GetAuthURL()
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (h *DriveHandler) Callback(w http.ResponseWriter, r *http.Request) {
	if h.Service == nil {
		http.Redirect(w, r, "/?drive=auth_error", http.StatusSeeOther)
		return
	}

	if oauthErr := r.URL.Query().Get("error"); oauthErr != "" {
		log.Printf("Google Drive OAuth denied/error: %s", oauthErr)
		http.Redirect(w, r, "/?drive=denied", http.StatusSeeOther)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		log.Println("Google Drive OAuth callback missing authorization code")
		http.Redirect(w, r, "/?drive=denied", http.StatusSeeOther)
		return
	}

	// Exchange and Save
	err := h.Service.HandleCallback(r.Context(), code)
	if err != nil {
		log.Printf("Failed to connect Google Drive: %v", err)
		http.Redirect(w, r, "/?drive=auth_error", http.StatusSeeOther)
		return
	}

	folderID, err := h.Service.SetupBackupFolder(r.Context())
	if err != nil {
		log.Printf("Failed to setup initial folders: %v", err)
		http.Redirect(w, r, "/?drive=folder_error", http.StatusSeeOther)
		return
	}

	log.Printf("Google Drive Connected. Target Folder ID: %s", folderID)
	http.Redirect(w, r, "/?drive=connected", http.StatusSeeOther)
}

func (h *DriveHandler) Disconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := h.UI.Store.UpdateSetting("gdrive_token", ""); err != nil {
		log.Printf("Failed to disconnect drive: %v", err)
		http.Redirect(w, r, "/?drive=auth_error", http.StatusSeeOther)
		return
	}

	log.Println("Google Drive Disconnected.")
	http.Redirect(w, r, "/?drive=disconnected", http.StatusSeeOther)
}
