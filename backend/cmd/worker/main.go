package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"safar/internal/platform/bootstrap"
	"safar/internal/platform/config"
	"syscall"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if e := run(); e != nil {
		slog.Error("worker_stopped", "error", e)
		os.Exit(1)
	}
}
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	c, e := config.Load()
	if e != nil {
		return e
	}
	a, e := bootstrap.Open(ctx, c, true)
	if e != nil {
		return e
	}
	defer a.Pool.Close()
	if e = a.Storage.Init(ctx, c.WebOrigin); e != nil {
		return e
	}
	if e = a.Queue.River.Start(ctx); e != nil {
		return e
	}
	<-ctx.Done()
	return a.Queue.River.Stop(context.Background())
}
