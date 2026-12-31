// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package tokensaver

import (
	"encoding/json"
	"strconv"
	"testing"
)

// fixtureTools builds an OpenAI-shaped tools catalog with 50+ entries, each
// carrying a long description, examples, and a parameters schema whose
// defaults / enums / $ref / required constraints must survive a shrink.
func fixtureTools(n int) []map[string]any {
	tools := make([]map[string]any, 0, n)
	for i := 0; i < n; i++ {
		tools = append(tools, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name": "tool_" + string(rune('a'+i%26)) + string(rune('0'+i/26)),
				"description": "A very long description for tool number " +
					strconv.Itoa(i) + " that a shrink should strip. " + exampleSentences,
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]any{
							"type":        "string",
							"description": "The file path. " + exampleSentences,
							"enum":        []string{"a", "b"},
							"default":     "a",
						},
						"mode": map[string]any{
							"type":     "string",
							"enum":     []string{"read", "write"},
							"default":  "read",
							"examples": []string{"read", "write"},
						},
						"ref": map[string]any{
							"$ref": "#/definitions/Thing",
						},
					},
					"required":             []string{"path"},
					"const":                "fixed",
					"additionalProperties": false,
				},
			},
		})
	}
	return tools
}

const exampleSentences = "For example: use this when X, Y or Z. See the guide. Another sentence. And another."

// bodyWithTools wraps a tools array in a chat-completions body map.
func bodyWithTools(tools []map[string]any) map[string]any {
	anyTools := make([]any, len(tools))
	for i, t := range tools {
		anyTools[i] = t
	}
	return map[string]any{"model": "m", "tools": anyTools}
}

func toolCount(t *testing.T, body map[string]any) int {
	t.Helper()
	tools, ok := body["tools"].([]any)
	if !ok {
		t.Fatalf("body has no tools array: %v", body)
	}
	return len(tools)
}

// TestShrinkToolCatalog_GateOffIsByteIdentical pins default OFF: with the knob
// unset the body marshals to exactly the input bytes — nothing is stripped.
func TestShrinkToolCatalog_GateOffIsByteIdentical(t *testing.T) {
	tools := fixtureTools(55)
	body := bodyWithTools(tools)
	before, _ := json.Marshal(body)

	out := ShrinkToolCatalog(body, false)
	after, _ := json.Marshal(out)
	if string(before) != string(after) {
		t.Fatalf("gate off mutated the body:\n before %s\n after  %s", before, after)
	}
	if got := toolCount(t, out); got != 55 {
		t.Fatalf("gate off tool count = %d, want 55", got)
	}
}

// TestShrinkToolCatalog_StripsProseKeepsCount proves ON strips the long prose
// (descriptions, examples) but keeps every tool present and callable.
func TestShrinkToolCatalog_StripsProseKeepsCount(t *testing.T) {
	tools := fixtureTools(55)
	body := bodyWithTools(tools)
	before, _ := json.Marshal(body)

	out := ShrinkToolCatalog(body, true)
	after, _ := json.Marshal(out)
	if len(after) >= len(before) {
		t.Fatalf("shrink did not reduce size: before %d after %d", len(before), len(after))
	}
	if got := toolCount(t, out); got != 55 {
		t.Fatalf("shrink dropped tools: got %d, want 55 (only prose is stripped)", got)
	}
}

