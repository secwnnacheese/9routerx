### Fixed

- `MaskAPIKey` is idempotent again: a value already in mask shape (the stored
  display mask of a hash-only API key row) passes through unchanged. The
  short-key mask branch re-masked the 15-rune mask of a real key into a
  different spelling, so ledger readers matching usage rows by mask could
  orphan a hash-only key's spend (retention prune carry and per-key usage
  stats). Found while syncing upstream; both regression tests were red on
  the fork before the sync and are green now.
