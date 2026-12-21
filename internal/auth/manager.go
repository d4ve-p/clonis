package auth

import (
	"log"
	"os"
	"sync"
	"time"
)

type Manager struct {
	password string
	sessions map[string]time.Time
	mu       sync.Mutex
}

func New() *Manager {
	pwd := os.Getenv("CLONIS_PASSWORD")
	if pwd == "" {
		pwd = "clonis_admin"
		log.Println("WARNING: CLONIS_PASSWORD is not set; using default password. Set CLONIS_PASSWORD in production.")
	}

	return &Manager{
		password: pwd,
		sessions: make(map[string]time.Time),
	}
}

func (m *Manager) cleanupExpiredLocked(now time.Time) {
	for token, expiry := range m.sessions {
		if now.After(expiry) {
			delete(m.sessions, token)
		}
	}
}