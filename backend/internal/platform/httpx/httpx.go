package httpx

import (
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"net/http"
)

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func Fail(w http.ResponseWriter, status int, code string) {
	JSON(w, status, Error{Code: code, Message: code})
}
func Decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		Fail(w, 400, "invalid_request")
		return false
	}
	var extra any
	if d.Decode(&extra) == nil {
		Fail(w, 400, "invalid_request")
		return false
	}
	return true
}
func DBError(w http.ResponseWriter, e error) {
	if errors.Is(e, pgx.ErrNoRows) {
		Fail(w, 404, "not_found")
	} else {
		Fail(w, 500, "internal_error")
	}
}
