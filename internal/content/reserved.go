package content

import (
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/httpx"
)

func (s *Server) serveReserved(w http.ResponseWriter, r *http.Request, a *domain.Artifact, rest string) {
	switch {
	case rest == "session":
		s.redeemSession(w, r, a)
	case rest == "login":
		http.Redirect(w, r, s.loginURL(a, safePath(r.URL.Query().Get("to"))), http.StatusFound)
	case rest == "logout":
		s.Handoff.ClearViewer(w)
		http.Redirect(w, r, "/", http.StatusFound)
	case rest == "unlock" && r.Method == http.MethodPost:
		s.unlock(w, r, a)
	case rest == "me" || rest == "people" || strings.HasPrefix(rest, "data/"):
		s.serveData(w, r, a)
	default:
		s.serveAsset(w, r, rest)
	}
}

func (s *Server) redeemSession(w http.ResponseWriter, r *http.Request, a *domain.Artifact) {
	userID, err := s.Handoff.Redeem(r.URL.Query().Get("ott"), a.Slug)
	if err != nil {
		renderMessage(w, http.StatusBadRequest, "Sign-in link expired", `This sign-in link has already been used or has expired. <a href="/">Try again</a>.`)
		return
	}
	if err := s.Handoff.SetViewer(w, userID, a.Slug); err != nil {
		serverError(w, r, err)
		return
	}
	http.Redirect(w, r, safePath(r.URL.Query().Get("to")), http.StatusFound)
}

func (s *Server) unlock(w http.ResponseWriter, r *http.Request, a *domain.Artifact) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	to := safePath(r.FormValue("to"))
	err := s.Artifacts.CheckPassword(a, r.FormValue("password"), clientIP(r))
	if err != nil {
		var de *domain.Error
		msg := "something went wrong"
		if errors.As(err, &de) {
			msg = de.Message
		}
		renderPassword(w, http.StatusUnauthorized, a.Title, to, msg)
		return
	}
	if err := s.Handoff.SetUnlocked(w, a.ID, a.PasswordHash); err != nil {
		serverError(w, r, err)
		return
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func (s *Server) serveData(w http.ResponseWriter, r *http.Request, a *domain.Artifact) {
	if s.Data == nil {
		http.Error(w, "not available", http.StatusNotFound)
		return
	}
	p, err := s.principal(r.Context(), r, a)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	v, err := s.Artifacts.Open(r.Context(), p, a, 0)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	s.Data.ServeData(w, r, a, v, p)
}

func (s *Server) serveAsset(w http.ResponseWriter, r *http.Request, name string) {
	name = path.Clean(name)
	if s.Assets == nil || strings.HasPrefix(name, ".") {
		notFound(w)
		return
	}
	info, err := fs.Stat(s.Assets, name)
	if err != nil || info.IsDir() {
		notFound(w)
		return
	}
	if strings.Contains(name, "/chunks/") || strings.HasPrefix(name, "runtime/chunks/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	http.ServeFileFS(w, r, s.Assets, name)
}

// safePath keeps redirects on the current origin.
func safePath(p string) string {
	u, err := url.Parse(p)
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") || strings.Contains(p, "\\") {
		return "/"
	}
	return p
}
