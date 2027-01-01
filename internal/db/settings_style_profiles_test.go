// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import "testing"

func TestParseSettingsStyleProfiles(t *testing.T) {
	s, ok := parseSettings(`{"styleProfiles":{"combo-writing":{"caveman":"off","adhd":"off","antislop":"off"},"combo-coding":{"caveman":"lite"}}}`)
	if !ok {
		t.Fatal("parseSettings rejected a valid blob")
	}
	writing, found := s.StyleProfiles["combo-writing"]
	if !found || writing.Caveman != "off" || writing.ADHD != "off" || writing.Antislop != "off" {
		t.Errorf("combo-writing profile parsed wrong: %+v (found=%v)", writing, found)
	}
	if coding := s.StyleProfiles["combo-coding"]; coding.Caveman != "lite" || coding.ADHD != "" {
		t.Errorf("combo-coding profile parsed wrong: %+v", coding)
	}

	// Absent key: nil table, the historical global-only behavior.
	s, ok = parseSettings(`{}`)
	if !ok || s.StyleProfiles != nil {
		t.Errorf("absent styleProfiles must stay nil, got %+v ok=%v", s.StyleProfiles, ok)
	}

	// Malformed entries are dropped, never widened into a match.
	s, ok = parseSettings(`{"styleProfiles":{"combo-x":"off","combo-y":{"caveman":3},"":{"caveman":"off"}}}`)
	if !ok {
		t.Fatal("parseSettings rejected a malformed-but-readable blob")
	}
	if _, found := s.StyleProfiles["combo-x"]; found {
		t.Errorf("non-object profile must be dropped: %+v", s.StyleProfiles)
	}
	if _, found := s.StyleProfiles[""]; found {
		t.Errorf("empty pattern must be dropped: %+v", s.StyleProfiles)
	}
	// The non-string level entry (combo-y) must be dropped whole, not
	// kept as an all-inherit profile that still matches the lane.
	if _, found := s.StyleProfiles["combo-y"]; found {
		t.Errorf("non-string level profile must be dropped: %+v", s.StyleProfiles)
	}

	// One bad field poisons the entry even beside valid ones, and an
	// all-empty profile is a no-op match that must not be kept.
	s, ok = parseSettings(`{"styleProfiles":{"combo-mixed":{"caveman":"off","adhd":true},"combo-empty":{},"combo-blank":{"caveman":"  "},"combo-good":{"adhd":"LITE"}}}`)
	if !ok {
		t.Fatal("parseSettings rejected a malformed-but-readable blob")
	}
	for _, dropped := range []string{"combo-mixed", "combo-empty", "combo-blank"} {
		if _, found := s.StyleProfiles[dropped]; found {
			t.Errorf("%s must be dropped: %+v", dropped, s.StyleProfiles)
		}
	}
	if good := s.StyleProfiles["combo-good"]; good.ADHD != "lite" {
		t.Errorf("valid sibling profile lost or not normalized: %+v", s.StyleProfiles)
	}
}
