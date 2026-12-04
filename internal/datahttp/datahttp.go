// Package datahttp serves the live data API on artifact origins: snapshots, a
// server-sent event stream of changes, writes, key-value storage, and who's
// viewing.
package datahttp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/profoundpanda/postview-oss/internal/access"
	"github.com/profoundpanda/postview-oss/internal/appdata"
	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/httpx"
	"github.com/profoundpanda/postview-oss/internal/ratelimit"
	"github.com/profoundpanda/postview-oss/internal/service"
)

type Handler struct {
	data   *service.Data
	writes func() *ratelimit.Limiter
}

// New takes a function returning the write limiter so its rate can follow settings.
func New(data *service.Data, writes func() *ratelimit.Limiter) *Handler {
	return &Handler{data: data, writes: writes}
}

const maxOpsPerRequest = 100

func (h *Handler) ServeData(w http.ResponseWriter, r *http.Request, a *domain.Artifact, v *domain.Version, p access.Principal) {
	path := strings.TrimPrefix(r.URL.Path, "/_pv/")
	if r.Method != http.MethodGet && !sameOrigin(r) {
		httpx.Error(w, r, domain.NewError(domain.ErrForbidden, "cross-site request refused"))
		return
	}
	cfg, err := appdata.ParseConfig(v.DataConfig)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	caller := h.data.Caller(p, a)
	switch {
	case path == "me" && r.Method == http.MethodGet:
		h.me(w, r, p, caller)
	case path == "people" && r.Method == http.MethodGet:
		people, err := h.data.People(r.Context(), p)
		respond(w, r, map[string]any{"people": people}, err)
	case path == "data/snapshot" && r.Method == http.MethodGet:
		cursor, collections, err := h.data.Engine.Snapshot(r.Context(), a.ID, cfg, caller, splitList(r.URL.Query().Get("c")))
		respond(w, r, map[string]any{"cursor": cursor, "collections": collections}, err)
	case path == "data/events" && r.Method == http.MethodGet:
		h.events(w, r, a, cfg, caller)
	case path == "data/ops" && r.Method == http.MethodPost:
		h.ops(w, r, a, cfg, caller)
	case path == "data/history" && r.Method == http.MethodGet:
		q := r.URL.Query()
		hist, err := h.data.Engine.History(r.Context(), a.ID, cfg, caller, q.Get("c"), q.Get("id"))
		respond(w, r, map[string]any{"changes": hist}, err)
	case path == "data/kv" && r.Method == http.MethodPost:
		h.kv(w, r, a, caller)
	default:
		http.NotFound(w, r)
	}
}

// sameOrigin refuses writes initiated from other sites. The SDK always sends
// JSON with a custom header, which cross-site forms cannot do.
func sameOrigin(r *http.Request) bool {
	if r.Header.Get("X-Postview") != "1" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return false
	}
	origin := r.Header.Get("Origin")
	return origin == "" || strings.HasSuffix(origin, "://"+r.Host)
}

func respond(w http.ResponseWriter, r *http.Request, body any, err error) {
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, body)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request, p access.Principal, c appdata.Caller) {
	if p.User == nil {
		httpx.JSON(w, http.StatusOK, map[string]any{"user": nil})
		return
	}
	u := p.User
	httpx.JSON(w, http.StatusOK, map[string]any{"user": map[string]any{
		"id": u.ID, "name": u.Name, "email": u.Email, "avatarUrl": u.AvatarURL, "canWrite": c.CanWrite, "canManage": c.CanManage,
	}})
}

func (h *Handler) allowWrite(c appdata.Caller, artifactID string, n int) bool {
	return h.writes().AllowN(artifactID+"|"+c.UserID, n)
}

