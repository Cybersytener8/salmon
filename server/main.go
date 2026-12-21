//go:build !preview

package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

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
