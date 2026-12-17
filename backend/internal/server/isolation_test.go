package server

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"os"
	"safar/internal/auth"
	"safar/internal/platform/bootstrap"
	"safar/internal/platform/config"
	"safar/internal/platform/crypto"
	"testing"
)

func TestDocumentOwnerIsolation(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required for database isolation test")
	}
	ctx := context.Background()
	cfg := config.Config{DatabaseURL: url, MasterKey: make([]byte, 32), S3Endpoint: "localhost:9000", S3PublicEndpoint: "localhost:9000", S3AccessKey: "test", S3SecretKey: "testpassword", S3Bucket: "safar-test", WebOrigin: "http://localhost:3000"}
	app, e := bootstrap.Open(ctx, cfg, false)
	if e != nil {
		t.Fatal(e)
	}
	defer app.Pool.Close()
	repo := auth.Repository{Pool: app.Pool}
	a, e := repo.Create(ctx, uuid.NewString()+"@test.invalid", "Account A", "unused", true)
	if e != nil {
		t.Fatal(e)
	}
	b, e := repo.Create(ctx, uuid.NewString()+"@test.invalid", "Account B", "unused", true)
	if e != nil {
		t.Fatal(e)
	}
	token, csrf := crypto.Token(), crypto.Token()
	if e = repo.Session(ctx, crypto.HashToken(token), csrf, a.ID); e != nil {
		t.Fatal(e)
	}
	doc := uuid.NewString()
	_, e = app.Pool.Exec(ctx, "INSERT INTO documents(id,owner_id,name,kind,status,upload_state,storage_key) VALUES($1::uuid,$2::uuid,'private.pdf','passport','uploaded','complete','test')", doc, b.ID)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		_, _ = app.Pool.Exec(ctx, "DELETE FROM document_access WHERE document_id=$1::uuid", doc)
		_, _ = app.Pool.Exec(ctx, "DELETE FROM documents WHERE id=$1::uuid", doc)
		_, _ = app.Pool.Exec(ctx, "DELETE FROM consents WHERE owner_id IN($1::uuid,$2::uuid)", a.ID, b.ID)
		_, _ = app.Pool.Exec(ctx, "DELETE FROM profiles WHERE owner_id IN($1::uuid,$2::uuid)", a.ID, b.ID)
		_, _ = app.Pool.Exec(ctx, "DELETE FROM accounts WHERE id IN($1::uuid,$2::uuid)", a.ID, b.ID)
	})
	router := (&Server{App: app}).Router()
	request := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.AddCookie(&http.Cookie{Name: "safar_session", Value: token})
		req.Header.Set("Origin", cfg.WebOrigin)
		req.Header.Set("X-CSRF-Token", csrf)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	for _, c := range []struct{ method, suffix, body string }{{"GET", "/events", ""}, {"GET", "/translations", ""}, {"POST", "/translations", `{"language":"en"}`}, {"POST", "/transition", `{"to":"in_review","comment":""}`}, {"POST", "/complete", ""}, {"POST", "/reupload", `{"name":"replacement.png"}`}, {"DELETE", "", ""}, {"POST", "/access", `{"disposition":"inline"}`}, {"POST", "/access", `{"disposition":"attachment"}`}} {
		t.Run(c.method+c.suffix+c.body, func(t *testing.T) {
			v := request(c.method, "/api/documents/"+doc+c.suffix, c.body)
			if v.Code != 404 {
				t.Fatalf("status=%d body=%s", v.Code, v.Body.String())
			}
		})
	}
	v := request("GET", "/api/documents", "")
	if v.Code != 200 {
		t.Fatalf("list failed %s", v.Body.String())
	}
	var list []map[string]any
	if e = json.Unmarshal(v.Body.Bytes(), &list); e != nil || len(list) != 0 {
		t.Fatal("foreign document leaked in list", e)
	}
	stolen := crypto.Token()
	_, e = app.Pool.Exec(ctx, "INSERT INTO document_access(token_hash,document_id,owner_id,disposition,expires_at) VALUES($1,$2::uuid,$3::uuid,'inline',now()+interval '60 seconds')", crypto.HashToken(stolen), doc, b.ID)
	if e != nil {
		t.Fatal(e)
	}
	if v = request("GET", "/api/documents/access/"+stolen, ""); v.Code != 404 {
		t.Fatal("foreign access token accepted")
	}
	v = request("POST", "/api/documents/presign", `{"name":"my.pdf","kind":"passport","application_id":"`+uuid.NewString()+`"}`)
	if v.Code != 404 {
		t.Fatal("foreign application association not checked")
	}
	v = request("GET", "/api/admin/accounts", "")
	if v.Code != 403 {
		t.Fatal("applicant accessed staff endpoint")
	}
	req := httptest.NewRequest("POST", "/api/consents", bytes.NewBufferString(`{"ai_consent":true}`))
	req.AddCookie(&http.Cookie{Name: "safar_session", Value: token})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatal("missing CSRF accepted")
	}
}
