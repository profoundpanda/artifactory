// Package ratelimit provides in-memory fixed-window counters, adequate for a
// single server process.
package ratelimit

import (
	"sync"
	"time"
)

type Limiter struct {
	limit  int
	window time.Duration

	mu      sync.Mutex
	windows map[string]*window
	sweep   time.Time
}

type window struct {
	start time.Time
	count int
}

func New(limit int, per time.Duration) *Limiter {
	return &Limiter{limit: limit, window: per, windows: map[string]*window{}}
}

// Allow records one event for key and reports whether it is within the limit.
func (l *Limiter) Allow(key string) bool { return l.AllowN(key, 1) }

func (l *Limiter) AllowN(key string, n int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if now.Sub(l.sweep) > l.window {
		for k, w := range l.windows {
			if now.Sub(w.start) > l.window {
				delete(l.windows, k)
			}
		}
		l.sweep = now
	}
	w, ok := l.windows[key]
	if !ok || now.Sub(w.start) > l.window {
		w = &window{start: now}
		l.windows[key] = w
	}
	if w.count+n > l.limit {
		return false
	}
	w.count += n
	return true
}
