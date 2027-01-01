// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"bytes"
	"context"
	stdlog "log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/models"
)

// Complaint 1: a roster/quota-locked member must be skipped loudly, with the
// reason and recovery time, never silently dropped to the combo tail.
func TestAvailableConnections_LogsLockedMemberSkip(t *testing.T) {
	ClearAntigravityQuotaCache()
	defer ClearAntigravityQuotaCache()
	reset := time.Now().UTC().Add(2 * time.Hour).Truncate(time.Second)
	BlockAntigravityModelUntil("conn-ag-1", "gemini-helium-medium", reset)

	var buf bytes.Buffer
	stdlog.SetOutput(&buf)
	defer stdlog.SetOutput(os.Stderr)

	h := &ChatHandler{}
	conns := []*models.ProviderConnection{
		{ID: "conn-ag-1", Provider: "antigravity", IsActive: 1},
		{ID: "conn-ag-2", Provider: "antigravity", IsActive: 1},
	}
	locked := conns[0]
	eligible, _, _ := h.availableConnections(conns, "antigravity", "gemini-helium-medium", time.Now())
	if len(eligible) != 1 || eligible[0].ID != "conn-ag-2" {
		t.Fatalf("eligible = %v, want only conn-ag-2", eligible)
	}
	out := buf.String()
	for _, want := range []string{"member skipped", "conn-ag-1", "quota cache", reset.Format(time.RFC3339)} {
		if !strings.Contains(out, want) {
			t.Errorf("skip log missing %q; got: %s", want, out)
		}
	}

	reason, until, blocked := connectionModelBlockedReason(locked, "antigravity", "gemini-helium-medium")
	if !blocked || !until.Equal(reset) || !strings.Contains(reason, "quota") {
		t.Errorf("reason=%q until=%v blocked=%v, want quota until %v", reason, until, blocked, reset)
	}
}

// Complaint 1 (roster): the veto lifts at fetch+TTL and reports that time.
func TestAntigravityRosterBlockedUntil(t *testing.T) {
	ClearAntigravityQuotaCache()
	defer ClearAntigravityQuotaCache()
	fetched := time.Now().UTC().Truncate(time.Second)
	agRosterMu.Lock()
	agRosterCache["conn-r"] = map[string]struct{}{"gemini-3.8-flash": {}}
	agRosterAt["conn-r"] = fetched
	agRosterMu.Unlock()

	reason, until, blocked := AntigravityModelBlockedUntil("conn-r", "gemini-helium-medium")
	if !blocked || !strings.Contains(reason, "roster") {
		t.Fatalf("reason=%q blocked=%v, want roster veto", reason, blocked)
	}
	if want := fetched.Add(agRosterTTL); !until.Equal(want) {
		t.Errorf("until=%v, want roster expiry %v", until, want)
	}
}

// Complaint 8: usage meta always names serving provider+model+member, the
// combo, and why earlier members did not serve.
func TestUsageMetaJSONFallbackReason(t *testing.T) {
	rec := NewFallbackAttemptRecorder()
	rec.Record(FallbackAttempt{Provider: "antigravity", Model: "gemini-helium-medium", StatusCode: 429})
	rec.Record(FallbackAttempt{Provider: "gemini", Model: "gemini-helium", StatusCode: 200})
	ctx := WithComboDispatch(WithFallbackAttemptRecorder(context.Background(), rec), "combo-gemini-helium")
	info := &UsageLogInfo{Provider: "gemini", Model: "gemini-helium", ConnectionID: "c-tail", RequestedModel: "combo-gemini-helium"}
	meta := usageMetaJSON(ctx, info)
	for _, want := range []string{
		`"provider":"gemini"`, `"model":"gemini-helium"`, `"servedMember":"gemini/gemini-helium"`,
		`"combo":"combo-gemini-helium"`, `"fallbackReason":"antigravity/gemini-helium-medium=429"`,
		`"requestedModel":"combo-gemini-helium"`,
	} {
		if !strings.Contains(meta, want) {
			t.Errorf("meta missing %s; got %s", want, meta)
		}
	}
	if got := fallbackReasonFromAttempts(context.Background(), info); got != "" {
		t.Errorf("no-attempt reason = %q, want empty", got)
	}
}

// Hermes finding 4: a combo row whose head served first records
// fallbackReason "none" explicitly; absence must not be ambiguous with
// rows written before fallback tracking existed.
func TestUsageMetaJSONFallbackReasonNoneForComboHead(t *testing.T) {
	rec := NewFallbackAttemptRecorder()
	rec.Record(FallbackAttempt{Provider: "antigravity", Model: "gemini-helium-medium", StatusCode: 200})
	ctx := WithComboDispatch(WithFallbackAttemptRecorder(context.Background(), rec), "combo-gemini-helium")
	info := &UsageLogInfo{Provider: "antigravity", Model: "gemini-helium-medium", ConnectionID: "c-ag", RequestedModel: "combo-gemini-helium"}
	meta := usageMetaJSON(ctx, info)
	for _, want := range []string{
		`"servedMember":"antigravity/gemini-helium-medium"`,
		`"combo":"combo-gemini-helium"`, `"fallbackReason":"none"`,
	} {
		if !strings.Contains(meta, want) {
			t.Errorf("meta missing %s; got %s", want, meta)
		}
	}
	// A non-combo row carries no fallbackReason at all.
	plain := usageMetaJSON(context.Background(), &UsageLogInfo{Provider: "antigravity", Model: "gemini-helium"})
	if strings.Contains(plain, "fallbackReason") {
		t.Errorf("non-combo meta must omit fallbackReason; got %s", plain)
	}
}

// CodeRabbit minor: fallbackReason is combo-only. A non-combo request whose
// internal retry recorded a failed attempt must not carry the field, and a
// combo row with no recorded attempts must not guess "none".
func TestUsageMetaJSONFallbackReasonComboOnlyAndEvidenceBased(t *testing.T) {
	rec := NewFallbackAttemptRecorder()
	rec.Record(FallbackAttempt{Provider: "antigravity", Model: "gemini-helium-medium", StatusCode: 429})
	rec.Record(FallbackAttempt{Provider: "antigravity", Model: "gemini-helium-medium", StatusCode: 200})
	info := &UsageLogInfo{Provider: "antigravity", Model: "gemini-helium-medium", ConnectionID: "c-ag"}
	nonCombo := usageMetaJSON(WithFallbackAttemptRecorder(context.Background(), rec), info)
	if strings.Contains(nonCombo, "fallbackReason") {
		t.Errorf("non-combo meta leaked fallbackReason; got %s", nonCombo)
	}
	// Combo named but recorder empty: no evidence, no "none".
	empty := usageMetaJSON(
		WithComboDispatch(WithFallbackAttemptRecorder(context.Background(), NewFallbackAttemptRecorder()), "combo-x"),
		info)
	if strings.Contains(empty, "fallbackReason") {
		t.Errorf("combo meta with empty recorder guessed fallbackReason; got %s", empty)
	}
	// Combo named, recorder absent entirely: same.
	absent := usageMetaJSON(WithComboDispatch(context.Background(), "combo-x"), info)
	if strings.Contains(absent, "fallbackReason") {
		t.Errorf("combo meta without recorder guessed fallbackReason; got %s", absent)
	}
}
