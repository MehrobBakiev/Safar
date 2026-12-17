package support

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ Pool *pgxpool.Pool }

func (r *Repository) List(ctx context.Context, owner string) (json.RawMessage, error) {
	var b json.RawMessage
	e := r.Pool.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY created_at DESC),'[]') FROM (SELECT id,subject,message,status,created_at FROM support_tickets WHERE owner_id=$1::uuid) t", owner).Scan(&b)
	return b, e
}
func (r *Repository) Create(ctx context.Context, owner, subject, message string) error {
	_, e := r.Pool.Exec(ctx, "INSERT INTO support_tickets(owner_id,subject,message) VALUES($1::uuid,$2,$3)", owner, subject, message)
	return e
}
