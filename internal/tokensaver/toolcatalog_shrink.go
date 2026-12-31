// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package tokensaver

import "os"

// ShrinkMode selects how aggressively the tool catalog is compressed.
// The zero value is off: the request body stays byte-identical to what
// arrived, which is the default when the knob is unset.
type ShrinkMode int

const (
	ShrinkOff ShrinkMode = iota
	// ShrinkStrip removes every prose key (description included). This is
	// the historical "1" behaviour; measured A/B on a real 20-tool agent
	// catalog it saved the most tokens but cost first-call tool accuracy.
	ShrinkStrip
	// ShrinkCap120 keeps the first 120 runes of each description and strips
	// examples/title. It keeps the tool's purpose visible to the model at
	// roughly half the catalog cost of the full text.
	ShrinkCap120
)

// ShrinkModeFromEnv reads 9ROUTERX_TOOL_CATALOG_SHRINK: "1" = strip,
// "cap120" = capped descriptions, anything else (incl. unset) = off.
func ShrinkModeFromEnv() ShrinkMode {
	switch os.Getenv("9ROUTERX_TOOL_CATALOG_SHRINK") {
	case "1":
		return ShrinkStrip
	case "cap120":
		return ShrinkCap120
	default:
		return ShrinkOff
	}
}

// ShrinkEnabled reports whether B3 tool-catalog compression is switched on.
func ShrinkEnabled() bool {
	return ShrinkModeFromEnv() != ShrinkOff
}

// shrinkableStringKeys are the PROSE keys stripped when the catalog is shrunk.
// They carry examples and guidance the model can do without, so dropping them
// costs tokens but not correctness.
var shrinkableStringKeys = []string{
	"description",
	"examples",
	"example",
	"x-examples",
	"title",
}

const shrinkDescriptionCap = 120

// ShrinkToolCatalog compresses the `tools` array of a chat request body when
// enabled: it strips long descriptions, examples and schema prose while keeping
// every tool present and every constraint the model needs to emit a VALID tool
// call intact — name, type, enum, default, required, const, $ref.
//
// When enabled is false the body is returned unchanged (byte-identical): the
// historical path. A body with no `tools` array, or an empty one, is returned
// as-is either way.
//
// The shrink walks each tool object recursively and edits it IN PLACE, so the
// caller's map is mutated; the returned value is the same map for chaining.
func ShrinkToolCatalog(body map[string]any, enabled bool) map[string]any {
	if !enabled {
		return body
	}
	return ShrinkToolCatalogMode(body, ShrinkStrip)
}

// ShrinkToolCatalogMode is ShrinkToolCatalog with an explicit mode.
// ShrinkOff returns the body unchanged.
func ShrinkToolCatalogMode(body map[string]any, mode ShrinkMode) map[string]any {
	if mode == ShrinkOff || body == nil {
		return body
	}
	raw, ok := body["tools"]
	if !ok {
		return body
	}
	tools, ok := raw.([]any)
	if !ok || len(tools) == 0 {
		return body
	}
	for _, tool := range tools {
		shrinkNodeMode(tool, mode)
	}
	return body
}

// shrinkNode strips prose keys from one node and recurses into every value that
// could carry more schema. Constraint keys (enum, default, required, const,
// $ref, type, properties, ...) are never in the prose lists, so they survive.
func shrinkNodeMode(node any, mode ShrinkMode) {
	switch typed := node.(type) {
	case map[string]any:
		for _, key := range shrinkableStringKeys {
			if key == "description" && mode == ShrinkCap120 {
				if desc, ok := typed[key].(string); ok {
					typed[key] = capRunes(desc, shrinkDescriptionCap)
					continue
				}
			}
			delete(typed, key)
		}
		for _, v := range typed {
			shrinkNodeMode(v, mode)
		}
	case []any:
		for _, v := range typed {
			shrinkNodeMode(v, mode)
		}
	}
}

func capRunes(s string, cap int) string {
	runes := []rune(s)
	if len(runes) <= cap {
		return s
	}
	return string(runes[:cap])
}
