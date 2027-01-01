package executor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/providers"
)

func TestOVHModelPacingAndOptionalAuth(t *testing.T) {
	resetOVHPacingForTest()
	// Fake clock + no-op sleep: assert the pacing arithmetic without paying the
	// two real 30s intervals the old version slept through.
	origNow, origWait := ovhNow, ovhWait
	t.Cleanup(func() { ovhNow, ovhWait = origNow, origWait })
	clock := time.Now()
	var waits []time.Duration
	ovhNow = func() time.Time { return clock }
	ovhWait = func(_ context.Context, d time.Duration) error {
		waits = append(waits, d)
		clock = clock.Add(d) // advancing past the wait satisfies the next call
		return nil
	}

	// First send to a model is immediate.
	if err := waitOVHModel(context.Background(), "same-model"); err != nil {
		t.Fatal(err)
	}
	if len(waits) != 0 {
		t.Fatalf("first send waited %v, want immediate", waits)
	}
	// Second send to the same model is paced by one interval.
	if err := waitOVHModel(context.Background(), "same-model"); err != nil {
		t.Fatal(err)
	}
	if len(waits) != 1 || waits[0] != ovhModelInterval {
		t.Fatalf("same-model pacing waits = %v, want one %v", waits, ovhModelInterval)
	}
	// A different model has its own lane and is immediate.
	if err := waitOVHModel(context.Background(), "other-model"); err != nil {
		t.Fatal(err)
	}
	if len(waits) != 1 {
		t.Fatalf("other-model waited: waits = %v, want still 1", waits)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer operator-key" {
			t.Errorf("Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer server.Close()
	cfg := providers.ProviderConfig{BaseURL: server.URL, AuthHeader: "Authorization", AuthScheme: "bearer", AuthOptional: true}
	req := &Request{Ctx: context.Background(), Client: server.Client(), Config: &cfg, Provider: "ovh", APIKey: "operator-key", Body: []byte(`{"model":"other-model","messages":[{"role":"user","content":"hello"}]}`), ModelName: "other-model"}
	if err := ForwardOpenAI(httptest.NewRecorder(), req); err != nil {
		t.Fatal(err)
	}
}
