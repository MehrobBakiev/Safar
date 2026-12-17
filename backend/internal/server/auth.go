package server

import (
	"net/http"
	"safar/internal/auth"
	"safar/internal/platform/crypto"
	"safar/internal/platform/httpx"
	"strings"
	"time"
)

func (s *Server) Health(w http.ResponseWriter, r *http.Request) {
	if e := s.Pool.Ping(r.Context()); e != nil {
		httpx.Fail(w, 503, "database_unavailable")
		return
	}
	httpx.JSON(w, 200, map[string]string{"status": "ok"})
}
func (s *Server) CSRF(w http.ResponseWriter, r *http.Request) {
	token := crypto.Token()
	if existing, ok := r.Context().Value(csrfKey).(string); ok && existing != "" {
		token = existing
	}
	http.SetCookie(w, &http.Cookie{Name: "safar_csrf", Value: token, Path: "/", HttpOnly: true, Secure: s.Config.CookieSecure, SameSite: http.SameSiteLaxMode, MaxAge: 3600})
	httpx.JSON(w, 200, map[string]string{"csrf_token": token})
}
func (s *Server) session(w http.ResponseWriter, r *http.Request, a auth.Account) {
	token := crypto.Token()
	csrf := crypto.Token()
	if e := s.Auth.Repo.Session(r.Context(), crypto.HashToken(token), csrf, a.ID); e != nil {
		failure(w, e)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "safar_session", Value: token, Path: "/", HttpOnly: true, Secure: s.Config.CookieSecure, SameSite: http.SameSiteLaxMode, MaxAge: 7 * 24 * 3600})
	httpx.JSON(w, 200, map[string]any{"account": a, "csrf_token": csrf})
}
func (s *Server) Register(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
		Personal bool   `json:"personal_consent"`
		AI       bool   `json:"ai_consent"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	a, e := s.Auth.Register(r.Context(), b.Email, b.Name, b.Password, b.Personal, b.AI)
	if e != nil {
		failure(w, e)
		return
	}
	s.session(w, r, a)
}
func (s *Server) Login(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		TOTP     string `json:"totp"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	a, e := s.Auth.Login(r.Context(), b.Email, b.Password, b.TOTP)
	if e != nil {
		httpx.Fail(w, 401, "invalid_credentials")
		return
	}
	s.session(w, r, a)
}
func (s *Server) Me(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, 200, map[string]any{"account": account(r), "csrf_token": r.Context().Value(csrfKey)})
}
func (s *Server) Logout(w http.ResponseWriter, r *http.Request) {
	if c, e := r.Cookie("safar_session"); e == nil {
		if e = s.Auth.Repo.Logout(r.Context(), crypto.HashToken(c.Value)); e != nil {
			failure(w, e)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: "safar_session", Path: "/", Value: "", MaxAge: -1, HttpOnly: true, Secure: s.Config.CookieSecure, SameSite: http.SameSiteLaxMode})
	done(w, nil)
}
func (s *Server) Forgot(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Email  string `json:"email"`
		Locale string `json:"locale"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	done(w, s.Auth.Forgot(r.Context(), b.Email, b.Locale))
}
func (s *Server) Reset(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	if len(b.Password) < 12 || len(b.Password) > 128 || b.Token == "" {
		httpx.Fail(w, 400, "invalid_registration")
		return
	}
	done(w, s.Auth.Repo.Reset(r.Context(), crypto.HashToken(b.Token), crypto.Password(b.Password)))
}
func (s *Server) GetConsents(w http.ResponseWriter, r *http.Request) {
	v, e := s.Auth.Repo.Consents(r.Context(), account(r).ID)
	result(w, v, e)
}
func (s *Server) SaveConsent(w http.ResponseWriter, r *http.Request) {
	var b struct {
		AI bool `json:"ai_consent"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	done(w, s.Auth.Repo.Consent(r.Context(), account(r).ID, b.AI))
}
func (s *Server) DeletionRequest(w http.ResponseWriter, r *http.Request) {
	done(w, s.Auth.Repo.DeleteRequest(r.Context(), account(r).ID))
}

var _ = strings.TrimSpace
var _ = time.Now
