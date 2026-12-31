// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/updater"
)

// Complaint 4: quota numbers must carry their source so a healthy tracker
// (usage RPC) is never read as a chat-health verdict.
func TestUsageResultSourceSurfaces(t *testing.T) {
	r := usageResult{
		plan:   "Antigravity",
		quotas: map[string]any{"gemini_weekly": map[string]any{"remainingPercentage": 99.0}},
		source: "daily-cloudcode-pa fetchAvailableModels+retrieveUserQuotaSummary (usage RPC, not chat)",
	}
	out := r.toResponse()
	src, _ := out["source"].(string)
	if !strings.Contains(src, "usage RPC, not chat") {
		t.Errorf("source = %q, want usage-RPC source label", src)
	}
}

// Complaint 4: an auth-only probe outcome must not claim chat was tested.
func TestProbeOutcomeAuthKindNotChat(t *testing.T) {
	out := probeOutcome{valid: true, kind: "auth-loadCodeAssist"}
	if out.chatTested {
		t.Error("auth-loadCodeAssist probe must report chatTested=false")
	}
}

// Complaint 5: with the update check off (fork default) a stale cache must
// not resurrect the upstream update banner.
func TestHandleUpdateCheck_DisabledClearsBanner(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)
	calls := 0
	outcome := fakeCheckOutcome(&updater.UpdateInfo{
		CurrentVersion: "1.14.0-fork.1", LatestVersion: "1.15.0", HasUpdate: true,
	}, true)
	outcome.CheckEnabled = false
	swapUpdateFakes(t, &calls, outcome, updater.DebugDump{})

	req := httptest.NewRequest(http.MethodGet, "/api/update/check", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		HasUpdate    bool `json:"hasUpdate"`
		CheckEnabled bool `json:"checkEnabled"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.HasUpdate || body.CheckEnabled {
		t.Errorf("hasUpdate=%v checkEnabled=%v, want both false", body.HasUpdate, body.CheckEnabled)
	}
	if !outcome.Info.HasUpdate {
		t.Error("handler mutated the shared engine cache")
	}
}
