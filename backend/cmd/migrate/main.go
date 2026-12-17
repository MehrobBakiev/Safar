package main

import (
	"context"
	"database/sql"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"log"
	"os"
	"safar/migrations"
)

func main() {
	if e := run(); e != nil {
		log.Fatal(e)
	}
}
func run() error {
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	db, e := sql.Open("pgx", url)
	if e != nil {
		return e
	}
	defer func() { _ = db.Close() }()
	goose.SetBaseFS(migrations.Files)
	if e = goose.SetDialect("postgres"); e != nil {
		return e
	}
	if e = goose.UpContext(ctx, db, "."); e != nil {
		return e
	}
	pool, e := pgxpool.New(ctx, url)
	if e != nil {
		return e
	}
	defer pool.Close()
	m, e := rivermigrate.New(riverpgxv5.New(pool), nil)
	if e != nil {
		return e
	}
	_, e = m.Migrate(ctx, rivermigrate.DirectionUp, nil)
	return e
}
