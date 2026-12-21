package main

import (
	"crypto/subtle"
	_ "embed"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

//go:embed index.html
var page string

const limit = 100 << 20

var extension = regexp.MustCompile(`^\.[a-z0-9]{1,8}$`)

func inbox(mux *http.ServeMux, dir, token string) {
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'")
		io.WriteString(w, page)
	})
	mux.HandleFunc("POST /v1/files", func(w http.ResponseWriter, r *http.Request) {
		if len(token) < 32 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			w.WriteHeader(401)
			return
		}
		if r.ContentLength > limit {
			w.WriteHeader(413)
			return
		}
		ext := strings.ToLower(filepath.Ext(r.URL.Query().Get("name")))
		if !extension.MatchString(ext) || !strings.Contains("|.jpg|.jpeg|.heic|.png|.mov|.mp4|.pdf|.txt|.webp|.heif|.m4a|.docx|.xlsx|", "|"+ext+"|") {
			ext = ".bin"
		}
		f, err := os.CreateTemp(dir, time.Now().Format("20060102-150405")+"-*.part")
		if err != nil {
			w.WriteHeader(500)
			return
		}
		tmp := f.Name()
		defer os.Remove(tmp)
		n, err := io.Copy(f, http.MaxBytesReader(w, r.Body, limit))
		closeErr := f.Close()
		if n > limit || (err != nil && n == limit) {
			w.WriteHeader(413)
			return
		}
		if err != nil || n == 0 {
			w.WriteHeader(400)
			return
		}
		if closeErr != nil || os.Rename(tmp, strings.TrimSuffix(tmp, ".part")+ext) != nil {
			w.WriteHeader(500)
			return
		}
		w.WriteHeader(201)
	})
}
