package server

import (
	"fmt"
	"mime"
	"net/http"
	"safar/internal/audit"
	"safar/internal/documents"
	"safar/internal/platform/crypto"
	"safar/internal/platform/httpx"
)

func (s *Server) ListDocuments(w http.ResponseWriter, r *http.Request) {
	v, e := s.Documents.Repo.List(r.Context(), account(r).ID)
	result(w, v, e)
}
func (s *Server) PresignDocument(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Name          string `json:"name"`
		Kind          string `json:"kind"`
		ApplicationID string `json:"application_id"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	id, key, e := s.Documents.Create(r.Context(), actor(r), b.Name, b.Kind, b.ApplicationID)
	if e != nil {
		failure(w, e)
		return
	}
	url, e := s.Storage.Presign(r.Context(), key)
	if e != nil {
		failure(w, e)
		return
	}
	result(w, map[string]any{"id": id, "url": url.String(), "max_bytes": s.Config.MaxUpload}, e)
}
func (s *Server) CompleteDocument(w http.ResponseWriter, r *http.Request, id string) {
	if _, e := s.Documents.Repo.Get(r.Context(), id, account(r).ID); e != nil {
		failure(w, e)
		return
	}
	done(w, s.Documents.Complete(r.Context(), id, actor(r)))
}
func (s *Server) DeleteDocument(w http.ResponseWriter, r *http.Request, id string) {
	done(w, s.Documents.Delete(r.Context(), id, actor(r)))
}
func (s *Server) AccessDocument(w http.ResponseWriter, r *http.Request, id string) {
	var b struct {
		Disposition string `json:"disposition"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	if b.Disposition != "inline" && b.Disposition != "attachment" {
		httpx.Fail(w, 400, "invalid_disposition")
		return
	}
	ctx := r.Context()
	if _, e := s.Documents.Repo.Get(ctx, id, account(r).ID); e != nil {
		failure(w, e)
		return
	}
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		failure(w, e)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	token := crypto.Token()
	if e = s.Documents.Repo.Access(ctx, tx, crypto.HashToken(token), id, account(r).ID, b.Disposition); e == nil {
		action := "document.view"
		if b.Disposition == "attachment" {
			action = "document.download"
		}
		e = audit.Record(ctx, tx, actor(r), action, id)
	}
	if e == nil {
		e = tx.Commit(ctx)
	}
	result(w, map[string]string{"url": "/api/documents/access/" + token}, e)
}
func (s *Server) DownloadDocument(w http.ResponseWriter, r *http.Request, token string) {
	ctx := r.Context()
	id, disposition, e := s.Documents.Repo.ConsumeAccess(ctx, crypto.HashToken(token), account(r).ID)
	if e != nil {
		failure(w, e)
		return
	}
	d, e := s.Documents.Repo.Get(ctx, id, account(r).ID)
	if e != nil {
		failure(w, e)
		return
	}
	if d.UploadState != "complete" {
		httpx.Fail(w, 409, "file_not_ready")
		return
	}
	encrypted, e := s.Storage.Read(ctx, "encrypted/"+d.StorageKey, s.Config.MaxUpload+1024)
	if e != nil {
		failure(w, e)
		return
	}
	data, e := crypto.Decrypt(s.Config.MasterKey, encrypted, d.WrappedKey)
	if e != nil {
		failure(w, e)
		return
	}
	w.Header().Set("Content-Type", d.MIME)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": d.Name}))
	w.Header().Set("Content-Length", fmt.Sprint(len(data)))
	_, _ = w.Write(data)
}
func (s *Server) DocumentEvents(w http.ResponseWriter, r *http.Request, id string) {
	v, e := s.Documents.Repo.Events(r.Context(), id, account(r).ID)
	result(w, v, e)
}
func (s *Server) TransitionDocument(w http.ResponseWriter, r *http.Request, id string) {
	var b struct {
		To      documents.Status `json:"to"`
		Comment string           `json:"comment"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	done(w, s.Documents.Transition(r.Context(), id, b.To, actor(r), b.Comment))
}
func (s *Server) ListTranslations(w http.ResponseWriter, r *http.Request, id string) {
	if _, e := s.Documents.Repo.Get(r.Context(), id, account(r).ID); e != nil {
		failure(w, e)
		return
	}
	v, e := s.Translation.Repo.List(r.Context(), id, account(r).ID)
	result(w, v, e)
}
func (s *Server) StartTranslation(w http.ResponseWriter, r *http.Request, id string) {
	var b struct {
		Language string `json:"language"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	done(w, s.Translation.Start(r.Context(), id, b.Language, actor(r)))
}
func (s *Server) CertifyDocument(w http.ResponseWriter, r *http.Request, id string) {
	if !s.permission(w, r, "documents") {
		return
	}
	var b struct {
		Reference string `json:"reference"`
		Comment   string `json:"comment"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	if b.Reference == "" {
		httpx.Fail(w, 400, "certification_required")
		return
	}
	ctx := r.Context()
	owner, e := s.Documents.Repo.Owner(ctx, id)
	if e != nil {
		failure(w, e)
		return
	}
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		failure(w, e)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, _, e = s.Documents.Repo.Lock(ctx, tx, id, owner); e == nil {
		e = s.Documents.Repo.Certify(ctx, tx, id, account(r).ID, b.Reference, b.Comment)
	}
	if e == nil {
		e = s.Documents.TransitionTx(ctx, tx, id, owner, documents.Certified, actor(r), b.Comment)
	}
	if e == nil {
		e = tx.Commit(ctx)
	}
	done(w, e)
}

func (s *Server) ReuploadDocument(w http.ResponseWriter, r *http.Request, id string) {
	var b struct {
		Name string `json:"name"`
	}
	if !httpx.Decode(w, r, &b) {
		return
	}
	key, e := s.Documents.Reupload(r.Context(), id, b.Name, actor(r))
	if e != nil {
		failure(w, e)
		return
	}
	url, e := s.Storage.Presign(r.Context(), key)
	if e != nil {
		failure(w, e)
		return
	}
	result(w, map[string]any{"id": id, "url": url.String(), "max_bytes": s.Config.MaxUpload}, nil)
}
