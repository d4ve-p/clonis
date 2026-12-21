package auth

import (
	"crypto/subtle"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func isSecureCookie() bool {
	return strings.HasPrefix(strings.ToLower(os.Getenv("APP_URL")), "https://")
}

func (m *Manager) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	inputPwd := r.FormValue("password")

	if subtle.ConstantTimeCompare([]byte(inputPwd), []byte(m.password)) != 1 {
		http.Error(w, "Invalid Password", http.StatusUnauthorized)
		return
	}

	token, err := generateToken()
	if err != nil {
		log.Printf("Failed to generate session token: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	now := time.Now()
	expires := now.Add(24 * time.Hour)

	m.mu.Lock()
	m.cleanupExpiredLocked(now)
	m.sessions[token] = expires
	m.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isSecureCookie(),
		Path:     "/",
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (m *Manager) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("session_token")
	if err == nil {
		m.mu.Lock()
		delete(m.sessions, c.Value)
		m.mu.Unlock()
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Expires:  time.Now().Add(-1 * time.Hour),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isSecureCookie(),
		Path:     "/",
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}