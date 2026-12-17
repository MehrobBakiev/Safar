package documents

import (
	"context"
	"github.com/jackc/pgx/v5"
)

func (s *Service) IDsTx(ctx context.Context, tx pgx.Tx, owner string) ([]string, error) {
	rows, e := tx.Query(ctx, "SELECT id::text FROM documents WHERE owner_id=$1::uuid AND deleted_at IS NULL ORDER BY id", owner)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			return nil, e
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
