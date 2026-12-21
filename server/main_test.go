package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestConnection(t *testing.T) {
	s := httptest.NewServer(routes())
	defer s.Close()
	res, err := s.Client().Get(s.URL + "/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body struct{ Status string }
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil || body.Status != "ok" {
		t.Fatalf("unexpected health response %v %v", body, err)
	}
}

func TestHealth(t *testing.T) {
	fixture, err := os.ReadFile("../contracts/health.json")
	if err != nil {
		t.Fatal(err)
	}
	h := routes()
	for _, tc := range []struct {
		method, path string
		code         int
	}{
		{"GET", "/v1/health", 200}, {"POST", "/v1/health", 405}, {"GET", "/unknown", 404},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.code {
			t.Errorf("%v got %d", tc, w.Code)
		}
		if tc.code == 200 && (w.Header().Get("Content-Type") != "application/json" || w.Body.String() != strings.TrimSpace(string(fixture))) {
			t.Error("contract mismatch", w.Body.String())
		}
	}
}
