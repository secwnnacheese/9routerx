## Fixed
- Usage `fallbackReason` is combo-only again: a non-combo request whose internal retry recorded a failed attempt no longer leaks the field, and a combo row with no recorded attempts omits it instead of guessing `"none"` (`"none"` now requires recorded attempts with no earlier failure).
