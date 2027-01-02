## Added

- Test-connection and quota-tracker answers now label their source: an auth-only probe is never presented as a chat-health verdict, and Antigravity usage numbers carry the RPC/host they came from.
- Opt-in chat probe for Antigravity/gemini-cli Test Connection: `POST /api/providers/{id}/test` with `{"probeChat":true}` (default OFF; absent body keeps the historical auth-only probe) runs exactly one real 1-token `generateContent` on the chat lane after the auth check, using the same projectId resolution as chat. The answer is labelled `probeKind:"chat"`, `chatTested:true`, `servingProvider`, `probeModel`, `probeHost`, stale `errorCode` is cleared, and a chat failure fails the connection even when auth passed. Dashboard: per-row "Test chat (uses ~1 token)" item on Antigravity/gemini-cli rows only, never part of the sweep; providers without a chat lane answer with an explicit not-supported note and `chatTested:false`.

## Verification

- `go test -count=1 ./internal/handlers/dashboard/` green (`TestChatProbe_DefaultOffAuthOnly`, `TestChatProbe_OptInServes`, `TestChatProbe_AuthOkChat429Fails`, `TestChatProbe_UnsupportedProviderNotes`, `TestUsageResultSourceSurfaces`, `TestProbeOutcomeAuthKindNotChat`); `bun test src/components/connections/connectionProbe.test.ts` green; web build green.
