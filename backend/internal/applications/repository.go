package applications

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ Pool *pgxpool.Pool }
type Application struct {
	ID          string          `json:"id"`
	OwnerID     string          `json:"owner_id"`
	ProgramID   string          `json:"program_id"`
	Status      Status          `json:"status"`
	Title       json.RawMessage `json:"title"`
	University  json.RawMessage `json:"university"`
	Country     json.RawMessage `json:"country"`
	Demo        bool            `json:"is_demo"`
	Reference   string          `json:"official_reference"`
	SubmittedAt any             `json:"submitted_at"`
}

func (r *Repository) List(ctx context.Context, owner string) ([]Application, error) {
	rows, e := r.Pool.Query(ctx, "SELECT a.id::text,a.owner_id::text,a.program_id::text,a.status,p.title,u.name,c.name,p.is_demo,COALESCE(a.official_reference,''),a.submitted_at FROM applications a JOIN programs p ON p.id=a.program_id JOIN universities u ON u.id=p.university_id JOIN countries c ON c.id=u.country_id WHERE a.owner_id=$1::uuid ORDER BY a.created_at DESC", owner)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Application{}
	for rows.Next() {
		var a Application
		if e = rows.Scan(&a.ID, &a.OwnerID, &a.ProgramID, &a.Status, &a.Title, &a.University, &a.Country, &a.Demo, &a.Reference, &a.SubmittedAt); e != nil {
			return nil, e
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
func (r *Repository) Create(ctx context.Context, tx pgx.Tx, owner, program string) (string, error) {
	var id string
	e := tx.QueryRow(ctx, "INSERT INTO applications(owner_id,program_id) SELECT $1::uuid,id FROM programs WHERE id=$2::uuid RETURNING id::text", owner, program).Scan(&id)
	return id, e
}
func (r *Repository) Lock(ctx context.Context, tx pgx.Tx, id, owner string) (Status, error) {
	var s Status
	e := tx.QueryRow(ctx, "SELECT status FROM applications WHERE id=$1::uuid AND owner_id=$2::uuid FOR UPDATE", id, owner).Scan(&s)
	return s, e
}
func (r *Repository) Owner(ctx context.Context, id string) (string, error) {
	var owner string
	e := r.Pool.QueryRow(ctx, "SELECT owner_id::text FROM applications WHERE id=$1::uuid", id).Scan(&owner)
	return owner, e
}
func (r *Repository) Owns(ctx context.Context, id, owner string) error {
	var v int
	return r.Pool.QueryRow(ctx, "SELECT 1 FROM applications WHERE id=$1::uuid AND owner_id=$2::uuid", id, owner).Scan(&v)
}
func (r *Repository) Update(ctx context.Context, tx pgx.Tx, id, owner string, to Status, reference, date string) error {
	_, e := tx.Exec(ctx, "UPDATE applications SET status=$1,updated_at=now(),official_reference=CASE WHEN $1='submitted' THEN $4 ELSE official_reference END,submitted_at=CASE WHEN $1='submitted' THEN $5::timestamptz ELSE submitted_at END WHERE id=$2::uuid AND owner_id=$3::uuid", to, id, owner, reference, date)
	return e
}
func (r *Repository) Event(ctx context.Context, tx pgx.Tx, id string, from, to Status, actorID, role, comment string) error {
	_, e := tx.Exec(ctx, "INSERT INTO application_events(application_id,from_status,to_status,actor_id,actor_role,comment) VALUES($1::uuid,$2,$3,NULLIF($4,'')::uuid,$5,$6)", id, from, to, actorID, role, comment)
	return e
}
func (r *Repository) Events(ctx context.Context, id, owner string) (json.RawMessage, error) {
	var b json.RawMessage
	e := r.Pool.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(jsonb_build_object('from_status',e.from_status,'to_status',e.to_status,'actor_role',e.actor_role,'comment',e.comment,'created_at',e.created_at) ORDER BY e.created_at),'[]') FROM application_events e JOIN applications a ON a.id=e.application_id WHERE a.id=$1::uuid AND a.owner_id=$2::uuid", id, owner).Scan(&b)
	return b, e
}
func (r *Repository) Affected(ctx context.Context, tx pgx.Tx, owner string) ([]string, error) {
	rows, e := tx.Query(ctx, "SELECT id::text FROM applications WHERE owner_id=$1::uuid AND status IN ('draft','ready','review','submitted') ORDER BY id FOR UPDATE", owner)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			return nil, e
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
