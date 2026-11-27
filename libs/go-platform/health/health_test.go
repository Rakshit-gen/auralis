package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func get(h http.Handler, path, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestReadyHidesTheFailureReason(t *testing.T) {
	reg := New("svc", "test")
	reg.Add("database", func(context.Context) error {
		return errors.New("dial tcp db.internal.example:5432: connection refused")
	})
	r := chi.NewRouter()
	reg.Mount(r)
	rec := get(r, "/ready", "")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status %d", rec.Code)
	}
	if body := rec.Body.String(); strings.Contains(body, "db.internal") || !strings.Contains(body, `"database":"failed"`) {
		t.Fatalf("body %s", body)
	}
}

func TestMetricsToken(t *testing.T) {
	t.Setenv("METRICS_TOKEN", "scrape-me")
	r := chi.NewRouter()
	New("svc", "test").Mount(r)
	for auth, want := range map[string]int{"": 401, "Bearer wrong": 401, "Bearer scrape-me": 200} {
		if got := get(r, "/metrics", auth).Code; got != want {
			t.Errorf("auth %q: status %d, want %d", auth, got, want)
		}
	}
	t.Setenv("METRICS_TOKEN", "")
	open := chi.NewRouter()
	New("svc", "test").Mount(open)
	if got := get(open, "/metrics", "").Code; got != 200 {
		t.Errorf("without a token /metrics should stay open, got %d", got)
	}
}
