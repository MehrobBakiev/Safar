package applications

import (
	"context"
	"github.com/jackc/pgx/v5"
)

type DocumentIDs interface {
	IDsTx(context.Context, pgx.Tx, string) ([]string, error)
}

func (s *Service) AttachDocumentTx(ctx context.Context, tx pgx.Tx, applicationID, owner, documentID string) error {
	_, e := tx.Exec(ctx, "INSERT INTO application_documents(application_id,document_id) SELECT id,$3::uuid FROM applications WHERE owner_id=$2::uuid AND ($1='' OR id=NULLIF($1,'')::uuid) AND status NOT IN ('rejected','enrolled','withdrawn') ON CONFLICT DO NOTHING", applicationID, owner, documentID)
	return e
}
func (r *Repository) AffectedDocument(ctx context.Context, tx pgx.Tx, owner, documentID string) ([]string, error) {
	rows, e := tx.Query(ctx, "SELECT a.id::text FROM applications a JOIN application_documents d ON d.application_id=a.id WHERE a.owner_id=$1::uuid AND d.document_id=$2::uuid AND a.status IN ('draft','ready','review','submitted','accepted') ORDER BY a.id FOR UPDATE OF a", owner, documentID)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			return nil, e
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
