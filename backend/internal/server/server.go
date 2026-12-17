package server

import (
	"context"
	"crypto/subtle"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"log/slog"
	"net"
	"net/http"
	"safar/api"
	"safar/internal/applications"
	"safar/internal/auth"
	"safar/internal/documents"
	"safar/internal/platform/bootstrap"
	"safar/internal/platform/crypto"
	"safar/internal/platform/httpx"
	"safar/internal/staff"
	"strings"
	"sync"
	"time"
)

type Server struct {
	*bootstrap.App
	limiter limiter
}
type contextKey int

const (
	accountKey contextKey = iota
	csrfKey
)

func account(r *http.Request) auth.Account {
	a, _ := r.Context().Value(accountKey).(auth.Account)
	return a
}
func actor(r *http.Request) staff.Actor {
	a := account(r)
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return staff.Actor{ID: a.ID, Role: a.Role, IP: ip}
}
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer, middleware.Timeout(45*time.Second), s.secure)
	api.HandlerFromMux(s, r)
	return r
}
func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Cache-Control", "no-store")
		p := r.URL.Path
		public := p == "/api/health" || p == "/api/catalog" || strings.HasPrefix(p, "/api/catalog/") || p == "/api/countries" || p == "/api/plans" || p == "/api/auth/csrf" || p == "/api/auth/login" || p == "/api/auth/register" || p == "/api/auth/forgot" || p == "/api/auth/reset"
		cookie, _ := r.Cookie("safar_session")
		csrf := ""
		if cookie != nil {
			a, token, e := s.Auth.Repo.Resolve(r.Context(), crypto.HashToken(cookie.Value))
			if e == nil {
				r = r.WithContext(context.WithValue(r.Context(), accountKey, a))
				csrf = token
			}
		}
		if !public && account(r).ID == "" {
			httpx.Fail(w, 401, "unauthorized")
			return
		}
		if strings.HasPrefix(p, "/api/auth/") && r.Method == http.MethodPost {
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)
			if !s.limiter.allow(ip) {
				httpx.Fail(w, 429, "rate_limited")
				return
			}
		}
		if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" {
			if r.Header.Get("Origin") != s.Config.WebOrigin {
				httpx.Fail(w, 403, "invalid_origin")
				return
			}
			if csrf == "" {
				if c, e := r.Cookie("safar_csrf"); e == nil {
					csrf = c.Value
				}
			}
			provided := r.Header.Get("X-CSRF-Token")
			if csrf == "" || subtle.ConstantTimeCompare([]byte(csrf), []byte(provided)) != 1 {
				httpx.Fail(w, 403, "csrf_invalid")
				return
			}
		}
		r = r.WithContext(context.WithValue(r.Context(), csrfKey, csrf))
		next.ServeHTTP(w, r)
	})
}
func (s *Server) permission(w http.ResponseWriter, r *http.Request, p string) bool {
	if !staff.Can(account(r).Role, p) {
		httpx.Fail(w, 403, "forbidden")
		return false
	}
	return true
}
func result(w http.ResponseWriter, v any, e error) {
	if e != nil {
		failure(w, e)
		return
	}
	httpx.JSON(w, 200, v)
}
func done(w http.ResponseWriter, e error) { result(w, map[string]bool{"ok": true}, e) }
func failure(w http.ResponseWriter, e error) {
	var d *documents.TransitionError
	var a *applications.TransitionError
	if errors.As(e, &d) || errors.As(e, &a) {
		httpx.Fail(w, 409, "transition_forbidden")
		return
	}
	if errors.Is(e, pgx.ErrNoRows) {
		httpx.Fail(w, 404, "not_found")
		return
	}
	code := e.Error()
	known := map[string]bool{"invalid_registration": true, "invalid_credentials": true, "totp_required": true, "ai_consent_required": true, "invalid_language": true, "invalid_profile": true, "profile_incomplete": true, "invalid_birth_date": true, "invalid_step": true, "invalid_document": true, "certification_required": true, "official_reference_required": true, "invalid_submission_date": true}
	if known[code] {
		httpx.Fail(w, 400, code)
		return
	}
	slog.Error("request_failed", "error", e)
	httpx.Fail(w, 500, "server_error")
}

type bucket struct {
	count int
	until time.Time
}
type limiter struct {
	mu    sync.Mutex
	items map[string]bucket
}

func (l *limiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if l.items == nil {
		l.items = map[string]bucket{}
	}
	for k, v := range l.items {
		if now.After(v.until) {
			delete(l.items, k)
		}
	}
	b := l.items[ip]
	if b.until.IsZero() {
		b.until = now.Add(15 * time.Minute)
	}
	b.count++
	l.items[ip] = b
	return b.count <= 30
}
