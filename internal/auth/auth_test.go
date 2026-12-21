package auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestLoginAndMiddleware(t *testing.T) {
	t.Setenv("CLONIS_PASSWORD", "secret123")
	t.Setenv("APP_URL", "http://localhost:8080")

	mgr := New()
	protected := mgr.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Unauthenticated request redirects to /login
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	protected.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" {
		t.Fatalf("expected redirect to /login, got %d %q", rr.Code, rr.Header().Get("Location"))
	}

	// Static prefix bypasses auth
	req = httptest.NewRequest(http.MethodGet, "/static/favicon.svg", nil)
	rr = httptest.NewRecorder()
	protected.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected static asset to bypass auth, got %d", rr.Code)
	}

	// Wrong password rejected
	form := url.Values{"password": {"wrong"}}
	req = httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr = httptest.NewRecorder()
	mgr.LoginHandler(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password, got %d", rr.Code)
	}

	// Valid password sets HttpOnly SameSite=Lax cookie
	form = url.Values{"password": {"secret123"}}
	req = httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr = httptest.NewRecorder()
	mgr.LoginHandler(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 on valid login, got %d", rr.Code)
	}
	cookies := rr.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie to be set")
	}
	sessionCookie := cookies[0]
	if !sessionCookie.HttpOnly || sessionCookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("unexpected cookie attributes: HttpOnly=%v SameSite=%v", sessionCookie.HttpOnly, sessionCookie.SameSite)
	}

	// Authenticated request succeeds
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(sessionCookie)
	rr = httptest.NewRecorder()
	protected.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid session, got %d", rr.Code)
	}

	// Expired session is rejected and evicted
	mgr.mu.Lock()
	mgr.sessions[sessionCookie.Value] = time.Now().Add(-time.Minute)
	mgr.mu.Unlock()

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(sessionCookie)
	rr = httptest.NewRecorder()
	protected.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect for expired session, got %d", rr.Code)
	}
	mgr.mu.Lock()
	_, stillPresent := mgr.sessions[sessionCookie.Value]
	mgr.mu.Unlock()
	if stillPresent {
		t.Fatal("expected expired session to be removed from map")
	}
}
