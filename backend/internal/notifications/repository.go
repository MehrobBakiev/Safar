package notifications

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
)

type Notification struct {
	OwnerID, Kind string
	Payload       map[string]string
}
type Notifier interface {
	Send(context.Context, Notification) error
}
type LogNotifier struct{}

func (LogNotifier) Send(_ context.Context, n Notification) error {
	slog.Info("demo_notification", "owner_id", n.OwnerID, "kind", n.Kind)
	return nil
}

// TelegramNotifier is intentionally unavailable. TODO: add opt-in delivery provider.
type Repository struct{ Pool *pgxpool.Pool }

func (r *Repository) Create(ctx context.Context, tx pgx.Tx, n Notification) error {
	b, e := json.Marshal(n.Payload)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, "INSERT INTO notifications(owner_id,kind,payload) VALUES($1::uuid,$2,$3)", n.OwnerID, n.Kind, b)
	return e
}
func (r *Repository) List(ctx context.Context, owner, filter string) (json.RawMessage, error) {
	var b json.RawMessage
	e := r.Pool.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(n) ORDER BY n.created_at DESC),'[]') FROM (SELECT id,kind,payload,read_at,created_at FROM notifications WHERE owner_id=$1::uuid AND ($2!='unread' OR read_at IS NULL) ORDER BY created_at DESC LIMIT 100) n", owner, filter).Scan(&b)
	return b, e
}
func (r *Repository) Read(ctx context.Context, owner string) error {
	_, e := r.Pool.Exec(ctx, "UPDATE notifications SET read_at=now() WHERE owner_id=$1::uuid AND read_at IS NULL", owner)
	return e
}
func (r *Repository) Settings(ctx context.Context, owner, frequency string, email bool) error {
	_, e := r.Pool.Exec(ctx, "INSERT INTO notification_settings(owner_id,frequency,email) VALUES($1::uuid,$2,$3) ON CONFLICT(owner_id) DO UPDATE SET frequency=excluded.frequency,email=excluded.email", owner, frequency, email)
	return e
}
