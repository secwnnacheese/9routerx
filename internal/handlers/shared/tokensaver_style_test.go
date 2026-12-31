// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package shared

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
)

func styleTestConfig(profiles map[string]db.StyleProfile) *TokenSaverConfig {
	c := NewTokenSaverConfig(false, true, false)
	c.SetCaveman(true, "full")
	c.SetADHD(true, "full")
	c.SetAntislopLevel("lite")
	c.UpdateFromSettings(&db.SettingsData{
		CavemanEnabled: true, CavemanLevel: "full",
		ADHDEnabled: true, ADHDLevel: "full",
		AntislopLevel: "lite",
		StyleProfiles: profiles,
	})
	return c
}

func TestResolveStyleNoProfilesIsGlobal(t *testing.T) {
	c := styleTestConfig(nil)
	got := c.ResolveStyle("combo-writing")
	if got.Matched || got.Pattern != "" {
		t.Errorf("no profiles must not match, got %+v", got)
	}
	if !got.CavemanEnabled || got.CavemanLevel != "full" ||
		!got.ADHDEnabled || got.ADHDLevel != "full" || got.AntislopLevel != "lite" {
		t.Errorf("no profiles must resolve to the global style, got %+v", got)
	}
}

func TestResolveStyleExactOffAndOn(t *testing.T) {
	off := styleTestConfig(map[string]db.StyleProfile{
		"combo-writing": {Caveman: "off", ADHD: "off", Antislop: "off"},
	})
	got := off.ResolveStyle("combo-writing")
	if !got.Matched || got.Pattern != "combo-writing" {
		t.Fatalf("exact profile must match, got %+v", got)
	}
	if got.CavemanEnabled || got.ADHDEnabled || got.AntislopLevel != "off" {
		t.Errorf("exact OFF profile must disable all three, got %+v", got)
	}
	// A lane without an entry keeps the global style.
	other := off.ResolveStyle("combo-coding")
	if other.Matched || !other.CavemanEnabled || !other.ADHDEnabled || other.AntislopLevel != "lite" {
		t.Errorf("unlisted lane must inherit global, got %+v", other)
	}

	// Per-lane ON while the global style is off.
	on := NewTokenSaverConfig(false, false, false)
	on.UpdateFromSettings(&db.SettingsData{
		StyleProfiles: map[string]db.StyleProfile{
			"combo-coding": {Caveman: "lite", ADHD: "lite", Antislop: "lite"},
		},
	})
	got = on.ResolveStyle("combo-coding")
	if !got.CavemanEnabled || got.CavemanLevel != "lite" ||
		!got.ADHDEnabled || got.ADHDLevel != "lite" || got.AntislopLevel != "lite" {
		t.Errorf("per-lane ON must enable at the profile levels, got %+v", got)
	}
}

func TestResolveStylePartialInheritsGlobal(t *testing.T) {
	c := styleTestConfig(map[string]db.StyleProfile{
		"combo-docs": {Caveman: "off"},
	})
	got := c.ResolveStyle("combo-docs")
	if got.CavemanEnabled {
		t.Errorf("caveman off expected, got %+v", got)
	}
	if !got.ADHDEnabled || got.ADHDLevel != "full" || got.AntislopLevel != "lite" {
		t.Errorf("empty fields must inherit global, got %+v", got)
	}
}

func TestResolveStylePrefixMatching(t *testing.T) {
	c := styleTestConfig(map[string]db.StyleProfile{
		"combo-writing":       {Caveman: "off", ADHD: "off", Antislop: "off"},
		"combo-writing-legal": {Caveman: "ultra"},
		"writing":             {Caveman: "off"},
	})
	// Prefix: combo-writing covers the writing family.
	got := c.ResolveStyle("combo-writing-docs")
	if got.Pattern != "combo-writing" || got.CavemanEnabled {
		t.Errorf("combo- prefix must match family lane, got %+v", got)
	}
	// Exact beats prefix.
	got = c.ResolveStyle("combo-writing-legal")
	if got.Pattern != "combo-writing-legal" || !got.CavemanEnabled || got.CavemanLevel != "ultra" {
		t.Errorf("exact must beat prefix, got %+v", got)
	}
	// Longest prefix wins over a shorter one.
	got = c.ResolveStyle("combo-writing-legal-brief")
	if got.Pattern != "combo-writing-legal" {
		t.Errorf("longest prefix must win, got %+v", got)
	}
	// A pattern without the combo- prefix only matches exactly.
	got = c.ResolveStyle("writing-docs")
	if got.Matched {
		t.Errorf("non-combo pattern must not prefix-match, got %+v", got)
	}
	got = c.ResolveStyle("writing")
	if !got.Matched || got.CavemanEnabled {
		t.Errorf("non-combo pattern must still exact-match, got %+v", got)
	}
	// Empty requested model never matches.
	if got := c.ResolveStyle(""); got.Matched {
		t.Errorf("empty requested model must not match, got %+v", got)
	}
}

func TestResolveStyleProfilesReplaceAndClear(t *testing.T) {
	c := styleTestConfig(map[string]db.StyleProfile{
		"combo-writing": {Caveman: "off"},
	})
	if got := c.ResolveStyle("combo-writing"); got.CavemanEnabled {
		t.Fatalf("profile should be live, got %+v", got)
	}
	// Removing the table from settings must clear it live, not keep a stale copy.
	c.UpdateFromSettings(&db.SettingsData{
		CavemanEnabled: true, CavemanLevel: "full",
		ADHDEnabled: true, ADHDLevel: "full", AntislopLevel: "lite",
	})
	if got := c.ResolveStyle("combo-writing"); got.Matched || !got.CavemanEnabled {
		t.Errorf("cleared profiles must fall back to global, got %+v", got)
	}
}
