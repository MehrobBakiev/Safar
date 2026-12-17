package documents

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"path/filepath"
	"safar/internal/audit"
	"safar/internal/platform/crypto"
	"safar/internal/platform/queue"
	"safar/internal/staff"
	"strings"
)

type Corrections interface {
	CorrectionTx(context.Context, pgx.Tx, string, string) error
	Owns(context.Context, string, string) error
}
type Applications interface {
	CorrectionTx(context.Context, pgx.Tx, string, string) error
	AttachDocumentTx(context.Context, pgx.Tx, string, string, string) error
}
type Ownership interface {
	Owns(context.Context, string, string) error
}
type Service struct {
	Repo         *Repository
	Queue        *queue.Client
	Applications Applications
	AppOwner     Ownership
}

func (s *Service) Transition(ctx context.Context, id string, to Status, a staff.Actor, comment string) error {
	if a.Role == staff.Applicant && to != InReview {
		return &TransitionError{"", to, a.Role}
	}
	owner := a.ID
	if a.Role != staff.Applicant {
		if !staff.Can(a.Role, "documents") {
			return &TransitionError{"", to, a.Role}
		}
		var e error
		owner, e = s.Repo.Owner(ctx, id)
		if e != nil {
			return e
		}
	}
	tx, e := s.Repo.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if e = s.TransitionTx(ctx, tx, id, owner, to, a, comment); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Service) TransitionTx(ctx context.Context, tx pgx.Tx, id, owner string, to Status, a staff.Actor, comment string) error {
	from, _, e := s.Repo.Lock(ctx, tx, id, owner)
	if e != nil {
		return e
	}
	if !Allowed(from, to, a.Role) {
		return &TransitionError{from, to, a.Role}
	}
	if to == Certified && !s.Repo.Certification(ctx, tx, id) {
		return errors.New("certification_required")
	}
	if e = s.Repo.Update(ctx, tx, id, owner, to); e != nil {
		return e
	}
	if e = s.Repo.Event(ctx, tx, id, from, to, a, comment); e != nil {
		return e
	}
	if e = audit.Record(ctx, tx, a, "document.status_change", id); e != nil {
		return e
	}
	if to == NeedsCorrection {
		if e = s.Applications.CorrectionTx(ctx, tx, owner, id); e != nil {
			return e
		}
	}
	return s.Queue.Add(ctx, tx, queue.Args{Action: "notify", ID: id, OwnerID: owner, Payload: map[string]string{"kind": "document_status", "status": string(to)}})
}
func validName(name, kind string) bool {
	return len(name) > 0 && len(name) <= 180 && strings.Contains("|passport|education|transcript|language|other|", "|"+kind+"|")
}
func (s *Service) Create(ctx context.Context, a staff.Actor, name, kind, applicationID string) (id, key string, err error) {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if !validName(name, kind) {
		return "", "", errors.New("invalid_document")
	}
	if applicationID != "" {
		if err = s.AppOwner.Owns(ctx, applicationID, a.ID); err != nil {
			return
		}
	}
	id = uuid.NewString()
	key = a.ID + "/" + uuid.NewString()
	tx, err := s.Repo.Pool.Begin(ctx)
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err = s.Repo.Create(ctx, tx, id, a.ID, name, kind, key, applicationID); err != nil {
		return
	}
	if err = audit.Record(ctx, tx, a, "document.upload_requested", id); err != nil {
		return
	}
	if err = s.Applications.AttachDocumentTx(ctx, tx, applicationID, a.ID, id); err != nil {
		return
	}
	err = tx.Commit(ctx)
	return
}
func (s *Service) Complete(ctx context.Context, id string, a staff.Actor) error {
	tx, e := s.Repo.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if e = s.Repo.SetQueued(ctx, tx, id, a.ID); e != nil {
		return e
	}
	if e = audit.Record(ctx, tx, a, "document.upload", id); e != nil {
		return e
	}
	if e = s.Queue.Add(ctx, tx, queue.Args{Action: "validate", ID: id, OwnerID: a.ID}); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Service) Delete(ctx context.Context, id string, a staff.Actor) error {
	d, e := s.Repo.Get(ctx, id, a.ID)
	if e != nil {
		return e
	}
	tx, e := s.Repo.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, _, e = s.Repo.Lock(ctx, tx, id, a.ID); e != nil {
		return e
	}
	if e = s.Repo.Delete(ctx, tx, id, a.ID); e != nil {
		return e
	}
	if e = audit.Record(ctx, tx, a, "document.delete", id); e != nil {
		return e
	}
	if e = s.Queue.Add(ctx, tx, queue.Args{Action: "delete", ID: id, OwnerID: a.ID, Payload: map[string]string{"key": d.StorageKey}}); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Service) Reupload(ctx context.Context, id, name string, a staff.Actor) (string, error) {
	d, e := s.Repo.Get(ctx, id, a.ID)
	if e != nil {
		return "", e
	}
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if !validName(name, d.Kind) {
		return "", errors.New("invalid_document")
	}
	key := a.ID + "/" + uuid.NewString()
	tx, e := s.Repo.Pool.Begin(ctx)
	if e != nil {
		return "", e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if e = s.TransitionTx(ctx, tx, id, a.ID, Checking, a, ""); e != nil {
		return "", e
	}
	if e = s.Repo.Reset(ctx, tx, id, a.ID, key, name); e != nil {
		return "", e
	}
	if e = s.Queue.Add(ctx, tx, queue.Args{Action: "delete", ID: id, OwnerID: a.ID, Payload: map[string]string{"key": d.StorageKey}}); e != nil {
		return "", e
	}
	return key, tx.Commit(ctx)
}
func (s *Service) Certify(ctx context.Context, id, reference, comment string, a staff.Actor) error {
	if !staff.Can(a.Role, "documents") || reference == "" {
		return errors.New("certification_required")
	}
	owner, e := s.Repo.Owner(ctx, id)
	if e != nil {
		return e
	}
	tx, e := s.Repo.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, _, e = s.Repo.Lock(ctx, tx, id, owner); e != nil {
		return e
	}
	if e = s.Repo.Certify(ctx, tx, id, a.ID, reference, comment); e != nil {
		return e
	}
	if e = s.TransitionTx(ctx, tx, id, owner, Certified, a, comment); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Service) Access(ctx context.Context, id, disposition string, a staff.Actor) (string, error) {
	if disposition != "attachment" {
		disposition = "inline"
	}
	if _, e := s.Repo.Get(ctx, id, a.ID); e != nil {
		return "", e
	}
	token := crypto.Token()
	tx, e := s.Repo.Pool.Begin(ctx)
	if e != nil {
		return "", e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if e = s.Repo.Access(ctx, tx, crypto.HashToken(token), id, a.ID, disposition); e != nil {
		return "", e
	}
	if e = audit.Record(ctx, tx, a, "document."+disposition, id); e != nil {
		return "", e
	}
	return token, tx.Commit(ctx)
}
