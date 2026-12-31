// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package updater

import (
	"context"
	"testing"
)

// TestForkUpdateChannelUnconfigured pins the fork's update channel: both
// defaults stay empty so no check or auto-update can reach the upstream
// repository and overwrite this fork's binary with an upstream release
// (dropping fork fixes). CheckUpdate must refuse the unconfigured channel
// instead of dialing out. An operator may still set UPDATE_URL/UPDATE_REPO
// to the fork's own releases explicitly.
func TestForkUpdateChannelUnconfigured(t *testing.T) {
	if DefaultUpdateURL != "" {
		t.Errorf("DefaultUpdateURL = %q, want empty in the fork", DefaultUpdateURL)
	}
	if DefaultGitHubRepo != "" {
		t.Errorf("DefaultGitHubRepo = %q, want empty in the fork", DefaultGitHubRepo)
	}
	t.Setenv("UPDATE_URL", "")
	t.Setenv("UPDATE_REPO", "")
	if _, err := CheckUpdate(context.Background()); err == nil {
		t.Error("CheckUpdate with no configured channel: want error, got nil")
	}
}
