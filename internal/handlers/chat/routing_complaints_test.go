// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"context"
	"strings"
	"testing"
)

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
