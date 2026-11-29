// Package diskguard refuses writes before the data disk fills up, because a
// full disk is the most common way small self-hosted servers lose data.
package diskguard

import (
	"sync"
	"time"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

type Usage struct {
	Total uint64 `json:"total"`
	Free  uint64 `json:"free"`
	Low   bool   `json:"low"`
}

type Guard struct {
	path string

	mu      sync.Mutex
	usage   Usage
	checked time.Time
}

func New(path string) *Guard { return &Guard{path: path} }

// minFree keeps at least 1 GB, or 5% of the disk, free.
func minFree(total uint64) uint64 { return max(1<<30, total/20) }

func (g *Guard) Usage() Usage {
	g.mu.Lock()
	defer g.mu.Unlock()
	if time.Since(g.checked) > 30*time.Second {
		if total, free, err := statfs(g.path); err == nil {
			g.usage = Usage{Total: total, Free: free, Low: free < minFree(total)}
		}
		g.checked = time.Now()
	}
	return g.usage
}

func (g *Guard) CheckWritable() error {
	if g.Usage().Low {
		return domain.NewError(domain.ErrStorageFull, "the server is almost out of disk space; an administrator needs to free some up")
	}
	return nil
}