func (h *Handler) ops(w http.ResponseWriter, r *http.Request, a *domain.Artifact, cfg *appdata.Config, c appdata.Caller) {
	var body struct {
		Ops []appdata.Op `json:"ops"`
	}
	if err := httpx.Decode(w, r, 4<<20, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if len(body.Ops) == 0 || len(body.Ops) > maxOpsPerRequest {
		httpx.Error(w, r, domain.NewError(domain.ErrInvalid, fmt.Sprintf("send between 1 and %d ops", maxOpsPerRequest)))
		return
	}
	if !h.allowWrite(c, a.ID, len(body.Ops)) {
		httpx.Error(w, r, domain.NewError(domain.ErrRateLimited, "too many writes; slow down"))
		return
	}
	results, err := h.data.Engine.Apply(r.Context(), a.ID, cfg, c, body.Ops)
	respond(w, r, map[string]any{"results": results}, err)
}

func (h *Handler) kv(w http.ResponseWriter, r *http.Request, a *domain.Artifact, c appdata.Caller) {
	var body struct {
		Op     string `json:"op"`
		Key    string `json:"key"`
		Value  string `json:"value"`
		Prefix string `json:"prefix"`
		Shared bool   `json:"shared"`
	}
	if err := httpx.Decode(w, r, 6<<20, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	ctx, e := r.Context(), h.data.Engine
	switch body.Op {
	case "get":
		item, err := e.KVGet(ctx, a.ID, c, body.Key, body.Shared)
		respond(w, r, map[string]any{"item": item}, err)
	case "set":
		if !h.allowWrite(c, a.ID, 1) {
			httpx.Error(w, r, domain.NewError(domain.ErrRateLimited, "too many writes; slow down"))
			return
		}
		item, err := e.KVSet(ctx, a.ID, c, body.Key, body.Value, body.Shared)
		respond(w, r, map[string]any{"item": item}, err)
	case "delete":
		deleted, err := e.KVDelete(ctx, a.ID, c, body.Key, body.Shared)
		respond(w, r, map[string]any{"deleted": deleted}, err)
	case "list":
		keys, err := e.KVList(ctx, a.ID, c, body.Prefix, body.Shared)
		respond(w, r, map[string]any{"keys": keys}, err)
	default:
		httpx.Error(w, r, domain.NewError(domain.ErrInvalid, "op must be get, set, delete or list"))
	}
}

const keepAlive = 25 * time.Second

// maxStreamAge bounds how long one stream trusts the access check made when it
// opened. The browser reconnects on its own and is checked again, so a removed
// user or a tightened artifact stops receiving changes within this window.
var maxStreamAge = 2 * time.Hour

// events streams changes as server-sent events. Each event id is the change
// sequence number, so a reconnecting browser resumes where it left off.
func (h *Handler) events(w http.ResponseWriter, r *http.Request, a *domain.Artifact, cfg *appdata.Config, c appdata.Caller) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	cursor, _ := strconv.ParseInt(r.URL.Query().Get("cursor"), 10, 64)
	if last := r.Header.Get("Last-Event-ID"); last != "" {
		cursor, _ = strconv.ParseInt(last, 10, 64)
	}
	updates, stop := h.data.Engine.Hub().Subscribe(a.ID)
	defer stop()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "retry: 3000\n\n")
	flusher.Flush()

	ticker := time.NewTicker(keepAlive)
	defer ticker.Stop()
	expire := time.NewTimer(maxStreamAge)
	defer expire.Stop()
	for {
		for more := true; more; {
			batch, err := h.data.Engine.Changes(r.Context(), a.ID, cfg, c, cursor, 500)
			if err != nil {
				return
			}
			if batch.Reset {
				fmt.Fprint(w, "event: reset\ndata: {}\n\n")
				flusher.Flush()
				return
			}
			for _, ev := range batch.Events {
				payload, _ := json.Marshal(ev)
				fmt.Fprintf(w, "id: %d\nevent: change\ndata: %s\n\n", ev.Seq, payload)
			}
			if batch.Next != cursor {
				fmt.Fprintf(w, "id: %d\nevent: cursor\ndata: %d\n\n", batch.Next, batch.Next)
			}
			flusher.Flush()
			cursor, more = batch.Next, batch.More
		}
		select {
		case <-r.Context().Done():
			return
		case <-expire.C:
			return
		case <-updates:
		case <-ticker.C:
			fmt.Fprint(w, ": keep-alive\n\n")
			flusher.Flush()
		}
	}
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
