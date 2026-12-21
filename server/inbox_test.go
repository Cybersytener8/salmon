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
