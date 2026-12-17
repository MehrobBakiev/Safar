package server

import (
	"net/http"
	"safar/internal/platform/httpx"
	"safar/internal/staff"
)

func (s *Server) AdminOverview(w http.ResponseWriter, r *http.Request) {
	if !s.permission(w, r, "dashboard") {
		return
	}
	v, e := s.Auth.Repo.Stats(r.Context())
	result(w, v, e)
}
func (s *Server) AdminAccounts(w http.ResponseWriter, r *http.Request) {
	if !s.permission(w, r, "accounts") {
		return
	}
	v, e := s.Auth.Repo.List(r.Context(), r.URL.Query().Get("q"), r.URL.Query().Get("role"))
	result(w, v, e)
}
func (s *Server) AdminAccount(w http.ResponseWriter, r *http.Request, id string) {
	if !s.permission(w, r, "accounts") {
		return
	}
	ctx := r.Context()
	a, e := s.Auth.Repo.ByID(ctx, id)
	if e != nil {
		failure(w, e)
		return
	}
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
	repo := staff.Repository{Pool: s.Pool}
	comments, e := repo.Comments(ctx, id)
	if e != nil {
		failure(w, e)
		return
	}
	tasks, e := repo.Tasks(ctx, id)
	if e != nil {
		failure(w, e)
		return
	}
	httpx.JSON(w, 200, map[string]any{"account": a, "profile": p, "documents": docs, "applications": apps, "comments": comments, "tasks": tasks})
}
func (s *Server) CreateComment(w http.ResponseWriter, r *http.Request) {
	if !s.permission(w, r, "comments") {
		return
	}
	var b struct {
		OwnerID string `json:"owner_id"`
		Content string `json:"content"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	if len(b.Content) < 1 || len(b.Content) > 5000 {
		httpx.Fail(w, 400, "invalid_comment")
		return
	}
	repo := staff.Repository{Pool: s.Pool}
	done(w, repo.Comment(r.Context(), b.OwnerID, account(r).ID, b.Content))
}
func (s *Server) CreateTask(w http.ResponseWriter, r *http.Request) {
	if !s.permission(w, r, "tasks") {
		return
	}
	var b struct {
		OwnerID    string `json:"owner_id"`
		AssignedTo string `json:"assigned_to"`
		Title      string `json:"title"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	if b.Title == "" || len(b.Title) > 300 {
		httpx.Fail(w, 400, "invalid_task")
		return
	}
	repo := staff.Repository{Pool: s.Pool}
	done(w, repo.Task(r.Context(), b.OwnerID, b.AssignedTo, b.Title))
}
func (s *Server) AuditLog(w http.ResponseWriter, r *http.Request) {
	if !s.permission(w, r, "audit") {
		return
	}
	v, e := auditList(r.Context(), s.Pool)
	result(w, v, e)
}
