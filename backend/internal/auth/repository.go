package auth

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"safar/internal/staff"
	"time"
)

type Account struct {
	ID    string     `json:"id"`
	Email string     `json:"email"`
	Name  string     `json:"name"`
	Role  staff.Role `json:"role"`
	Hash  string     `json:"-"`
	TOTP  string     `json:"-"`
}
type Repository struct{ Pool *pgxpool.Pool }

func (r *Repository) ByEmail(ctx context.Context, email string) (Account, error) {
	var a Account
	e := r.Pool.QueryRow(ctx, "SELECT id::text,email,name,role,password_hash,COALESCE(totp_secret,'') FROM accounts WHERE email=$1", email).Scan(&a.ID, &a.Email, &a.Name, &a.Role, &a.Hash, &a.TOTP)
	return a, e
}
func (r *Repository) ByID(ctx context.Context, id string) (Account, error) {
	var a Account
	e := r.Pool.QueryRow(ctx, "SELECT id::text,email,name,role,password_hash,COALESCE(totp_secret,'') FROM accounts WHERE id=$1::uuid", id).Scan(&a.ID, &a.Email, &a.Name, &a.Role, &a.Hash, &a.TOTP)
	return a, e
}
func (r *Repository) Create(ctx context.Context, email, name, hash string, ai bool) (Account, error) {
	tx, e := r.Pool.Begin(ctx)
	if e != nil {
		return Account{}, e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var a Account
	e = tx.QueryRow(ctx, "INSERT INTO accounts(email,name,password_hash) VALUES($1,$2,$3) RETURNING id::text,email,name,role", email, name, hash).Scan(&a.ID, &a.Email, &a.Name, &a.Role)
	if e != nil {
		return a, e
	}
	_, e = tx.Exec(ctx, "INSERT INTO consents(owner_id,kind) VALUES($1::uuid,'personal_data')", a.ID)
	if e != nil {
		return a, e
	}
	if ai {
		_, e = tx.Exec(ctx, "INSERT INTO consents(owner_id,kind) VALUES($1::uuid,'ai')", a.ID)
		if e != nil {
			return a, e
		}
	}
	_, e = tx.Exec(ctx, "INSERT INTO profiles(owner_id) VALUES($1::uuid)", a.ID)
	if e != nil {
		return a, e
	}
	return a, tx.Commit(ctx)
}
func (r *Repository) Session(ctx context.Context, hash, csrf, id string) error {
	_, e := r.Pool.Exec(ctx, "INSERT INTO sessions(token_hash,owner_id,csrf_token,expires_at) VALUES($1,$2::uuid,$3,$4)", hash, id, csrf, time.Now().Add(7*24*time.Hour))
	return e
}
func (r *Repository) Resolve(ctx context.Context, hash string) (Account, string, error) {
	var a Account
	var csrf string
	e := r.Pool.QueryRow(ctx, "SELECT a.id::text,a.email,a.name,a.role,s.csrf_token FROM sessions s JOIN accounts a ON a.id=s.owner_id WHERE s.token_hash=$1 AND s.expires_at>now()", hash).Scan(&a.ID, &a.Email, &a.Name, &a.Role, &csrf)
	return a, csrf, e
}
func (r *Repository) Logout(ctx context.Context, hash string) error {
	_, e := r.Pool.Exec(ctx, "DELETE FROM sessions WHERE token_hash=$1", hash)
	return e
}
func (r *Repository) RequestReset(ctx context.Context, id, hash string) error {
	_, e := r.Pool.Exec(ctx, "INSERT INTO password_resets(token_hash,owner_id,expires_at) VALUES($1,$2::uuid,now()+interval '30 minutes')", hash, id)
	return e
}
func (r *Repository) Reset(ctx context.Context, token, hash string) error {
	tx, e := r.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id string
	e = tx.QueryRow(ctx, "DELETE FROM password_resets WHERE token_hash=$1 AND expires_at>now() RETURNING owner_id::text", token).Scan(&id)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, "UPDATE accounts SET password_hash=$1 WHERE id=$2::uuid", hash, id)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, "DELETE FROM sessions WHERE owner_id=$1::uuid", id)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, "DELETE FROM password_resets WHERE owner_id=$1::uuid", id)
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (r *Repository) HasAI(ctx context.Context, tx pgx.Tx, id string) (bool, error) {
	var ok bool
	sql := "SELECT EXISTS(SELECT 1 FROM consents WHERE owner_id=$1::uuid AND kind='ai' AND revoked_at IS NULL)"
	var e error
	if tx != nil {
		e = tx.QueryRow(ctx, sql, id).Scan(&ok)
	} else {
		e = r.Pool.QueryRow(ctx, sql, id).Scan(&ok)
	}
	return ok, e
}
func (r *Repository) Consent(ctx context.Context, id string, grant bool) error {
	tx, e := r.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, e = tx.Exec(ctx, "SELECT id FROM accounts WHERE id=$1::uuid FOR UPDATE", id); e != nil {
		return e
	}
	_, e = tx.Exec(ctx, "UPDATE consents SET revoked_at=now() WHERE owner_id=$1::uuid AND kind='ai' AND revoked_at IS NULL", id)
	if e != nil {
		return e
	}
	if grant {
		_, e = tx.Exec(ctx, "INSERT INTO consents(owner_id,kind) VALUES($1::uuid,'ai')", id)
		if e != nil {
			return e
		}
	}
	return tx.Commit(ctx)
}
func (r *Repository) DeleteRequest(ctx context.Context, id string) error {
	_, e := r.Pool.Exec(ctx, "INSERT INTO data_deletion_requests(owner_id) SELECT $1::uuid WHERE NOT EXISTS(SELECT 1 FROM data_deletion_requests WHERE owner_id=$1::uuid AND status='pending')", id)
	return e
}
func (r *Repository) List(ctx context.Context, q, role string) ([]map[string]any, error) {
	rows, e := r.Pool.Query(ctx, "SELECT id::text,email,name,role,created_at FROM accounts WHERE ($1='' OR email ILIKE '%'||$1||'%' OR name ILIKE '%'||$1||'%') AND ($2='' OR role=$2) ORDER BY created_at DESC LIMIT 100", q, role)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, email, name, role string
		var at time.Time
		if e = rows.Scan(&id, &email, &name, &role, &at); e != nil {
			return nil, e
		}
		out = append(out, map[string]any{"id": id, "email": email, "name": name, "role": role, "created_at": at})
	}
	return out, rows.Err()
}
func (r *Repository) Stats(ctx context.Context) (map[string]any, error) {
	var total int
	e := r.Pool.QueryRow(ctx, "SELECT count(*) FROM accounts WHERE role='applicant'").Scan(&total)
	return map[string]any{"applicants": total}, e
}
func (r *Repository) Consents(ctx context.Context, id string) (json.RawMessage, error) {
	var data json.RawMessage
	e := r.Pool.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(jsonb_build_object('kind',kind,'granted_at',granted_at,'revoked_at',revoked_at)),'[]') FROM consents WHERE owner_id=$1::uuid", id).Scan(&data)
	return data, e
}

var ErrInvalid = errors.New("invalid_credentials")
