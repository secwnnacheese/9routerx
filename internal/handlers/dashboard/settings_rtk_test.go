// 9RouterX — fork migration guard tests.
package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Fork: GET /api/settings reports the effective RTK state. A migrated blob
// storing rtkEnabled:true (upstream default) must read OFF while
// ROUTERX_RTK is unset, because compression is off; with the opt-in it
// reads back ON. Stored false stays OFF either way.
func TestHandleGetSettings_RTKEffectiveState(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)
	get := func() bool {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		enabled, _ := body["rtkEnabled"].(bool)
		return enabled
	}

	if err := repo.UpdateSettingsRaw(map[string]any{"rtkEnabled": true}); err != nil {
		t.Fatalf("seed settings: %v", err)
	}
	t.Setenv("ROUTERX_RTK", "")
	if get() {
		t.Error("stored rtkEnabled=true without opt-in must read OFF (effective)")
	}
	t.Setenv("ROUTERX_RTK", "1")
	if !get() {
		t.Error("stored rtkEnabled=true with ROUTERX_RTK=1 must read ON")
	}

	if err := repo.UpdateSettingsRaw(map[string]any{"rtkEnabled": false}); err != nil {
		t.Fatalf("seed settings: %v", err)
	}
	if get() {
		t.Error("stored rtkEnabled=false with ROUTERX_RTK=1 must read OFF")
	}
}
