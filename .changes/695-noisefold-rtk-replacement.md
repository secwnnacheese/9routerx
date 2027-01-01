## Added
- NoiseFold (`internal/tokensaver/noisefold.go`): substance-preserving
  tool-output fold as the RTK replacement, opt-in via
  `9ROUTERX_NOISEFOLD=1` (default OFF, RTK wins when both are opted in).
  Folds ANSI/progress-overwrite noise, trailing whitespace, blank runs,
  consecutive duplicates with count, verbose test PASS boilerplate into a
  name list, common path prefixes and constant `ls -l` owner/group
  columns into header lines. No truncation; FAIL/SKIP/diagnostic lines,
  structured JSON, diffs, read-like and unresolved commands pass through
  untouched.

## Verification
- `go test ./internal/tokensaver/ ./internal/handlers/shared/` green,
  `go vet` on tokensaver/shared/chat green.
- Corpus A/B (47 payloads, same corpus as the RTK shadow): 15.38% byte
  saving excl. rare class, 13.99% on real payloads, diagnostic lines
  17/17 verbatim, idempotent, never grows.
