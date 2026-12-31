// 9RouterX — fork regression tests.
package db

import "testing"

// TestForkSafeDefaults pins the fork's safe-by-default switches: no
// payload compression, no update check, no watermark on a fresh install.
func TestForkSafeDefaults(t *testing.T) {
	s := DefaultSettings()
	if s.RTKEnabled {
		t.Error("RTKEnabled default true, want false")
	}
	if s.UpdateCheckEnabled {
		t.Error("UpdateCheckEnabled default true, want false")
	}
	if s.AutoUpdate {
		t.Error("AutoUpdate default true, want false")
	}
	if s.WatermarkEnabled {
		t.Error("WatermarkEnabled default true, want false")
	}
	if s.SemanticCacheEnabled {
		t.Error("SemanticCacheEnabled default true, want false")
	}
}
