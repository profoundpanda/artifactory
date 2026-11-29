package appdata

import "sync"

// Hub wakes live subscribers when an artifact's data changes. Notifications
// carry no data; subscribers read the change log themselves, so each one only
// ever sees what it is allowed to read.
type Hub struct {
	mu   sync.Mutex
	subs map[string]map[chan struct{}]struct{}
}

func NewHub() *Hub { return &Hub{subs: map[string]map[chan struct{}]struct{}{}} }

func (h *Hub) Subscribe(artifactID string) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	if h.subs[artifactID] == nil {
		h.subs[artifactID] = map[chan struct{}]struct{}{}
	}
	h.subs[artifactID][ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs[artifactID], ch)
		if len(h.subs[artifactID]) == 0 {
			delete(h.subs, artifactID)
		}
		h.mu.Unlock()
	}
}

func (h *Hub) Notify(artifactID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[artifactID] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}
