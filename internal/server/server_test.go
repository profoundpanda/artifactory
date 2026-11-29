package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/profoundpanda/postview-oss/internal/config"
)

type contentSpy struct{ slug string }

func (c *contentSpy) ServeArtifact(w http.ResponseWriter, _ *http.Request, slug string) {
	c.slug = slug
}

func TestHostRouting(t *testing.T) {
	cfg, _ := config.Load(func(k string) string {
		return map[string]string{"POSTVIEW_BASE_URL": "https://artifacts.acme.com", "POSTVIEW_CONTENT_DOMAIN": "acme-content.com"}[k]
	})
	app := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	spy := &contentSpy{}
	s := New(cfg, app, spy, func(context.Context) error { return nil })

	do := func(host, path string) int {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w.Code
	}
	if code := do("artifacts.acme.com", "/"); code != http.StatusTeapot {
		t.Fatalf("app host: %d", code)
	}
	do("lunch-poll.acme-content.com", "/")
	if spy.slug != "lunch-poll" {
		t.Fatalf("content slug = %q", spy.slug)
	}
	if code := do("a.b.acme-content.com", "/"); code != http.StatusMisdirectedRequest {
		t.Fatalf("nested host: %d", code)
	}
	if code := do("anything", "/healthz"); code != http.StatusOK {
		t.Fatalf("healthz: %d", code)
	}
}
