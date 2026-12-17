package server

import (
	"encoding/json"
	"net/http"
	"safar/internal/applications"
	"safar/internal/platform/httpx"
	"safar/internal/profile"
)

func (s *Server) GetProfile(w http.ResponseWriter, r *http.Request) {
	v, e := s.Profile.Repo.Get(r.Context(), account(r).ID)
	result(w, v, e)
}
func (s *Server) SaveProfile(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Data      profile.Data `json:"data"`
		Step      int32        `json:"step"`
		Completed bool         `json:"completed"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	done(w, s.Profile.Save(r.Context(), account(r).ID, b.Data, b.Step, b.Completed))
}
func (s *Server) ListApplications(w http.ResponseWriter, r *http.Request) {
	v, e := s.Applications.Repo.List(r.Context(), account(r).ID)
	result(w, v, e)
}
func (s *Server) CreateApplication(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ProgramID string `json:"program_id"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	id, e := s.Applications.Create(r.Context(), account(r).ID, b.ProgramID)
	result(w, map[string]string{"id": id}, e)
}
func (s *Server) ApplicationEvents(w http.ResponseWriter, r *http.Request, id string) {
	if e := s.Applications.Repo.Owns(r.Context(), id, account(r).ID); e != nil {
		failure(w, e)
		return
	}
	v, e := s.Applications.Repo.Events(r.Context(), id, account(r).ID)
	result(w, v, e)
}
func (s *Server) TransitionApplication(w http.ResponseWriter, r *http.Request, id string) {
	var b struct {
		To        applications.Status `json:"to"`
		Comment   string              `json:"comment"`
		Reference string              `json:"official_reference"`
		Date      string              `json:"submitted_at"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	a := actor(r)
	if a.Role != "applicant" && !s.permission(w, r, "applications") {
		return
	}
	done(w, s.Applications.TransitionSubmission(r.Context(), id, b.To, a, b.Comment, b.Reference, b.Date))
}
func (s *Server) Dashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := account(r).ID
	p, e := s.Profile.Repo.Get(ctx, id)
	if e != nil {
		failure(w, e)
		return
	}
	docs, e := s.Documents.Repo.List(ctx, id)
	if e != nil {
		failure(w, e)
		return
	}
	apps, e := s.Applications.Repo.List(ctx, id)
	if e != nil {
		failure(w, e)
		return
	}
	statuses := []string{}
	for _, d := range docs {
		status := d.Status
		if status == "certified" && !d.Certified {
			status = "approved"
		}
		statuses = append(statuses, status)
	}
	status := applications.Draft
	if len(apps) > 0 {
		status = apps[0].Status
	}
	n, e := s.Notifications.List(ctx, id, "unread")
	if e != nil {
		failure(w, e)
		return
	}
	httpx.JSON(w, 200, map[string]any{"profile": p, "documents": docs, "applications": apps, "timeline": applications.Timeline(p.Completed, statuses, status), "notifications": json.RawMessage(n)})
}
func (s *Server) ListCatalog(w http.ResponseWriter, r *http.Request) {
	v, e := s.Catalog.List(r.Context(), r.URL.Query())
	result(w, v, e)
}
func (s *Server) GetProgram(w http.ResponseWriter, r *http.Request, id string) {
	v, e := s.Catalog.Program(r.Context(), id)
	result(w, v, e)
}
func (s *Server) Countries(w http.ResponseWriter, r *http.Request) {
	v, e := s.Catalog.Countries(r.Context())
	result(w, v, e)
}
func (s *Server) Favorites(w http.ResponseWriter, r *http.Request) {
	v, e := s.Catalog.Favorites(r.Context(), account(r).ID)
	result(w, v, e)
}
func (s *Server) SaveFavorite(w http.ResponseWriter, r *http.Request, id string) {
	var b struct {
		Enabled bool `json:"enabled"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	done(w, s.Catalog.Favorite(r.Context(), account(r).ID, id, b.Enabled))
}
func (s *Server) ListNotifications(w http.ResponseWriter, r *http.Request) {
	v, e := s.Notifications.List(r.Context(), account(r).ID, r.URL.Query().Get("filter"))
	result(w, v, e)
}
func (s *Server) ReadNotifications(w http.ResponseWriter, r *http.Request) {
	done(w, s.Notifications.Read(r.Context(), account(r).ID))
}
func (s *Server) NotificationSettings(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Frequency string `json:"frequency"`
		Email     bool   `json:"email"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	if b.Frequency != "instant" && b.Frequency != "daily" && b.Frequency != "weekly" {
		httpx.Fail(w, 400, "invalid_settings")
		return
	}
	done(w, s.Notifications.Settings(r.Context(), account(r).ID, b.Frequency, b.Email))
}
func (s *Server) Plans(w http.ResponseWriter, r *http.Request) {
	v, e := s.Billing.Plans(r.Context())
	result(w, v, e)
}
func (s *Server) RequestPlan(w http.ResponseWriter, r *http.Request, id string) {
	done(w, s.Billing.Request(r.Context(), account(r).ID, id))
}
func (s *Server) ListSupport(w http.ResponseWriter, r *http.Request) {
	v, e := s.Support.List(r.Context(), account(r).ID)
	result(w, v, e)
}
func (s *Server) CreateSupport(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Subject string `json:"subject"`
		Message string `json:"message"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	if len(b.Subject) < 3 || len(b.Subject) > 200 || len(b.Message) < 10 || len(b.Message) > 5000 {
		httpx.Fail(w, 400, "invalid_ticket")
		return
	}
	done(w, s.Support.Create(r.Context(), account(r).ID, b.Subject, b.Message))
}
