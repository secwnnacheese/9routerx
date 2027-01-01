## Fixed
- Argon quota blocks are tier-isolated again: an exhausted `gemini-4-argon-high` parks the bare `gemini-4-argon` ID but no longer blocks explicit medium/low requests through the reason/recovery verdict; family weekly/session buckets still park every Argon tier.
- A stored legacy SSO auth mode no longer hides the password form: auth status reports the effective password mode (SSO login is not implemented in this build), and a profile save round-tripping the stored legacy value unchanged is accepted while switching to another SSO mode stays refused.
- A 429's explicit retry instruction (`Retry-After`, `retry-after-ms`, RetryInfo) is no longer extended by `x-ratelimit-reset-*` headers, and reset windows whose matching remaining header is still positive are skipped — a brief token-window limit no longer parks a connection for a multi-hour request-window reset.

## Verification
- `TestAntigravityQuota_ArgonTierIsolation`, `TestLegacySSOStoredMode_LoginPageAndSaves`, and Groq-style cases in `TestRetryAfterWait_ProviderResetFormats` pin the three fixes.
