package main

import (
	"net/http"
	"os"
)

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(`{"status":"ok"}`))
	})
	if dir := os.Getenv("SALMON_INBOX"); dir != "" && len(os.Getenv("SALMON_TOKEN")) >= 32 {
		inbox(mux, dir, os.Getenv("SALMON_TOKEN"))
	}
	return mux
}
