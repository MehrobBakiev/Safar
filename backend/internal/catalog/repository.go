package catalog

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/url"
	"safar/internal/platform/db"
	"strconv"
)

type Repository struct{ Pool *pgxpool.Pool }

func (r *Repository) List(ctx context.Context, q url.Values) (any, error) {
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	if page > 10000 {
		page = 10000
	}
	return db.New(r.Pool).Catalog(ctx, db.CatalogParams{Search: q.Get("q"), Country: q.Get("country"), Degree: q.Get("degree"), Language: q.Get("language"), Sort: q.Get("sort"), PageSize: 12, PageOffset: int32((page - 1) * 12)})
}
func (r *Repository) Program(ctx context.Context, id string) (json.RawMessage, error) {
	var b json.RawMessage
	e := r.Pool.QueryRow(ctx, "SELECT jsonb_build_object('id',p.id,'title',p.title,'description',p.description,'degree',p.degree,'language',p.language,'deadline',p.deadline,'is_demo',p.is_demo,'university',u.name,'country',c.name) FROM programs p JOIN universities u ON u.id=p.university_id JOIN countries c ON c.id=u.country_id WHERE p.id=$1::uuid", id).Scan(&b)
	return b, e
}
func (r *Repository) Countries(ctx context.Context) (json.RawMessage, error) {
	var b json.RawMessage
	e := r.Pool.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(c) ORDER BY code),'[]') FROM countries c").Scan(&b)
	return b, e
}
func (r *Repository) Favorite(ctx context.Context, owner, program string, enabled bool) error {
	if enabled {
		_, e := r.Pool.Exec(ctx, "INSERT INTO favorites(owner_id,program_id) VALUES($1::uuid,$2::uuid) ON CONFLICT DO NOTHING", owner, program)
		return e
	}
	_, e := r.Pool.Exec(ctx, "DELETE FROM favorites WHERE owner_id=$1::uuid AND program_id=$2::uuid", owner, program)
	return e
}
func (r *Repository) Favorites(ctx context.Context, owner string) ([]string, error) {
	rows, e := r.Pool.Query(ctx, "SELECT program_id::text FROM favorites WHERE owner_id=$1::uuid", owner)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			return nil, e
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
