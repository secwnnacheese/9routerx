// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/translator"
)

func styleCtx(combo string) context.Context {
	return translator.WithRequestedModel(context.Background(), combo)
}

func TestApplyTokenSaversStyleProfiles(t *testing.T) {
	h, cleanup := setupHandlerForForward(t)
	defer cleanup()

	body := []byte(`{"messages":[{"role":"user","content":"write the report"}]}`)

	// Global style on, no per-lane table: byte-identical to the historical
	// path (no requested model in ctx at all).
	h.TokenSaver.UpdateFromSettings(&db.SettingsData{
		CavemanEnabled: true, CavemanLevel: "full",
		ADHDEnabled: true, ADHDLevel: "full", AntislopLevel: "lite",
	})
	historical, _, _, _ := h.applyTokenSavers(context.Background(), body, false)
	noTable, _, _, _ := h.applyTokenSavers(styleCtx("combo-writing"), body, false)
	if !bytes.Equal(historical, noTable) {
		t.Errorf("no styleProfiles table must be byte-identical to global behavior")
	}

	// Writing lane OFF, coding lane untouched.
	h.TokenSaver.UpdateFromSettings(&db.SettingsData{
		CavemanEnabled: true, CavemanLevel: "full",
		ADHDEnabled: true, ADHDLevel: "full", AntislopLevel: "lite",
		StyleProfiles: map[string]db.StyleProfile{
			"combo-writing": {Caveman: "off", ADHD: "off", Antislop: "off"},
		},
	})
	writing, _, _, _ := h.applyTokenSavers(styleCtx("combo-writing"), body, false)
	if !bytes.Equal(writing, body) {
		t.Errorf("writing lane with all styles off must pass the body through byte-identical, got %s", writing)
	}
	coding, _, _, _ := h.applyTokenSavers(styleCtx("combo-coding"), body, false)
	if !bytes.Equal(coding, historical) {
		t.Errorf("unlisted lane must keep the global injection byte-identical")
	}

	// Per-lane ON while global is off; other lanes stay clean.
	h.TokenSaver.UpdateFromSettings(&db.SettingsData{
		StyleProfiles: map[string]db.StyleProfile{
			"combo-coding": {Caveman: "lite", ADHD: "lite", Antislop: "lite"},
		},
	})
	on, _, _, _ := h.applyTokenSavers(styleCtx("combo-coding"), body, false)
	for _, marker := range []string{"antislop", "ADHD"} {
		if !strings.Contains(string(on), marker) {
			t.Errorf("per-lane ON output missing %q marker: %s", marker, on)
		}
	}
	off, _, _, _ := h.applyTokenSavers(styleCtx("combo-writing"), body, false)
	if !bytes.Equal(off, body) {
		t.Errorf("lane without a profile must stay byte-identical when global is off, got %s", off)
	}

	// Typo antislop level in a profile falls to lite, never the full core.
	h.TokenSaver.UpdateFromSettings(&db.SettingsData{
		StyleProfiles: map[string]db.StyleProfile{
			"combo-coding": {Antislop: "lit"},
		},
	})
	typo, _, _, _ := h.applyTokenSavers(styleCtx("combo-coding"), body, false)
	if !strings.Contains(string(typo), "You use antislop: rules for AI coding agents") {
		t.Errorf("typo antislop level must inject the lite prompt, got %d bytes", len(typo))
	}
	if strings.Contains(string(typo), "## What This Is") {
		t.Errorf("typo antislop level must not inject the full core")
	}
}

func TestUsageMetaStyleProfile(t *testing.T) {
	h, cleanup := setupHandlerForForward(t)
	defer cleanup()

	body := []byte(`{"messages":[{"role":"user","content":"write the report"}]}`)
	h.TokenSaver.UpdateFromSettings(&db.SettingsData{
		CavemanEnabled: true, CavemanLevel: "full",
		StyleProfiles: map[string]db.StyleProfile{
			"combo-writing": {Caveman: "off", ADHD: "off", Antislop: "off"},
		},
	})

	rec := NewFallbackAttemptRecorder()
	ctx := WithFallbackAttemptRecorder(styleCtx("combo-writing"), rec)
	h.applyTokenSavers(ctx, body, false)
	meta := usageMetaJSON(ctx, &UsageLogInfo{
		Provider: "antigravity", Model: "gemini-x", ConnectionID: "c1",
		RequestedModel: "combo-writing", ComboName: "combo-writing",
	})
	if !strings.Contains(meta, `"styleProfile":"combo-writing"`) {
		t.Errorf("usage meta must record the matched style profile, got %s", meta)
	}

	// No matched profile: the key is absent, meta byte-identical to before.
	rec2 := NewFallbackAttemptRecorder()
	ctx2 := WithFallbackAttemptRecorder(styleCtx("combo-coding"), rec2)
	h.applyTokenSavers(ctx2, body, false)
	meta2 := usageMetaJSON(ctx2, &UsageLogInfo{
		Provider: "antigravity", Model: "gemini-x", ConnectionID: "c1",
		RequestedModel: "combo-coding", ComboName: "combo-coding",
	})
	if strings.Contains(meta2, "styleProfile") {
		t.Errorf("unmatched lane must not carry styleProfile, got %s", meta2)
	}
}
