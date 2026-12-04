package datahttp

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/profoundpanda/postview-oss/internal/appdata"
	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/service"
)

func TestEventStreamClosesAfterMaxAge(t *testing.T) {
	old := maxStreamAge
	maxStreamAge = 100 * time.Millisecond
	t.Cleanup(func() { maxStreamAge = old })

	engine, err := appdata.NewEngine(t.TempDir(), func(context.Context) appdata.Limits { return appdata.Limits{} })
	if err != nil {
		t.Fatal(err)
	}
	h := New(service.NewData(engine, nil, nil), nil)
	cfg, err := appdata.ParseConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	art := &domain.Artifact{ID: "0193a8f2-0000-7000-8000-000000000001"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.events(w, r, art, cfg, appdata.Caller{UserID: "u1"})
	}))
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	done := make(chan error, 1)
	go func() {
		_, err := io.ReadAll(resp.Body)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("stream ended with an error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("stream stayed open past its maximum age")
	}
}
