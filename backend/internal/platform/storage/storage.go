package storage

import (
	"bytes"
	"context"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/minio/minio-go/v7/pkg/encrypt"
	"io"
	"net/url"
	"safar/internal/platform/config"
	"time"
)

type Store struct {
	client, public *minio.Client
	bucket         string
	sse            bool
}

func New(c config.Config) (*Store, error) {
	creds := credentials.NewStaticV4(c.S3AccessKey, c.S3SecretKey, "")
	client, e := minio.New(c.S3Endpoint, &minio.Options{Creds: creds, Secure: c.S3Secure, Region: "us-east-1"})
	if e != nil {
		return nil, e
	}
	public, e := minio.New(c.S3PublicEndpoint, &minio.Options{Creds: creds, Secure: c.S3PublicSecure, Region: "us-east-1"})
	return &Store{client: client, public: public, bucket: c.S3Bucket, sse: c.SSE}, e
}
func (s *Store) Init(ctx context.Context, origin string) error {
	ok, e := s.client.BucketExists(ctx, s.bucket)
	if e != nil {
		return e
	}
	if !ok {
		if e = s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{}); e != nil {
			return e
		}
	}
	return nil
}
func (s *Store) Presign(ctx context.Context, key string) (*url.URL, error) {
	return s.public.PresignedPutObject(ctx, s.bucket, "incoming/"+key, 5*time.Minute)
}
func (s *Store) Read(ctx context.Context, key string, limit int64) ([]byte, error) {
	obj, e := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if e != nil {
		return nil, e
	}
	defer func() { _ = obj.Close() }()
	return io.ReadAll(io.LimitReader(obj, limit))
}
func (s *Store) Write(ctx context.Context, key string, data []byte) error {
	opts := minio.PutObjectOptions{ContentType: "application/octet-stream"}
	if s.sse {
		opts.ServerSideEncryption = encrypt.NewSSE()
	}
	_, e := s.client.PutObject(ctx, s.bucket, key, bytes.NewReader(data), int64(len(data)), opts)
	return e
}
func (s *Store) Delete(ctx context.Context, key string) error {
	return s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}
