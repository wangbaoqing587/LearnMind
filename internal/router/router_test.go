package router

import (
	"encoding/json"
	"learnmind/internal/application/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStaticAndPrivateRoutes(t *testing.T) {
	s, e := service.Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	app := New(s)
	for _, test := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/", 200}, {"GET", "/health", 200}, {"POST", "/api/v1/workspace", 401}, {"GET", "/api/v1/documents/id/file", 401},
		{"POST", "/api/v1/papers/answer", 401}, {"POST", "/api/v1/export", 404}, {"POST", "/api/v1/models", 401},
		{"POST", "/api/v1/profile/token-budget", 401},
		{"POST", "/api/v1/models/usage", 401}, {"POST", "/api/v1/models/price", 401}} {
		request := httptest.NewRequest(test.method, test.path, nil)
		r := httptest.NewRecorder()
		app.ServeHTTP(r, request)
		if r.Code != test.status {
			t.Errorf("%s %d", test.path, r.Code)
		}
		if test.path == "/" && (!strings.Contains(r.Body.String(), "LearnMind") || !strings.Contains(r.Body.String(), "/assets/")) {
			t.Fatal("bundle missing")
		}
		if r.Code == http.StatusUnauthorized && (!json.Valid(r.Body.Bytes()) || r.Header().Get("Cache-Control") != "no-store") {
			t.Fatal("invalid failure response")
		}
	}
}
