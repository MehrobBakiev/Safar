package audit

import (
	"context"
	"github.com/jackc/pgx/v5"
	"safar/internal/staff"
)

// Record shares the caller's transaction so an unaudited change cannot commit.
func Record(ctx context.Context, tx pgx.Tx, a staff.Actor, action, id string) error {
	_, e := tx.Exec(ctx, "INSERT INTO audit_log(actor_id,action,object_id,ip) VALUES(NULLIF($1,'')::uuid,$2,$3,$4)", a.ID, action, id, a.IP)
	return e
}
