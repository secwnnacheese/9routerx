## Fixed
- `antigravity` and `gemini-cli` chat target
  `daily-cloudcode-pa.googleapis.com` again. Moving chat to
  `cloudcode-pa.googleapis.com` in v1.11.0 (8d8fe421) made every
  Antigravity account answer 429 RESOURCE_EXHAUSTED while quota remained,
  so Helium/Hydrogen lanes never served from v1.11 through v1.14
  (issue #519). Usage/discovery RPCs keep their existing hosts.
  A regression test pins both chat BaseURLs to the daily host.
- Auto-prune sweep no longer deletes disabled connection rows. A
  misclassified permanent error now leaves the connection disabled and
  recoverable instead of destroying its credential row; the sweep only
  reports how many disabled rows are past the TTL.
- Fork builds ship with no default update channel, so auto-update cannot
  overwrite the fork binary with an upstream release.

## Verification
- `TestAntigravityChatHostIsDaily` and
  `TestGeminiCLIRequestURLNotDoubled` pin the final request URLs.
- `TestForwardGeminiHostFallback` and
  `TestForwardGeminiFallback429DoesNotForgeQuota` pin the host-gone
  fallback and that a fallback 429 never forges a quota verdict.
- Isolated instance probe: Helium/Hydrogen lanes answered 200 served by
  antigravity, streaming and tool call included.
