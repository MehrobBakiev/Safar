package server

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
)

func auditList(ctx context.Context, pool *pgxpool.Pool) (json.RawMessage, error) {
	var b json.RawMessage
	e := pool.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(a) ORDER BY id DESC),'[]') FROM (SELECT * FROM audit_log ORDER BY id DESC LIMIT 100) a").Scan(&b)
	return b, e
}
