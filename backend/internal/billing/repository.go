package billing

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PaymentProvider interface {
	CreateCheckout(context.Context, string) (string, error)
}
type Repository struct{ Pool *pgxpool.Pool }

func (r *Repository) Plans(ctx context.Context) (json.RawMessage, error) {
	var b json.RawMessage
	e := r.Pool.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(p) ORDER BY code),'[]') FROM plans p").Scan(&b)
	return b, e
}
func (r *Repository) Request(ctx context.Context, owner, plan string) error {
	_, e := r.Pool.Exec(ctx, "INSERT INTO plan_requests(owner_id,plan_id) VALUES($1::uuid,$2::uuid)", owner, plan)
	return e
}
