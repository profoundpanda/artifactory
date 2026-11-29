package api

import (
	"net/http"
	"strconv"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/httpx"
	"github.com/profoundpanda/postview-oss/internal/service"
	"github.com/profoundpanda/postview-oss/internal/store"
)

func (a *API) listPeople(w http.ResponseWriter, r *http.Request) {
	people, err := a.Accounts.ListPeople(r.Context(), userFrom(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, people)
}

func (a *API) createInvite(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string      `json:"email"`
		Role  domain.Role `json:"role"`
	}
	if err := httpx.Decode(w, r, 4<<10, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	inv, err := a.Accounts.Invite(r.Context(), userFrom(r), body.Email, body.Role)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"invite": inv, "loginUrl": a.Config.URL("/login")})
}

func (a *API) revokeInvite(w http.ResponseWriter, r *http.Request) {
	if err := a.Accounts.RevokeInvite(r.Context(), userFrom(r), r.PathValue("email")); err != nil {
		httpx.Error(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) updateUser(w http.ResponseWriter, r *http.Request) {
	var patch service.UserPatch
	if err := httpx.Decode(w, r, 4<<10, &patch); err != nil {
		httpx.Error(w, r, err)
		return
	}
	u, err := a.Accounts.UpdateUser(r.Context(), userFrom(r), r.PathValue("id"), patch)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, u)
}

func (a *API) listAudit(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	before, _ := strconv.ParseInt(q.Get("before"), 10, 64)
	limit, _ := strconv.Atoi(q.Get("limit"))
	entries, err := a.Audit.List(r.Context(), userFrom(r), store.AuditFilter{
		ActorID: q.Get("actor"), Action: q.Get("action"), TargetID: q.Get("target"), Before: before, Limit: limit,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if entries == nil {
		entries = []domain.AuditEntry{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"entries": entries})
}
