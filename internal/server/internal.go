package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/profoundpanda/postview-oss/internal/config"
)

// SlugExists reports whether a certificate should be issued for an artifact host.
type SlugExists func(ctx context.Context, slug string) bool

// Internal serves endpoints for the reverse proxy only. It must listen on a port
// that is not exposed publicly.
func Internal(cfg *config.Config, exists SlugExists) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tls-check", func(w http.ResponseWriter, r *http.Request) {
		domain := strings.ToLower(r.URL.Query().Get("domain"))
		if domain == strings.ToLower(cfg.BaseURL.Hostname()) {
			w.WriteHeader(http.StatusOK)
			return
		}
		suffix := "." + strings.ToLower(hostOnly(cfg.ContentDomain))
		slug := strings.TrimSuffix(domain, suffix)
		if slug == domain || slug == "" || strings.Contains(slug, ".") || !exists(r.Context(), slug) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	return mux
}

func hostOnly(hostport string) string {
	if i := strings.LastIndex(hostport, ":"); i > 0 && !strings.Contains(hostport[i:], "]") {
		return hostport[:i]
	}
	return hostport
}
