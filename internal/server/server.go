// Package server routes requests by host: the app origin (dashboard, API, MCP)
// and per-artifact content origins.
package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/profoundpanda/postview-oss/internal/config"
	"github.com/profoundpanda/postview-oss/internal/httpx"
	"github.com/profoundpanda/postview-oss/internal/version"
)

type ReadyCheck func(ctx context.Context) error

type ContentHandler interface {
	ServeArtifact(w http.ResponseWriter, r *http.Request, slug string)
}

type Server struct {
	cfg     *config.Config
	app     http.Handler
	content ContentHandler
	ready   ReadyCheck
}

func New(cfg *config.Config, app http.Handler, content ContentHandler, ready ReadyCheck) *Server {
	return &Server{cfg: cfg, app: app, content: content, ready: ready}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/healthz":
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok", "version": version.Version})
		return
	case "/readyz":
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.ready(ctx); err != nil {
			httpx.JSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable", "error": err.Error()})
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ready"})
		return
	}

	host := strings.ToLower(r.Host)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

	if host == strings.ToLower(s.cfg.BaseHost()) {
		w.Header().Set("X-Frame-Options", "DENY")
		s.app.ServeHTTP(w, r)
		return
	}
	if slug, ok := s.artifactSlug(host); ok && s.content != nil {
		s.content.ServeArtifact(w, r, slug)
		return
	}
	http.Error(w, "unknown host", http.StatusMisdirectedRequest)
}

func (s *Server) artifactSlug(host string) (string, bool) {
	suffix := "." + s.cfg.ContentDomain
	if !strings.HasSuffix(host, suffix) {
		return "", false
	}
	slug := strings.TrimSuffix(host, suffix)
	if slug == "" || strings.Contains(slug, ".") {
		return "", false
	}
	return slug, true
}
