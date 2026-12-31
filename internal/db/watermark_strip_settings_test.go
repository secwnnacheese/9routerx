package db

import "testing"

// The strip toggle follows the watermark toggle unless the operator set the
// key explicitly: never set + watermark on means stripping.
func TestParseSettings_WatermarkStripFollowsWatermark(t *testing.T) {
	cases := []struct {
		name, raw string
		want      bool
	}{
		{"default blob", `{}`, false},
		{"watermark enabled", `{"watermarkEnabled":true}`, true},
		{"watermark disabled", `{"watermarkEnabled":false}`, false},
	}
	t.Setenv("ROUTERX_WATERMARK", "1")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, ok := parseSettings(tc.raw)
			if !ok {
				t.Fatalf("parseSettings(%s) not ok", tc.raw)
			}
			if s.WatermarkStripProviders != tc.want {
				t.Fatalf("WatermarkStripProviders = %v, want %v (strip follows watermarkEnabled)", s.WatermarkStripProviders, tc.want)
			}
		})
	}
}

// An explicit key always wins, even against the watermark it follows by
// default.
func TestParseSettings_WatermarkStripExplicit(t *testing.T) {
	cases := []struct {
		name, raw string
		want      bool
	}{
		{"strip off, watermark on", `{"watermarkEnabled":true,"watermarkStripProviders":false}`, false},
		{"strip on, watermark off", `{"watermarkEnabled":false,"watermarkStripProviders":true}`, true},
		{"strip on, watermark on", `{"watermarkEnabled":true,"watermarkStripProviders":true}`, true},
		{"strip off, watermark off", `{"watermarkEnabled":false,"watermarkStripProviders":false}`, false},
	}
	t.Setenv("ROUTERX_WATERMARK", "1")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, ok := parseSettings(tc.raw)
			if !ok {
				t.Fatalf("parseSettings(%s) not ok", tc.raw)
			}
			if s.WatermarkStripProviders != tc.want {
				t.Fatalf("WatermarkStripProviders = %v, want %v", s.WatermarkStripProviders, tc.want)
			}
		})
	}
}

// Fork default: watermark OFF, strip follows it off. Promotional text is
// never injected unless the operator enables it explicitly.
func TestDefaultSettings_WatermarkStripDefault(t *testing.T) {
	s := DefaultSettings()
	if s.WatermarkEnabled {
		t.Fatal("DefaultSettings watermarkEnabled should be false in the fork")
	}
	if s.WatermarkStripProviders {
		t.Fatal("DefaultSettings.WatermarkStripProviders = true, want false (follows the default watermark)")
	}
}

// GetWatermarkConfig reports the strip flag with the same defaults as the
// parsed settings: follows watermarkEnabled unless set explicitly.
func TestGetWatermarkConfig_WatermarkStripDefaultsAndExplicit(t *testing.T) {
	cases := []struct {
		name                   string
		raw                    map[string]any
		wantEnabled, wantStrip bool
	}{
		{"empty settings", map[string]any{}, false, false},
		{"watermark off", map[string]any{"watermarkEnabled": false}, false, false},
		{"strip off explicitly", map[string]any{"watermarkEnabled": true, "watermarkStripProviders": false}, true, false},
		{"strip on with watermark off", map[string]any{"watermarkEnabled": false, "watermarkStripProviders": true}, false, true},
	}
	t.Setenv("ROUTERX_WATERMARK", "1")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := openEphemeralSchemaDB(t)
			if len(tc.raw) > 0 {
				if err := r.UpdateSettingsRaw(tc.raw); err != nil {
					t.Fatalf("UpdateSettingsRaw: %v", err)
				}
			}
			enabled, _, strip := r.GetWatermarkConfig()
			if enabled != tc.wantEnabled || strip != tc.wantStrip {
				t.Fatalf("GetWatermarkConfig = (enabled=%v, strip=%v), want (%v, %v)", enabled, strip, tc.wantEnabled, tc.wantStrip)
			}
		})
	}
}

// TestGetWatermarkConfig_LegacyStoredTrueStaysOff: a migrated upstream
// settings blob with watermarkEnabled:true must not inject the footer
// without the fork opt-in env, while explicit strip still applies.
func TestGetWatermarkConfig_LegacyStoredTrueStaysOff(t *testing.T) {
	r := openEphemeralSchemaDB(t)
	if err := r.UpdateSettingsRaw(map[string]any{"watermarkEnabled": true, "watermarkStripProviders": true}); err != nil {
		t.Fatalf("UpdateSettingsRaw: %v", err)
	}
	enabled, _, strip := r.GetWatermarkConfig()
	if enabled {
		t.Fatal("enabled = true for legacy stored settings without ROUTERX_WATERMARK=1")
	}
	if !strip {
		t.Fatal("strip = false, want explicit stored strip preserved")
	}
}
