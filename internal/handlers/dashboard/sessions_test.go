// 9RouterX — source port and modifications by https://github.com/yanstd888/
package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/sessionvault"
)

// sessionsRouter is the dashboard table over a temp database.
func sessionsRouter(t *testing.T) (chi.Router, *db.Repo) {
	t.Helper()
	t.Setenv("DATA_DIR", t.TempDir())
	repo, cleanup := setupTestDB(t)
	t.Cleanup(cleanup)
	h := NewDashboardHandler(repo)
	r := chi.NewRouter()
	RegisterRoutes(r, h)
	return r, repo
}

const sessionSecret = "cookie: __Host-auth=SUPERSECRETVALUE123; last page: deploy docker"

// The listing carries what the vault lists and nothing of the material: the
// session data never reaches the browser, sealed or not.
func TestHandleSessionsListsMetadataOnly(t *testing.T) {
	router, repo := sessionsRouter(t)
	if err := sessionvault.New(repo).Store(t.Context(), "deepseek-web", "a@x.com", sessionSecret); err != nil {
		t.Fatalf("Store: %v", err)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "deepseek-web") || !strings.Contains(body, "a@x.com") {
		t.Fatalf("body = %s, want the stored session metadata", body)
	}
	for _, leak := range []string{"SUPERSECRETVALUE123", "sessionData", "SessionData"} {
		if strings.Contains(body, leak) {
			t.Fatalf("body carries %q: %s", leak, body)
		}
	}
}