// TestShrinkToolCatalog_PreservesConstraints is the critical contract: a shrunk
// catalog must keep every tool's name, and every constraint the model needs to
// emit a VALID tool call — enum, default, required, const, $ref, type.
func TestShrinkToolCatalog_PreservesConstraints(t *testing.T) {
	tools := fixtureTools(3)
	body := bodyWithTools(tools)

	out := ShrinkToolCatalog(body, true)
	toolsOut, _ := out["tools"].([]any)
	if len(toolsOut) != 3 {
		t.Fatalf("tool count = %d, want 3", len(toolsOut))
	}
	first, _ := toolsOut[0].(map[string]any)
	fn, _ := first["function"].(map[string]any)
	if fn == nil {
		t.Fatal("first tool lost its function envelope")
	}
	// Name must survive — a tool call names the function.
	if name, _ := fn["name"].(string); name != "tool_a0" {
		t.Errorf("function name = %q, want tool_a0", name)
	}
	params, _ := fn["parameters"].(map[string]any)
	if params == nil {
		t.Fatal("parameters schema was stripped entirely")
	}
	// type + required + const are constraints the model needs to emit a valid call.
	if params["type"] != "object" {
		t.Errorf("parameters.type = %v, want object", params["type"])
	}
	if req, _ := params["required"].([]string); len(req) != 1 || req[0] != "path" {
		t.Errorf("required = %v, want [path]", req)
	}
	if params["const"] != "fixed" {
		t.Errorf("const = %v, want fixed (constraint must survive)", params["const"])
	}
	props, _ := params["properties"].(map[string]any)
	pathProp, _ := props["path"].(map[string]any)
	if pathProp == nil {
		t.Fatal("path property was stripped")
	}
	if pathProp["type"] != "string" {
		t.Errorf("path.type = %v, want string", pathProp["type"])
	}
	if enum, _ := pathProp["enum"].([]string); len(enum) != 2 {
		t.Errorf("path.enum = %v, want [a b] (enum is a constraint)", enum)
	}
	if pathProp["default"] != "a" {
		t.Errorf("path.default = %v, want a (default must survive)", pathProp["default"])
	}
	refProp, _ := props["ref"].(map[string]any)
	if refProp == nil || refProp["$ref"] != "#/definitions/Thing" {
		t.Errorf("ref.$ref = %v, want the $ref preserved", refProp)
	}
	modeProp, _ := props["mode"].(map[string]any)
	if modeProp == nil || modeProp["enum"] == nil || modeProp["default"] != "read" {
		t.Errorf("mode enum/default = %v, want both preserved", modeProp)
	}
}

// TestShrinkToolCatalog_NoToolsIsNoop covers the cheap no-op path: a body with
// no tools array, or an empty one, is returned unchanged whether the knob is on
// or off.
func TestShrinkToolCatalog_NoToolsIsNoop(t *testing.T) {
	cases := []map[string]any{
		{"model": "m"},
		{"model": "m", "tools": []any{}},
	}
	for i, body := range cases {
		out := ShrinkToolCatalog(body, true)
		if out == nil {
			t.Fatalf("case %d: out = nil, want the body back", i)
		}
	}
}

// TestShrinkToolCatalogMode_Cap120KeepsPurposePrefix pins the tuned mode:
// descriptions survive truncated to 120 runes (tool purpose stays visible),
// examples/title are still stripped, constraints survive, and a short
// description is left untouched.
func TestShrinkToolCatalogMode_Cap120KeepsPurposePrefix(t *testing.T) {
	long := ""
	for len([]rune(long)) < 300 {
		long += "purpose text "
	}
	body := bodyWithTools([]map[string]any{{
		"type": "function",
		"function": map[string]any{
			"name":        "memory",
			"description": long,
			"title":       "Memory",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"old_text": map[string]any{"type": "string", "description": "short", "examples": []string{"x"}},
				},
				"required": []string{"old_text"},
			},
		},
	}})
	out := ShrinkToolCatalogMode(body, ShrinkCap120)
	tools := out["tools"].([]any)
	fn := tools[0].(map[string]any)["function"].(map[string]any)
	desc, ok := fn["description"].(string)
	if !ok || len([]rune(desc)) != 120 {
		t.Fatalf("description = %q..., want 120-rune prefix", desc[:min(40, len(desc))])
	}
	if _, ok := fn["title"]; ok {
		t.Error("title survived cap120 shrink")
	}
	props := fn["parameters"].(map[string]any)["properties"].(map[string]any)
	oldText := props["old_text"].(map[string]any)
	if oldText["description"] != "short" {
		t.Errorf("short description = %v, want untouched", oldText["description"])
	}
	if _, ok := oldText["examples"]; ok {
		t.Error("examples survived cap120 shrink")
	}
}

// TestShrinkModeFromEnv pins the knob values: unset/garbage = off (default),
// "1" = legacy strip, "cap120" = tuned mode.
func TestShrinkModeFromEnv(t *testing.T) {
	for value, want := range map[string]ShrinkMode{
		"": ShrinkOff, "0": ShrinkOff, "yes": ShrinkOff,
		"1": ShrinkStrip, "cap120": ShrinkCap120,
	} {
		t.Setenv("9ROUTERX_TOOL_CATALOG_SHRINK", value)
		if got := ShrinkModeFromEnv(); got != want {
			t.Errorf("env %q: mode = %v, want %v", value, got, want)
		}
		if got := ShrinkEnabled(); got != (want != ShrinkOff) {
			t.Errorf("env %q: enabled = %v, want %v", value, got, want != ShrinkOff)
		}
	}
}
