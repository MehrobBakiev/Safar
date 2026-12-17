package queue

import (
	"context"
	"github.com/riverqueue/river"
)

type Handler func(context.Context, Args) error
type Worker struct {
	river.WorkerDefaults[Args]
	Handler Handler
}

func (w *Worker) Work(ctx context.Context, j *river.Job[Args]) error { return w.Handler(ctx, j.Args) }
