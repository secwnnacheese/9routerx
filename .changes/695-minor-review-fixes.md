## Fixed
- Usage `fallbackReason` is combo-only again: a non-combo request whose internal retry recorded a failed attempt no longer leaks the field, and a combo row with no recorded attempts omits it instead of guessing `"none"` (`"none"` now requires recorded attempts with no earlier failure).
- Combo member health loads connections once per `GET /api/combos` answer instead of per combo/provider, reports no-auth members with no connection row as healthy, ignores historical `lastError` on recovered connections and model-scoped errors belonging to a sibling model, and names the most recent error.
- A style-profile entry with a present-but-non-string level (or no effective level at all) is dropped by the settings parser instead of matching its lane as an all-inherit no-op.
