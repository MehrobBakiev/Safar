package auth

import (
	"context"
	"github.com/jackc/pgx/v5"
)

func (s *Service) HasAI(ctx context.Context, tx pgx.Tx, owner string) (bool, error) {
	return s.Repo.HasAI(ctx, tx, owner)
}
