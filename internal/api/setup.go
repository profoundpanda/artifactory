package api

import (
	"net/http"

	"github.com/profoundpanda/postview-oss/internal/httpx"
	"github.com/profoundpanda/postview-oss/internal/service"
)

func (a *API) setupStatus(w http.ResponseWriter, r *http.Request) {
	st, err := a.Setup.Status(r.Context(), r.URL.Query().Get("token"))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, st)
}

func (a *API) setupSave(w http.ResponseWriter, r *http.Request) {
	var in service.SetupInput
	if err := httpx.Decode(w, r, 16<<10, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := a.Setup.Save(r.Context(), in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	st, err := a.Setup.Status(r.Context(), in.Token)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, st)
}
