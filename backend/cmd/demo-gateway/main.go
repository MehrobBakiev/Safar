package main

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

func proxy(target string) *httputil.ReverseProxy {
	parsed, err := url.Parse(target)
	if err != nil {
		panic(err)
	}
	p := httputil.NewSingleHostReverseProxy(parsed)
	p.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		http.Error(w, "Demo service is starting. Please try again shortly.", http.StatusServiceUnavailable)
	}
	return p
}

func main() {
	web, storage := proxy("http://web:3000"), proxy("http://minio:9000")
	bucket := os.Getenv("S3_BUCKET")
	if bucket == "" {
		bucket = "safar-private"
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_demo_health" {
			_, _ = w.Write([]byte("ok"))
			return
		}
		// Preserve Host, escaped path and query: they form part of the S3 signature.
		if strings.HasPrefix(r.URL.Path, "/"+bucket+"/") {
			storage.ServeHTTP(w, r)
			return
		}
		web.ServeHTTP(w, r)
	})
	server := &http.Server{Addr: ":8088", Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 120 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 90 * time.Second}
	slog.Info("demo_gateway_listening", "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("gateway_stopped", "error", err)
		os.Exit(1)
	}
}
