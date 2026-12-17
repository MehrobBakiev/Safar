package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL, Addr, WebOrigin, S3Endpoint, S3PublicEndpoint, S3AccessKey, S3SecretKey, S3Bucket, ClamAVAddr string
	MasterKey                                                                                                  []byte
	CookieSecure, DemoDisable2FA, SSE, AV                                                                      bool
	S3Secure, S3PublicSecure                                                                                   bool
	MaxUpload                                                                                                  int64
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func Load() (Config, error) {
	c := Config{DatabaseURL: os.Getenv("DATABASE_URL"), Addr: env("API_ADDR", ":8080"), WebOrigin: env("WEB_ORIGIN", "http://localhost:3000"), S3Endpoint: env("S3_ENDPOINT", "localhost:9000"), S3PublicEndpoint: env("S3_PUBLIC_ENDPOINT", "localhost:9000"), S3AccessKey: os.Getenv("S3_ACCESS_KEY"), S3SecretKey: os.Getenv("S3_SECRET_KEY"), S3Bucket: env("S3_BUCKET", "safar-private"), CookieSecure: env("COOKIE_SECURE", "true") == "true", DemoDisable2FA: os.Getenv("DEMO_DISABLE_STAFF_2FA") == "true", SSE: os.Getenv("STORAGE_SSE") == "true", AV: os.Getenv("AV_ENABLED") == "true", ClamAVAddr: env("CLAMAV_ADDR", "clamav:3310")}
	var err error
	c.S3Secure = env("S3_USE_SSL", "false") == "true"
	c.S3PublicSecure = env("S3_PUBLIC_USE_SSL", strconv.FormatBool(c.CookieSecure)) == "true"
	c.MasterKey, err = base64.StdEncoding.DecodeString(os.Getenv("MASTER_KEY"))
	if err != nil || len(c.MasterKey) != 32 {
		return c, fmt.Errorf("MASTER_KEY must be a base64-encoded 32-byte key")
	}
	c.MaxUpload, err = strconv.ParseInt(env("MAX_UPLOAD_BYTES", "10485760"), 10, 64)
	if err != nil || c.MaxUpload < 1 || c.MaxUpload > 100<<20 {
		return c, fmt.Errorf("invalid MAX_UPLOAD_BYTES")
	}
	if c.DatabaseURL == "" || c.S3AccessKey == "" || c.S3SecretKey == "" {
		return c, fmt.Errorf("DATABASE_URL and S3 credentials required")
	}
	if env("TRANSLATOR", "demo") != "demo" || env("PAYMENTS", "disabled") != "disabled" || env("NOTIFIER_EMAIL", "log") != "log" {
		return c, fmt.Errorf("only demo translator, disabled payments and log notifier implemented")
	}
	return c, nil
}
