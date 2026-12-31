### Fixed

- A 429 that names its reset now parks the connection for that window in every carrier the routed providers use: GLM's prose reset instant (`Your limit will reset at ...`, UTC+8), Google/Antigravity `quotaResetTimeStamp` metadata, OpenAI-compatible `x-ratelimit-reset*` / `ratelimit-reset` / `retry-after-ms` headers, and numeric `retry_after` / `retry_after_ms` / epoch `resets_at` body fields (previously only string fields, `Retry-After`, and Google `RetryInfo`/`quotaResetDelay` were read).
- The cap on a provider-named reset rises from 2h to 7d: GLM's 5-hour and weekly windows, Synthetic's 5-hour window, and Antigravity's weekly quota all reset past 2h, so the old cap re-picked the exhausted account every 2h. A reset naming no time keeps the classifier's exponential backoff, and a past or nonsense reset is ignored or capped at 7d.
- Combo `memberHealth` aggregates the whole connection pool order-independently: a member with one usable connection reports `ok` while a sibling cools down, and a fully parked pool reports `cooldown` until its earliest reset instead of whichever connection sorted last.

### Verification

- `go test ./internal/handlers/chat/ -run 'TestRetryAfterWait|TestRetryableCooldownSec|TestExtractResetDuration|TestRateLimitCooldownParks|TestComboRateLimitFailover' -count=1` passes, including new per-format parse and min/max bound cases.
- `go test ./internal/handlers/dashboard/ -run 'TestComboMemberHealth' -count=1` passes, including pool aggregation.
