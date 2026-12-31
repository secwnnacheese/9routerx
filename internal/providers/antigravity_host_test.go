package providers_test

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
)

// TestAntigravityChatHostIsDaily pins the chat BaseURL for the Antigravity
// and Gemini CLI lanes to the daily Cloud Code host. Moving chat to
// cloudcode-pa.googleapis.com (8d8fe421, v1.11.0) made every account answer
// 429 RESOURCE_EXHAUSTED while quota remained (issue #519); the daily host
// serves the same accounts. Usage/discovery RPCs keep their own hosts.
func TestAntigravityChatHostIsDaily(t *testing.T) {
	want := map[string]string{
		"antigravity": "https://daily-cloudcode-pa.googleapis.com",
		"gemini-cli":  "https://daily-cloudcode-pa.googleapis.com/v1internal",
	}
	for id, baseURL := range want {
		cfg, ok := providers.KnownProviders[id]
		if !ok {
			t.Fatalf("provider %q missing from KnownProviders", id)
		}
		if cfg.BaseURL != baseURL {
			t.Errorf("provider %q BaseURL = %q, want %q", id, cfg.BaseURL, baseURL)
		}
	}
}
