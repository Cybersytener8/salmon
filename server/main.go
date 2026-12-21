package main

import (
	"log"
	"net/http"
	"os"
	"time"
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

func main() {
	addr := os.Getenv("SALMON_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	s := http.Server{Addr: addr, Handler: routes(), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	log.Println("Salmon listening on", addr)
	if os.Getenv("SALMON_INBOX") != "" {
		s.ReadTimeout = 5 * time.Minute
		s.WriteTimeout = 6 * time.Minute
		s.ReadHeaderTimeout = 5 * time.Second
		log.Fatal(s.ListenAndServeTLS(os.Getenv("SALMON_CERT"), os.Getenv("SALMON_KEY")))
	}
	log.Fatal(s.ListenAndServe())
}
