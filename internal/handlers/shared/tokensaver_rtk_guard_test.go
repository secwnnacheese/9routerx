// 9RouterX — fork migration guard tests.
package shared

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
)

// Fork: RTK compression needs the ROUTERX_RTK=1 opt-in on top of the stored
// toggle. A migrated settings blob carrying rtkEnabled:true as the upstream
// default must not compress payloads after migration.
func TestRTKGuard_StoredToggleNeedsOptIn(t *testing.T) {
	tests := []struct {
		name   string
		stored bool
		env    string
		want   bool
	}{
		{name: "stored true without opt-in stays off", stored: true, env: "", want: false},
		{name: "stored true with opt-in turns on", stored: true, env: "1", want: true},
		{name: "stored false with opt-in stays off", stored: false, env: "1", want: false},
		{name: "stored false without opt-in stays off", stored: false, env: "", want: false},
		{name: "stored true with non-1 env stays off", stored: true, env: "true", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ROUTERX_RTK", tt.env)
			c := NewTokenSaverConfig(false, false, false)
			c.UpdateFromSettings(&db.SettingsData{RTKEnabled: tt.stored})
			if got := c.RTKEnabled(); got != tt.want {
				t.Errorf("RTKEnabled() = %v, want %v (stored=%v env=%q)", got, tt.want, tt.stored, tt.env)
			}
			if rtk, _, _ := c.Snapshot(); rtk != tt.want {
				t.Errorf("Snapshot() rtk = %v, want %v (stored=%v env=%q)", rtk, tt.want, tt.stored, tt.env)
			}
		})
	}
}
