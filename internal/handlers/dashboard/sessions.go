// 9RouterX — source port and modifications by https://github.com/yanstd888/
package dashboard

import (
	"github.com/yanstd888/9routerx/internal/handlerutil"
	"github.com/yanstd888/9routerx/internal/log"
	"github.com/yanstd888/9routerx/internal/sessionvault"
	"net/http"
)

// sessionStore is the vault over this handler's database: the same sealing the
// web executor writes through, read here for listing.
func (h *DashboardHandler) sessionStore() *sessionvault.Store {
	return sessionvault.New(h.Repo)
}

// HandleSessions serves GET /api/sessions: the stored web sessions as the
// vault lists them. SessionData is json:"-", so the material never leaves the
// server, sealed or not.
func (h *DashboardHandler) HandleSessions(w http.ResponseWriter, r *http.Request) {
	entries, err := h.sessionStore().List(r.Context())
	if err != nil {
		log.Error("sessions", "list failed", "error", err)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "sessions: read failed")
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"sessions": entries})
}
