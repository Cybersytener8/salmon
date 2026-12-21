//go:build preview

package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"
)

// Only compiled for local development and browser tests.
func main() {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	dir, err := os.MkdirTemp("", "salmon-preview-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	var key [32]byte
	rand.Read(key[:])
	token := hex.EncodeToString(key[:])
	os.Setenv("SALMON_TOKEN", token)
	os.Setenv("SALMON_INBOX", dir)
	os.Unsetenv("SALMON_CERT")
	handler := routes()
	host := l.Addr().String()
	s := http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			w.WriteHeader(403)
			return
		}
		handler.ServeHTTP(w, r)
	})}
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt)
	if os.Getenv("SALMON_BROWSER_TEST") == "1" {
		go func() { var b [1]byte; os.Stdin.Read(b[:]); done <- os.Interrupt }()
	}
	go func() { <-done; s.Close() }()
	fmt.Printf("http://%s/#%s\n%s\n", host, token, dir)
	if err := s.Serve(l); err != http.ErrServerClosed {
		log.Print(err)
	}
}
