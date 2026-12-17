package profile

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"safar/internal/platform/db"
)

type Repository struct{ Pool *pgxpool.Pool }

func (r *Repository) Get(ctx context.Context, id string) (db.GetProfileRow, error) {
	return db.New(r.Pool).GetProfile(ctx, id)
}
func (r *Repository) Save(ctx context.Context, id string, data json.RawMessage, step int32, complete bool) error {
	return db.New(r.Pool).SaveProfile(ctx, db.SaveProfileParams{OwnerID: id, Data: data, Step: step, Completed: complete})
}
