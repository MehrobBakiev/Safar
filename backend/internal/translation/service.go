package translation

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"safar/internal/documents"
	"safar/internal/platform/queue"
	"safar/internal/staff"
)

type FileRef struct{ ID string }
type Text string
type Lang string
type Draft map[string]string
type OCR interface {
	Extract(context.Context, FileRef) (Text, error)
}
type Translator interface {
	Translate(context.Context, Text, Lang, Lang) (Draft, error)
}
type DemoOCR struct{}

func (DemoOCR) Extract(context.Context, FileRef) (Text, error) {
	return Text("Demo document. No file content is read."), nil
}

type DemoTranslator struct{}

func (DemoTranslator) Translate(context.Context, Text, Lang, Lang) (Draft, error) {
	return Draft{"ru": "Demo · Предварительный пример перевода документа об образовании. Настоящим подтверждается завершение учебной программы. Этот текст заранее подготовлен и не отражает содержимое загруженного файла.", "en": "Demo · Preliminary sample translation of an education document. This confirms completion of a study programme. This prepared sample does not represent the uploaded file contents.", "ar": "Demo · نموذج ترجمة أولية لوثيقة تعليمية. يشهد هذا المثال بإتمام برنامج دراسي. هذا نص مُعد مسبقًا ولا يعكس محتوى الملف المرفوع."}, nil
}

type Repository struct{ Pool *pgxpool.Pool }

func (r *Repository) Save(ctx context.Context, tx pgx.Tx, id, owner, language string, content Draft) error {
	b, e := json.Marshal(content)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, "INSERT INTO translations(document_id,owner_id,language,content) VALUES($1::uuid,$2::uuid,$3,$4)", id, owner, language, b)
	return e
}
func (r *Repository) List(ctx context.Context, id, owner string) (json.RawMessage, error) {
	var b json.RawMessage
	e := r.Pool.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(jsonb_build_object('id',t.id,'document_id',t.document_id,'language',t.language,'content',t.content,'is_demo',t.is_demo,'created_at',t.created_at) ORDER BY t.created_at DESC),'[]') FROM translations t WHERE t.document_id=$1::uuid AND t.owner_id=$2::uuid", id, owner).Scan(&b)
	return b, e
}

type Consent interface {
	HasAI(context.Context, pgx.Tx, string) (bool, error)
}
type Service struct {
	Consent    Consent
	Repo       *Repository
	Documents  *documents.Service
	Queue      *queue.Client
	Translator Translator
}

func (s *Service) Start(ctx context.Context, id, language string, a staff.Actor) error {
	if language != "ru" && language != "en" && language != "ar" {
		return errors.New("invalid_language")
	}
	tx, e := s.Repo.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, _, e = s.Documents.Repo.Lock(ctx, tx, id, a.ID); e != nil {
		return e
	}
	ok, err := s.Consent.HasAI(ctx, tx, a.ID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("ai_consent_required")
	}
	if e = s.Documents.TransitionTx(ctx, tx, id, a.ID, documents.Translating, a, ""); e != nil {
		return e
	}
	if e = s.Queue.Add(ctx, tx, queue.Args{Action: "translate", ID: id, OwnerID: a.ID, Payload: map[string]string{"language": language}}); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Service) Process(ctx context.Context, id, owner, language string) error {
	draft, e := s.Translator.Translate(ctx, "", Lang("auto"), Lang(language))
	if e != nil {
		return e
	}
	tx, e := s.Repo.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, _, e = s.Documents.Repo.Lock(ctx, tx, id, owner); e != nil {
		return e
	}
	ok, err := s.Consent.HasAI(ctx, tx, owner)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("ai_consent_required")
	}
	if e = s.Repo.Save(ctx, tx, id, owner, language, draft); e != nil {
		return e
	}
	if e = s.Documents.TransitionTx(ctx, tx, id, owner, documents.Translated, staff.Actor{Role: staff.System}, "demo_translation"); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
