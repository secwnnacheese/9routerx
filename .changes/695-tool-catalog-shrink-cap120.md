## Added
- `9ROUTERX_TOOL_CATALOG_SHRINK=cap120`: tool descriptions are capped at 120 runes instead of stripped whole (examples/title still removed, every constraint kept). `1` keeps the legacy strip-all behaviour; unset/garbage stays off. A/B on a real 20-tool agent catalog: strip saved 73% of prompt but cost 8.3 points of first-call tool accuracy; cap120 keeps roughly 70% of that saving with the tool's purpose still visible.

## Verification
- `TestShrinkToolCatalogMode_Cap120KeepsPurposePrefix` and `TestShrinkModeFromEnv` pin the mode; tokensaver suite green.
