package documents

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"safar/internal/platform/db"
	"safar/internal/staff"
)

type Repository struct{ Pool *pgxpool.Pool }
type Document struct {
	ID, OwnerID, ApplicationID, Name, Kind, MIME, UploadState, StorageKey, Error string
	Status                                                                       Status
	Size                                                                         int64
	WrappedKey                                                                   []byte
}

func (r *Repository) Get(ctx context.Context, id, owner string) (Document, error) {
	v, e := db.New(r.Pool).GetDocument(ctx, db.GetDocumentParams{ID: id, OwnerID: owner})
	return Document{ID: v.ID, OwnerID: v.OwnerID, ApplicationID: v.ApplicationID, Name: v.Name, Kind: v.Kind, MIME: v.Mime, Size: v.Size, Status: Status(v.Status), UploadState: v.UploadState, StorageKey: v.StorageKey, WrappedKey: v.WrappedKey, Error: v.Error}, e
}
func (r *Repository) List(ctx context.Context, owner string) ([]db.ListDocumentsRow, error) {
	v, e := db.New(r.Pool).ListDocuments(ctx, owner)
	if v == nil {
		v = []db.ListDocumentsRow{}
	}
	return v, e
}
func (r *Repository) Create(ctx context.Context, tx pgx.Tx, id, owner, name, kind, key, app string) error {
	_, e := tx.Exec(ctx, "INSERT INTO documents(id,owner_id,name,kind,storage_key,application_id) VALUES($1::uuid,$2::uuid,$3,$4,$5,NULLIF($6,'')::uuid)", id, owner, name, kind, key, app)
	return e
}
func (r *Repository) Lock(ctx context.Context, tx pgx.Tx, id, owner string) (Status, string, error) {
	var status Status
	var app string
	e := tx.QueryRow(ctx, "SELECT status,COALESCE(application_id::text,'') FROM documents WHERE id=$1::uuid AND owner_id=$2::uuid AND deleted_at IS NULL FOR UPDATE", id, owner).Scan(&status, &app)
	return status, app, e
}
func (r *Repository) Update(ctx context.Context, tx pgx.Tx, id, owner string, to Status) error {
	_, e := tx.Exec(ctx, "UPDATE documents SET status=$1 WHERE id=$2::uuid AND owner_id=$3::uuid AND deleted_at IS NULL", to, id, owner)
	return e
}
func (r *Repository) Event(ctx context.Context, tx pgx.Tx, id string, from, to Status, a staff.Actor, comment string) error {
	_, e := tx.Exec(ctx, "INSERT INTO document_events(document_id,from_status,to_status,actor_id,actor_role,comment) VALUES($1::uuid,$2,$3,NULLIF($4,'')::uuid,$5,$6)", id, from, to, a.ID, a.Role, comment)
	return e
}
func (r *Repository) Owner(ctx context.Context, id string) (string, error) {
	var owner string
	e := r.Pool.QueryRow(ctx, "SELECT owner_id::text FROM documents WHERE id=$1::uuid AND deleted_at IS NULL", id).Scan(&owner)
	return owner, e
}
func (r *Repository) SetQueued(ctx context.Context, tx pgx.Tx, id, owner string) error {
	tag, e := tx.Exec(ctx, "UPDATE documents SET upload_state='queued' WHERE id=$1::uuid AND owner_id=$2::uuid AND upload_state='pending' AND deleted_at IS NULL", id, owner)
	if e == nil && tag.RowsAffected() == 0 {
		return &TransitionError{Checking, Checking, staff.Applicant}
	}
	return e
}
func (r *Repository) Finalize(ctx context.Context, tx pgx.Tx, id, owner, mime string, size int64, wrapped []byte) error {
	_, e := tx.Exec(ctx, "UPDATE documents SET mime=$3,size=$4,wrapped_key=$5,upload_state='complete',error='' WHERE id=$1::uuid AND owner_id=$2::uuid AND deleted_at IS NULL", id, owner, mime, size, wrapped)
	return e
}
func (r *Repository) Fail(ctx context.Context, tx pgx.Tx, id, owner, reason string) error {
	_, e := tx.Exec(ctx, "UPDATE documents SET upload_state='failed',error=$3 WHERE id=$1::uuid AND owner_id=$2::uuid AND deleted_at IS NULL", id, owner, reason)
	return e
}
func (r *Repository) Reset(ctx context.Context, tx pgx.Tx, id, owner, key, name string) error {
	_, e := tx.Exec(ctx, "UPDATE documents SET storage_key=$3,name=$4,upload_state='pending',error='',wrapped_key=NULL,size=0,mime='' WHERE id=$1::uuid AND owner_id=$2::uuid AND deleted_at IS NULL", id, owner, key, name)
	return e
}
func (r *Repository) Delete(ctx context.Context, tx pgx.Tx, id, owner string) error {
	tag, e := tx.Exec(ctx, "UPDATE documents SET deleted_at=now() WHERE id=$1::uuid AND owner_id=$2::uuid AND deleted_at IS NULL", id, owner)
	if e == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return e
}
func (r *Repository) Events(ctx context.Context, id, owner string) (json.RawMessage, error) {
	if _, e := r.Get(ctx, id, owner); e != nil {
		return nil, e
	}
	var v json.RawMessage
	e := r.Pool.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(jsonb_build_object('from_status',from_status,'to_status',to_status,'actor_role',actor_role,'comment',comment,'created_at',created_at) ORDER BY created_at),'[]') FROM document_events WHERE document_id=$1::uuid", id).Scan(&v)
	return v, e
}
func (r *Repository) Certification(ctx context.Context, tx pgx.Tx, id string) bool {
	var exists bool
	e := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM certifications WHERE document_id=$1::uuid)", id).Scan(&exists)
	return e == nil && exists
}
func (r *Repository) Certify(ctx context.Context, tx pgx.Tx, id, actor, reference, comment string) error {
	_, e := tx.Exec(ctx, "INSERT INTO certifications(document_id,confirmed_by,reference,comment) VALUES($1::uuid,$2::uuid,$3,$4)", id, actor, reference, comment)
	return e
}
func (r *Repository) Access(ctx context.Context, tx pgx.Tx, hash, id, owner, disposition string) error {
	_, e := tx.Exec(ctx, "INSERT INTO document_access(token_hash,document_id,owner_id,disposition,expires_at) VALUES($1,$2::uuid,$3::uuid,$4,now()+interval '60 seconds')", hash, id, owner, disposition)
	return e
}
func (r *Repository) ConsumeAccess(ctx context.Context, hash, owner string) (id, disposition string, err error) {
	err = r.Pool.QueryRow(ctx, "DELETE FROM document_access WHERE token_hash=$1 AND owner_id=$2::uuid AND expires_at>now() RETURNING document_id::text,disposition", hash, owner).Scan(&id, &disposition)
	return
}
