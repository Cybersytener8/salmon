package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpload(t *testing.T) {
	dir := t.TempDir()
	token := strings.Repeat("x", 48)
	h := http.NewServeMux()
	inbox(h, dir, token)
	for _, code := range []int{401, 413, 201} {
		r := httptest.NewRequest("POST", "/v1/files?name=../../sample.pdf", strings.NewReader("example"))
		if code != 401 {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if code == 413 {
			r.ContentLength = limit + 1
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatal(w.Code)
		}
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 1 || filepath.Ext(files[0].Name()) != ".pdf" {
		t.Fatal(files)
	}
	b, _ := os.ReadFile(filepath.Join(dir, files[0].Name()))
	if string(b) != "example" {
		t.Fatal("content")
	}
}

func TestPWA(t *testing.T) {
	h := http.NewServeMux()
	inbox(h, t.TempDir(), strings.Repeat("x", 48))
	for path, mime := range map[string]string{"/": "text/html", "/sw.js": "text/javascript", "/app.js": "text/javascript", "/manifest.webmanifest": "application/manifest+json", "/icon.png": "image/png"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), mime) || w.Body.Len() == 0 {
			t.Fatal(path)
		}
	}
}
