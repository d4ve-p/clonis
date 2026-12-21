package auth

import (
	"net/http"
	"strings"
	"time"
)

func (m *Manager) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" || strings.HasPrefix(r.URL.Path, "/static/") {
			next.ServeHTTP(w, r)
			return
		}

		c, err := r.Cookie("session_token")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		now := time.Now()
		m.mu.Lock()
		expiry, exists := m.sessions[c.Value]
		if exists && now.After(expiry) {
			delete(m.sessions, c.Value)
			exists = false
		}
		m.mu.Unlock()

		if !exists {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		next.ServeHTTP(w, r)
	})
}