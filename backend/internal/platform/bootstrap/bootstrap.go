package bootstrap

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"safar/internal/applications"
	"safar/internal/auth"
	"safar/internal/billing"
	"safar/internal/catalog"
	"safar/internal/documents"
	"safar/internal/notifications"
	"safar/internal/platform/config"
	"safar/internal/platform/processing"
	"safar/internal/platform/queue"
	"safar/internal/platform/storage"
	"safar/internal/profile"
	"safar/internal/support"
	"safar/internal/translation"
)

type App struct {
	Config        config.Config
	Pool          *pgxpool.Pool
	Queue         *queue.Client
	Storage       *storage.Store
	Auth          *auth.Service
	Profile       *profile.Service
	Documents     *documents.Service
	Applications  *applications.Service
	Translation   *translation.Service
	Catalog       *catalog.Repository
	Notifications *notifications.Repository
	Billing       *billing.Repository
	Support       *support.Repository
	Processor     *processing.Processor
}

func Open(ctx context.Context, c config.Config, work bool) (*App, error) {
	pool, e := pgxpool.New(ctx, c.DatabaseURL)
	if e != nil {
		return nil, e
	}
	if e = pool.Ping(ctx); e != nil {
		pool.Close()
		return nil, e
	}
	ok := false
	defer func() {
		if !ok {
			pool.Close()
		}
	}()
	store, e := storage.New(c)
	if e != nil {
		return nil, e
	}
	if len(c.MasterKey) != 32 {
		return nil, fmt.Errorf("MASTER_KEY must be 32 bytes encoded as base64")
	}
	q := &queue.Client{}
	a := &App{Config: c, Pool: pool, Queue: q, Storage: store}
	a.Auth = &auth.Service{Repo: &auth.Repository{Pool: pool}, Config: c}
	a.Profile = &profile.Service{Repo: &profile.Repository{Pool: pool}}
	a.Applications = &applications.Service{Repo: &applications.Repository{Pool: pool}, Queue: q}
	a.Documents = &documents.Service{Repo: &documents.Repository{Pool: pool}, Queue: q, Applications: a.Applications, AppOwner: a.Applications.Repo}
	a.Applications.Documents = a.Documents
	a.Translation = &translation.Service{Repo: &translation.Repository{Pool: pool}, Documents: a.Documents, Queue: q, Consent: a.Auth, Translator: translation.DemoTranslator{}}
	a.Catalog = &catalog.Repository{Pool: pool}
	a.Notifications = &notifications.Repository{Pool: pool}
	a.Billing = &billing.Repository{Pool: pool}
	a.Support = &support.Repository{Pool: pool}
	a.Processor = &processing.Processor{Documents: a.Documents, Translations: a.Translation, Notifications: a.Notifications, Notifier: notifications.LogNotifier{}, Storage: store, Config: c}
	workers := river.NewWorkers()
	river.AddWorker(workers, &queue.Worker{Handler: a.Processor.Handle})
	rc := &river.Config{}
	if work {
		rc.Queues = map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 4}}
		rc.Workers = workers
	}
	q.River, e = river.NewClient(riverpgxv5.New(pool), rc)
	if e != nil {
		return nil, e
	}
	ok = true
	return a, nil
}
