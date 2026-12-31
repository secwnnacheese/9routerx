package proxy

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
)

type hostRoundTripper struct {
	statusByHost map[string]int
	seen         []string
}

func (h *hostRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	h.seen = append(h.seen, req.URL.Host)
	status := h.statusByHost[req.URL.Host]
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"response":{"candidates":[]}}`)),
		Request:    req,
	}, nil
}

// TestForwardGeminiHostFallback: when the daily host is gone (404), the
// same request retries once on the current host; a quota 429 from the
// daily host is final and never retries.
func TestForwardGeminiHostFallback(t *testing.T) {
	body := `{"model":"gemini-helium-medium","messages":[{"role":"user","content":"hi"}]}`
	cfg := &providers.ProviderConfig{BaseURL: antigravityDailyBaseURL}

	rt := &hostRoundTripper{statusByHost: map[string]int{
		"daily-cloudcode-pa.googleapis.com": http.StatusNotFound,
		"cloudcode-pa.googleapis.com":       http.StatusOK,
	}}
	resp, err := ForwardGemini(context.Background(), &http.Client{Transport: rt}, cfg, "tok", body, false, "proj", "gemini-helium-medium")
	if err != nil {
		t.Fatalf("fallback: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("fallback status = %d, want 200", resp.StatusCode)
	}
	if len(rt.seen) != 2 || rt.seen[1] != "cloudcode-pa.googleapis.com" {
		t.Fatalf("hosts tried = %v, want daily then cloudcode", rt.seen)
	}

	rt = &hostRoundTripper{statusByHost: map[string]int{
		"daily-cloudcode-pa.googleapis.com": http.StatusTooManyRequests,
		"cloudcode-pa.googleapis.com":       http.StatusOK,
	}}
	if _, err := ForwardGemini(context.Background(), &http.Client{Transport: rt}, cfg, "tok", body, false, "proj", "gemini-helium-medium"); err == nil {
		t.Fatal("429: want error, got nil")
	}
	if len(rt.seen) != 1 {
		t.Fatalf("429 hosts tried = %v, want daily only", rt.seen)
	}
}
