package applications

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"safar/internal/audit"
	"safar/internal/platform/queue"
	"safar/internal/staff"
	"time"
)

type Service struct {
	Repo      *Repository
	Queue     *queue.Client
	Documents DocumentIDs
}

func (s *Service) Transition(ctx context.Context, id string, to Status, actor staff.Actor, comment string) error {
	return s.TransitionSubmission(ctx, id, to, actor, comment, "", "")
}
func (s *Service) TransitionSubmission(ctx context.Context, id string, to Status, actor staff.Actor, comment, reference, date string) error {
	owner := actor.ID
	if actor.Role != staff.Applicant {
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
	if e = s.transitionTx(ctx, tx, id, owner, to, actor, comment, reference, date); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Service) transitionTx(ctx context.Context, tx pgx.Tx, id, owner string, to Status, actor staff.Actor, comment, reference, date string) error {
	from, e := s.Repo.Lock(ctx, tx, id, owner)
	if e != nil {
		return e
	}
	if !Allowed(from, to, actor.Role) {
		return &TransitionError{from, to, actor.Role}
	}
	if to == Submitted {
		if reference == "" {
			return errors.New("official_reference_required")
		}
		t, e := time.Parse(time.RFC3339, date)
		if e != nil || t.After(time.Now()) {
			return errors.New("invalid_submission_date")
		}
	} else {
		date = time.Now().Format(time.RFC3339)
	}
	if e = s.Repo.Update(ctx, tx, id, owner, to, reference, date); e != nil {
		return e
	}
	if e = s.Repo.Event(ctx, tx, id, from, to, actor.ID, string(actor.Role), comment); e != nil {
		return e
	}
	if e = audit.Record(ctx, tx, actor, "application.status_change", id); e != nil {
		return e
	}
	return s.Queue.Add(ctx, tx, queue.Args{Action: "notify", ID: id, OwnerID: owner, Payload: map[string]string{"kind": "application_status", "status": string(to)}})
}
func (s *Service) CorrectionTx(ctx context.Context, tx pgx.Tx, owner, documentID string) error {
	ids, e := s.Repo.AffectedDocument(ctx, tx, owner, documentID)
	if e != nil {
		return e
	}
	for _, id := range ids {
		from, e := s.Repo.Lock(ctx, tx, id, owner)
		if e != nil {
			return e
		}
		to := DocumentsRequired
		if from == Submitted || from == Accepted {
			to = Additional
		}
		if e = s.transitionTx(ctx, tx, id, owner, to, staff.Actor{Role: staff.System}, "document_needs_correction", "", ""); e != nil {
			return e
		}
	}
	return nil
}
func (s *Service) Create(ctx context.Context, owner, program string) (string, error) {
	tx, e := s.Repo.Pool.Begin(ctx)
	if e != nil {
		return "", e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	id, e := s.Repo.Create(ctx, tx, owner, program)
	if e != nil {
		return "", e
	}
	if e = s.Repo.Event(ctx, tx, id, "", Draft, owner, "applicant", ""); e != nil {
		return "", e
	}
	if s.Documents != nil {
		ids, e := s.Documents.IDsTx(ctx, tx, owner)
		if e != nil {
			return "", e
		}
		for _, docID := range ids {
			if e = s.AttachDocumentTx(ctx, tx, id, owner, docID); e != nil {
				return "", e
			}
		}
	}
	return id, tx.Commit(ctx)
}

type Stage struct {
	Key   string `json:"key"`
	State string `json:"state"`
}

func Timeline(profileComplete bool, docs []string, status Status) []Stage {
	keys := []string{"profile", "documents", "translation", "review", "certification", "submission", "decision"}
	out := make([]Stage, 7)
	for i, k := range keys {
		out[i] = Stage{k, "pending"}
	}
	if !profileComplete {
		out[0].State = "in_progress"
		return out
	}
	out[0].State = "completed"
	if len(docs) == 0 {
		out[1].State = "in_progress"
		return out
	}
	for _, s := range docs {
		if s == "needs_correction" {
			out[1].State = "needs_attention"
			return out
		}
		if s == "checking" {
			out[1].State = "in_progress"
			return out
		}
	}
	out[1].State = "completed"
	for _, s := range docs {
		if s == "uploaded" || s == "translating" {
			out[2].State = "in_progress"
			return out
		}
	}
	out[2].State = "completed"
	for _, s := range docs {
		if s == "translated" || s == "in_review" {
			out[3].State = "in_progress"
			return out
		}
	}
	out[3].State = "completed"
	for _, s := range docs {
		if s != "certified" {
			out[4].State = "in_progress"
			return out
		}
	}
	out[4].State = "completed"
	switch status {
	case Submitted:
		out[5].State = "completed"
		out[6].State = "in_progress"
	case Additional:
		out[5].State = "needs_attention"
	case Accepted, Enrolled:
		out[5].State = "completed"
		out[6].State = "completed"
	case Rejected, Withdrawn:
		out[5].State = "completed"
		out[6].State = "needs_attention"
	default:
		out[5].State = "in_progress"
	}
	return out
}
