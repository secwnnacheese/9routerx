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
}
