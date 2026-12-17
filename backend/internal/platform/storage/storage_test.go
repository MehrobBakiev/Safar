package storage

import (
	"safar/internal/platform/config"
	"testing"
)

func TestCookieHTTPSDoesNotForcePrivateStorageHTTPS(t *testing.T) {
	store, err := New(config.Config{
		CookieSecure: true, S3Endpoint: "minio:9000", S3PublicEndpoint: "demo.example.test",
		S3AccessKey: "demo", S3SecretKey: "demo-storage-secret", S3PublicSecure: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if store.client.EndpointURL().Scheme != "http" {
		t.Fatal("private MinIO should use its independently configured HTTP connection")
	}
	if store.public.EndpointURL().Scheme != "https" {
		t.Fatal("public presigned URLs must use HTTPS")
	}
}
