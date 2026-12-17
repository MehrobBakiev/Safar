package staff

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ Pool *pgxpool.Pool }

func (r *Repository) Comments(ctx context.Context, owner string) (json.RawMessage, error) {
	var b json.RawMessage
	e := r.Pool.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(c) ORDER BY created_at DESC),'[]') FROM internal_comments c WHERE owner_id=$1::uuid", owner).Scan(&b)
	return b, e
}
func (r *Repository) Comment(ctx context.Context, owner, actor, content string) error {
	_, e := r.Pool.Exec(ctx, "INSERT INTO internal_comments(owner_id,actor_id,content) VALUES($1::uuid,$2::uuid,$3)", owner, actor, content)
	return e
}
func (r *Repository) Task(ctx context.Context, owner, assigned, title string) error {
	_, e := r.Pool.Exec(ctx, "INSERT INTO staff_tasks(owner_id,assigned_to,title) VALUES($1::uuid,$2::uuid,$3)", owner, assigned, title)
	return e
}
func (r *Repository) Tasks(ctx context.Context, owner string) (json.RawMessage, error) {
	var b json.RawMessage
	e := r.Pool.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY created_at DESC),'[]') FROM staff_tasks t WHERE owner_id=$1::uuid", owner).Scan(&b)
	return b, e
}
