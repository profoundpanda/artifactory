package app

import (
	"context"
	"sync"
	"time"

	"github.com/profoundpanda/postview-oss/internal/appdata"
	"github.com/profoundpanda/postview-oss/internal/ratelimit"
	"github.com/profoundpanda/postview-oss/internal/settings"
)

func (a *App) dataLimits(ctx context.Context) appdata.Limits {
	s, err := a.settings.Get(ctx)
	if err != nil {
		s = settings.Defaults()
	}
	return appdata.Limits{
		MaxBytes:          int64(s.Limits.DataMBPerArtifact) << 20,
		DocsPerCollection: s.Limits.DocsPerCollection,
		DocBytes:          s.Limits.DocKB << 10,
		ChangeRetention:   90 * 24 * time.Hour,
		ChangesKept:       10000,
	}
}

// limiterCache rebuilds the write limiter when the configured rate changes.
type limiterCache struct {
	mu      sync.Mutex
	rate    int
	limiter *ratelimit.Limiter
}

func (a *App) writeLimiter() *ratelimit.Limiter {
	rate := settings.Defaults().Limits.WritesPerSecond
	if s, err := a.settings.Get(context.Background()); err == nil && s.Limits.WritesPerSecond > 0 {
		rate = s.Limits.WritesPerSecond
	}
	a.writes.mu.Lock()
	defer a.writes.mu.Unlock()
	if a.writes.limiter == nil || a.writes.rate != rate {
		a.writes.rate, a.writes.limiter = rate, ratelimit.New(rate, time.Second)
	}
	return a.writes.limiter
}
