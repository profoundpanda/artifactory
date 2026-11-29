// Package app is the composition root: it builds every component from config and
// runs the HTTP server.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/profoundpanda/postview-oss/internal/blob"
	blobfs "github.com/profoundpanda/postview-oss/internal/blob/fs"
	"github.com/profoundpanda/postview-oss/internal/config"
	"github.com/profoundpanda/postview-oss/internal/lock"
	"github.com/profoundpanda/postview-oss/internal/server"
	"github.com/profoundpanda/postview-oss/internal/store"
	"github.com/profoundpanda/postview-oss/internal/store/sqlite"
	"github.com/profoundpanda/postview-oss/web"
)

type App struct {
	cfg     *config.Config
	lock    *lock.Lock
	store   store.Store
	blobs   blob.Store
	secret  []byte
	handler http.Handler
	closers []func() error
}

func New(ctx context.Context, cfg *config.Config) (*App, error) {
	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return nil, err
	}
	l, err := lock.Acquire(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	a := &App{cfg: cfg, lock: l}
	if err := a.init(ctx); err != nil {
		a.Close()
		return nil, err
	}
	return a, nil
}

func (a *App) init(ctx context.Context) error {
	var err error
	if a.secret, err = loadSecret(a.cfg.Secret, a.cfg.DataDir); err != nil {
		return err
	}
	st, err := sqlite.Open(ctx, filepath.Join(a.cfg.DataDir, "meta.db"))
	if err != nil {
		return err
	}
	a.store = st
	a.closers = append(a.closers, st.Close)
	if a.blobs, err = blobfs.New(filepath.Join(a.cfg.DataDir, "blobs")); err != nil {
		return err
	}
	a.handler = server.New(a.cfg, server.SPA(web.Dist()), nil, a.ready)
	return nil
}

func (a *App) ready(ctx context.Context) error {
	_, err := a.store.CountUsers(ctx)
	return err
}

func (a *App) slugExists(ctx context.Context, slug string) bool {
	art, err := a.store.GetArtifactBySlug(ctx, slug)
	return err == nil && art.DeletedAt == nil
}

func (a *App) Handler() http.Handler { return a.handler }

func (a *App) Run(ctx context.Context) error {
	srv := &http.Server{
		Addr:              a.cfg.ListenAddr,
		Handler:           a.handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errc := make(chan error, 2)
	if a.cfg.InternalListenAddr != "" {
		internal := &http.Server{Addr: a.cfg.InternalListenAddr, Handler: server.Internal(a.cfg, a.slugExists), ReadHeaderTimeout: 5 * time.Second}
		go func() { errc <- internal.ListenAndServe() }()
		defer internal.Close()
	}
	go func() {
		slog.Info("postview listening", "addr", a.cfg.ListenAddr, "url", a.cfg.BaseURL.String(), "content_domain", a.cfg.ContentDomain)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
	}
	return nil
}

func (a *App) Close() error {
	var errs []error
	for i := len(a.closers) - 1; i >= 0; i-- {
		errs = append(errs, a.closers[i]())
	}
	if a.lock != nil {
		errs = append(errs, a.lock.Release())
	}
	return errors.Join(errs...)
}
