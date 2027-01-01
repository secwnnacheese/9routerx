// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package handlerutil

import "strings"

// MaskAPIKey returns the form of an API key that is safe to persist and display.
//
// The tail is kept because every key an instance mints shares the same
// `sk-{machineId}` prefix, so a prefix-only mask collapses a whole team key set
// into one row in the usage breakdown. Upstream made the same change
// (open-sse/../src/lib/db/repos/usageRepo.js maskApiKey, v0.5.91).
//
// Keys too short to have a distinguishing tail collapse to a fixed "***" — they
// are never real keys, and the previous "***" sentinel is kept so existing
// no-key usage rows stay in the same bucket instead of splitting. The
// revealed head+tail must never cover the whole key: at 9–12 runes the
// old 8+4 reveal overlapped and disclosed every character, and below 24
// runes a shorter 4+2 reveal keeps less than half the key visible. Real
// minted keys are far longer and keep the historical 8+4 shape, so
// existing usage buckets do not split.
func MaskAPIKey(key string) string {
	trimmed := strings.TrimSpace(key)
	switch n := RuneCount(trimmed); {
	case n <= 12:
		return "***"
	case n < 24:
		return RunePrefix(trimmed, 4) + "***" + RuneSuffix(trimmed, 2)
	default:
		return RunePrefix(trimmed, 8) + "***" + RuneSuffix(trimmed, 4)
	}
}
