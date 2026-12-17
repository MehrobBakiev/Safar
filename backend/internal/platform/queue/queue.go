package queue

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

type Args struct {
	Action  string            `json:"action"`
	ID      string            `json:"id"`
	OwnerID string            `json:"owner_id"`
	Payload map[string]string `json:"payload,omitempty"`
}

func (Args) Kind() string { return "safar_task" }

type Client struct{ River *river.Client[pgx.Tx] }

func (c *Client) Add(ctx context.Context, tx pgx.Tx, args Args) error {
	_, e := c.River.InsertTx(ctx, tx, args, nil)
	return e
}
