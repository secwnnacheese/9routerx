## Added

- Usage history rows now name who actually served: the meta JSON always carries provider, model, connection and `servedMember`, plus the combo and a `fallbackReason` (`provider/model=status;...`) when earlier combo members failed, so a tail-served row can no longer masquerade as the combo head. `fallbackReason` is combo-only; `"none"` is written only when the attempt recorder saw attempts and none failed before the serving member — a combo row with no recorded attempts omits the field rather than guessing. The structured usage log line gains `combo`, `served_member` and `fallback_reason` keys on the same terms.

## Verification

- `go test -count=1 ./internal/handlers/chat/` green (`TestUsageMetaJSONFallbackReason`, `TestUsageMetaJSONFallbackReasonNoneForComboHead`, `TestUsageMetaJSONFallbackReasonComboOnlyAndEvidenceBased`); `go vet` clean.
