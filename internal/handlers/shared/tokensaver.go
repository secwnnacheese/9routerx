// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package shared

import (
	"os"
	"strings"
	"sync"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/tokensaver"
)

// TokenSaverConfig holds runtime-configurable token saver flags and levels.
// Thread-safe via RWMutex. Zero value = all off.
type TokenSaverConfig struct {
	mu                      sync.RWMutex
	rtkEnabled              bool
	rtkMode                 string
	rtkIntensity            string
	rtkMaxLines             int
	rtkMaxChars             int
	rtkDeduplicate          bool
	rtkCategories           map[string]bool
	rtkFilters              map[string]bool
	rtkRawRetention         string
	cavemanEnabled          bool
	cavemanMode             string
	cavemanLevel            string
	cavemanAutoClarity      bool
	cavemanLanguage         string
	cavemanInputMode        bool
	cavemanPreserveKeywords string
	ponytailEnabled         bool
	ponytailLevel           string
	adhdEnabled             bool
	adhdLevel               string
	antislopLevel           string
	styleProfiles           map[string]db.StyleProfile
	systemPromptEnabled     bool
	systemPromptPrefix      string
	systemPromptSuffix      string
	injectionGuardEnabled   bool
	semanticCacheEnabled    bool
	semanticCacheTTL        int
	semanticCacheMaxEntries int

	// Headroom in-flight compression. Kept apart from the other savers because
	// it is the only one that talks to another process: the flag, the endpoint
	// and the deadline all have to be right before a request is worth spending
	// a round trip on.
	headroomEnabled   bool
	headroomURL       string
	headroomTimeoutMs int
}

// NewTokenSaverConfig creates config with initial values.
func NewTokenSaverConfig(rtk, caveman, ponytail bool) *TokenSaverConfig {
	return &TokenSaverConfig{
		rtkEnabled:     rtk,
		rtkMode:        "simple",
		rtkIntensity:   "standard",
		rtkMaxLines:    250,
		rtkMaxChars:    10 * 1024 * 1024,
		rtkDeduplicate: true,
		rtkCategories: map[string]bool{
			"git":     true,
			"build":   true,
			"test":    true,
			"package": true,
			"docker":  true,
			"system":  true,
		},
		rtkRawRetention:         "never",
		cavemanEnabled:          caveman,
		cavemanMode:             "simple",
		cavemanLevel:            "full",
		cavemanAutoClarity:      true,
		cavemanLanguage:         "en",
		cavemanInputMode:        false,
		cavemanPreserveKeywords: "",
		ponytailEnabled:         ponytail,
		ponytailLevel:           "full",
		adhdEnabled:             false,
		adhdLevel:               "full",
		systemPromptEnabled:     false,
		systemPromptPrefix:      "",
		systemPromptSuffix:      "",
		injectionGuardEnabled:   true, // on by default; toggle via settings
		// Off by default. The URL is a default the panel fills in, not a
		// decision, so it starts "not configured" and stays that way until an
		// operator turns headroomEnabled on.
		headroomEnabled:         false,
		headroomURL:             "",
		headroomTimeoutMs:       0,
		semanticCacheEnabled:    false,
		semanticCacheTTL:        1440,
		semanticCacheMaxEntries: 1000,
	}
}

// RTKOptedIn reports the operator's explicit RTK opt-in. Fork migration
// guard, mirroring the watermark guard: a settings blob written by upstream
// carries rtkEnabled:true as the shipped default, indistinguishable from an
// explicit operator choice, so payload compression also needs
// ROUTERX_RTK=1 in the service environment. Without it a migrated database
// can never start compressing payloads the operator did not ask to compress.
func RTKOptedIn() bool {
	return os.Getenv("ROUTERX_RTK") == "1"
}

// NoiseFoldEnabled reports the operator's explicit opt-in to the
// substance-preserving NoiseFold tool-output fold (tokensaver.NoiseFoldText),
// the replacement for RTK payload compression. It is env-only, default OFF,
// mirroring the RTK guard: no stored setting can turn payload rewriting on
// by itself. When both are opted in, RTK wins and NoiseFold does not run,
// so a body is never folded twice.
func NoiseFoldEnabled() bool {
	return os.Getenv("9ROUTERX_NOISEFOLD") == "1"
}

// RTKEnabled reports whether RTK input compression is effectively on: the
// stored/configured toggle AND the ROUTERX_RTK=1 opt-in. Every compression
// path reads this, so the guard cannot be bypassed by a stored legacy true.
func (c *TokenSaverConfig) RTKEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.rtkEnabled && RTKOptedIn()
}

// SetRTK toggles RTK input compression.
func (c *TokenSaverConfig) SetRTK(v bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rtkEnabled = v
}

// RTKIntensity returns the active RTK intensity ("minimal"|"standard"|"aggressive"|"extreme").
func (c *TokenSaverConfig) RTKIntensity() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.rtkIntensity == "" {
		return "standard"
	}
	return c.rtkIntensity
}

// CavemanEnabled reports whether Caveman terse output style is on.
func (c *TokenSaverConfig) CavemanEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cavemanEnabled
}

// CavemanLevel returns the active Caveman level, defaulting to "full".
func (c *TokenSaverConfig) CavemanLevel() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.cavemanLevel == "" {
		return "full"
	}
	return c.cavemanLevel
}

// SetCaveman toggles Caveman style and optionally sets its level.
func (c *TokenSaverConfig) SetCaveman(v bool, level ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cavemanEnabled = v
	if len(level) > 0 && level[0] != "" {
		c.cavemanLevel = level[0]
	}
}

// PonytailEnabled reports whether Ponytail lazy dev code style is on.
func (c *TokenSaverConfig) PonytailEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ponytailEnabled
}

// PonytailLevel returns the active Ponytail level, defaulting to "full".
func (c *TokenSaverConfig) PonytailLevel() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.ponytailLevel == "" {
		return "full"
	}
	return c.ponytailLevel
}

// SetPonytail toggles Ponytail style and optionally sets its level.
func (c *TokenSaverConfig) SetPonytail(v bool, level ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ponytailEnabled = v
	if len(level) > 0 && level[0] != "" {
		c.ponytailLevel = level[0]
	}
}

// ADHDEnabled reports whether ADHD action-first output style is on.
func (c *TokenSaverConfig) ADHDEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.adhdEnabled
}

// ADHDLevel returns the active ADHD level, defaulting to "full".
func (c *TokenSaverConfig) ADHDLevel() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.adhdLevel == "" {
		return "full"
	}
	return c.adhdLevel
}

// SetADHD toggles ADHD style and optionally sets its level.
func (c *TokenSaverConfig) SetADHD(v bool, level ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.adhdEnabled = v
	if len(level) > 0 && level[0] != "" {
		c.adhdLevel = level[0]
	}
}

// AntislopLevel returns the active Anti-slop level ("off", "lite", "full", "ultra").
func (c *TokenSaverConfig) AntislopLevel() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.antislopLevel == "" {
		return "off"
	}
	return c.antislopLevel
}

// SetAntislopLevel sets the Anti-slop level.
func (c *TokenSaverConfig) SetAntislopLevel(lvl string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.antislopLevel = lvl
}

// ResolvedStyle is the effective caveman/adhd/antislop style for one
// requested model (a combo name on combo lanes), after the per-lane
// styleProfiles table is applied over the global style. Matched reports
// whether a profile applied; Pattern is the table key that matched.
type ResolvedStyle struct {
	Matched        bool
	Pattern        string
	CavemanEnabled bool
	CavemanLevel   string
	ADHDEnabled    bool
	ADHDLevel      string
	AntislopLevel  string
}

// ResolveStyle resolves the style for a requested model. With no
// styleProfiles table (the default) or no matching entry it returns the
// global style exactly, so injection stays byte-identical to the
// historical path. Matching is deterministic and auditable: an exact
// pattern wins, otherwise the longest pattern that both starts with
// "combo-" and prefixes the requested name; no regex, and a pattern
// without the combo- prefix only ever matches exactly. Per field, ""
// inherits the global style, "off" disables the injector on this lane,
// and any other level enables it at that level.
func (c *TokenSaverConfig) ResolveStyle(requestedModel string) ResolvedStyle {
	c.mu.RLock()
	defer c.mu.RUnlock()
	style := ResolvedStyle{
		CavemanEnabled: c.cavemanEnabled,
		CavemanLevel:   c.cavemanLevel,
		ADHDEnabled:    c.adhdEnabled,
		ADHDLevel:      c.adhdLevel,
		AntislopLevel:  c.antislopLevel,
	}
	if style.CavemanLevel == "" {
		style.CavemanLevel = "full"
	}
	if style.ADHDLevel == "" {
		style.ADHDLevel = "full"
	}
	if style.AntislopLevel == "" {
		style.AntislopLevel = "off"
	}
	profile, pattern, ok := matchStyleProfile(c.styleProfiles, requestedModel)
	if !ok {
		return style
	}
	style.Matched = true
	style.Pattern = pattern
	style.CavemanEnabled, style.CavemanLevel = applyStyleLevel(profile.Caveman, style.CavemanEnabled, style.CavemanLevel)
	style.ADHDEnabled, style.ADHDLevel = applyStyleLevel(profile.ADHD, style.ADHDEnabled, style.ADHDLevel)
	if lvl := normalizeStyleLevel(profile.Antislop); lvl != "" {
		style.AntislopLevel = lvl
	}
	return style
}

func matchStyleProfile(profiles map[string]db.StyleProfile, requestedModel string) (db.StyleProfile, string, bool) {
	if len(profiles) == 0 || requestedModel == "" {
		return db.StyleProfile{}, "", false
	}
	if profile, ok := profiles[requestedModel]; ok {
		return profile, requestedModel, true
	}
	best := ""
	for pattern := range profiles {
		if !strings.HasPrefix(pattern, "combo-") || !strings.HasPrefix(requestedModel, pattern) {
			continue
		}
		if len(pattern) > len(best) {
			best = pattern
		}
	}
	if best == "" {
		return db.StyleProfile{}, "", false
	}
	return profiles[best], best, true
}

func normalizeStyleLevel(level string) string {
	return strings.ToLower(strings.TrimSpace(level))
}

func applyStyleLevel(level string, enabled bool, globalLevel string) (bool, string) {
	switch lvl := normalizeStyleLevel(level); lvl {
	case "":
		return enabled, globalLevel
	case "off":
		return false, globalLevel
	default:
		return true, lvl
	}
}

// SystemPromptEnabled reports whether global system prompt injection is on.
func (c *TokenSaverConfig) SystemPromptEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.systemPromptEnabled
}

// SystemPromptPrefix returns the text that must lead the system prompt.
func (c *TokenSaverConfig) SystemPromptPrefix() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.systemPromptPrefix
}

// SystemPromptSuffix returns the text that must end the system prompt.
func (c *TokenSaverConfig) SystemPromptSuffix() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.systemPromptSuffix
}

// SetSystemPrompt updates both slots atomically.
func (c *TokenSaverConfig) SetSystemPrompt(enabled bool, prefix, suffix string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.systemPromptEnabled = enabled
	c.systemPromptPrefix = prefix
	c.systemPromptSuffix = suffix
}

// InjectionGuardEnabled reports whether the prompt-injection detector is on.
func (c *TokenSaverConfig) InjectionGuardEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.injectionGuardEnabled
}

// SetInjectionGuard toggles the prompt-injection detector.
func (c *TokenSaverConfig) SetInjectionGuard(v bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.injectionGuardEnabled = v
}

// SemanticCacheEnabled reports whether prompt/response caching is active.
func (c *TokenSaverConfig) SemanticCacheEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.semanticCacheEnabled
}

// SemanticCacheTTL returns cached response lifetime in minutes.
func (c *TokenSaverConfig) SemanticCacheTTL() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.semanticCacheTTL <= 0 {
		return 1440
	}
	return c.semanticCacheTTL
}

// SemanticCacheMaxEntries returns max entries capacity.
func (c *TokenSaverConfig) SemanticCacheMaxEntries() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.semanticCacheMaxEntries <= 0 {
		return 1000
	}
	return c.semanticCacheMaxEntries
}

// SetSemanticCache toggles the prompt/response cache.
func (c *TokenSaverConfig) SetSemanticCache(v bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.semanticCacheEnabled = v
}

// Snapshot returns all current values. RTK is the effective state (stored
// toggle AND the ROUTERX_RTK=1 opt-in), matching RTKEnabled.
func (c *TokenSaverConfig) Snapshot() (rtk, caveman, ponytail bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.rtkEnabled && RTKOptedIn(), c.cavemanEnabled, c.ponytailEnabled
}

// RTKConfig returns the current RTKConfig snapshot.
func (c *TokenSaverConfig) RTKConfig() tokensaver.RTKConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cats := make(map[string]bool, len(c.rtkCategories))
	for k, v := range c.rtkCategories {
		cats[k] = v
	}
	filts := make(map[string]bool, len(c.rtkFilters))
	for k, v := range c.rtkFilters {
		filts[k] = v
	}
	return tokensaver.RTKConfig{
		Mode:         c.rtkMode,
		Intensity:    c.rtkIntensity,
		MaxLines:     c.rtkMaxLines,
		MaxChars:     c.rtkMaxChars,
		Deduplicate:  c.rtkDeduplicate,
		Categories:   cats,
		Filters:      filts,
		RawRetention: c.rtkRawRetention,
	}
}

// CavemanAutoClarity reports whether auto-clarity bypass is enabled.
func (c *TokenSaverConfig) CavemanAutoClarity() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cavemanAutoClarity
}

// CavemanLanguage returns the target language for Caveman prompts.
func (c *TokenSaverConfig) CavemanLanguage() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.cavemanLanguage == "" {
		return "en"
	}
	return c.cavemanLanguage
}

// CavemanInputMode reports whether input prompt pre-compression is enabled.
func (c *TokenSaverConfig) CavemanInputMode() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cavemanInputMode
}

// CavemanPreserveKeywords returns custom keywords that should not be stripped.
func (c *TokenSaverConfig) CavemanPreserveKeywords() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cavemanPreserveKeywords
}

// UpdateFromSettings updates TokenSaverConfig fields from a database SettingsData struct.
func (c *TokenSaverConfig) UpdateFromSettings(s *db.SettingsData) {
	if s == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rtkEnabled = s.RTKEnabled
	if s.RTKMode != "" {
		c.rtkMode = s.RTKMode
	}
	if s.RTKIntensity != "" {
		c.rtkIntensity = s.RTKIntensity
	}
	if s.RTKMaxLines > 0 {
		c.rtkMaxLines = s.RTKMaxLines
	}
	if s.RTKMaxChars > 0 {
		c.rtkMaxChars = s.RTKMaxChars
	}
	c.rtkDeduplicate = s.RTKDeduplicate
	if s.RTKCategories != nil {
		c.rtkCategories = make(map[string]bool, len(s.RTKCategories))
		for k, v := range s.RTKCategories {
			c.rtkCategories[k] = v
		}
	}
	if s.RTKFilters != nil {
		c.rtkFilters = make(map[string]bool, len(s.RTKFilters))
		for k, v := range s.RTKFilters {
			c.rtkFilters[k] = v
		}
	}
	if s.RTKRawRetention != "" {
		c.rtkRawRetention = s.RTKRawRetention
	}

	c.cavemanEnabled = s.CavemanEnabled
	if s.CavemanMode != "" {
		c.cavemanMode = s.CavemanMode
	}
	if s.CavemanLevel != "" {
		c.cavemanLevel = s.CavemanLevel
	}
	c.cavemanAutoClarity = s.CavemanAutoClarity
	if s.CavemanLanguage != "" {
		c.cavemanLanguage = s.CavemanLanguage
	}
	c.cavemanInputMode = s.CavemanInputMode
	c.cavemanPreserveKeywords = s.CavemanPreserveKeywords

	c.ponytailEnabled = s.PonytailEnabled
	if s.PonytailLevel != "" {
		c.ponytailLevel = s.PonytailLevel
	}
	c.adhdEnabled = s.ADHDEnabled
	if s.ADHDLevel != "" {
		c.adhdLevel = s.ADHDLevel
	}
	// Unconditional: "" is a real instruction here (off). Guarding on
	// non-empty meant deleting antislopLevel from settings left the old
	// level injecting forever.
	c.antislopLevel = s.AntislopLevel
	// Replaced wholesale, nil included: removing the table from settings
	// must clear the live profiles, not leave a stale copy injecting.
	if s.StyleProfiles == nil {
		c.styleProfiles = nil
	} else {
		c.styleProfiles = make(map[string]db.StyleProfile, len(s.StyleProfiles))
		for pattern, profile := range s.StyleProfiles {
			c.styleProfiles[pattern] = profile
		}
	}
	c.systemPromptEnabled = s.SystemPromptEnabled
	c.systemPromptPrefix = s.SystemPromptPrefix
	c.systemPromptSuffix = s.SystemPromptSuffix
	c.semanticCacheEnabled = s.SemanticCacheEnabled
	if s.SemanticCacheTTL > 0 {
		c.semanticCacheTTL = s.SemanticCacheTTL
	}
	if s.SemanticCacheMaxEntries > 0 {
		c.semanticCacheMaxEntries = s.SemanticCacheMaxEntries
	}
	c.headroomEnabled = s.HeadroomEnabled
	if s.HeadroomUrl != "" {
		c.headroomURL = s.HeadroomUrl
	}
	if s.HeadroomTimeoutMs > 0 {
		c.headroomTimeoutMs = s.HeadroomTimeoutMs
	}
}

// HeadroomDispatch returns, from one snapshot, whether in-flight compression
// is on, the proxy URL and deadline to use for this request, and the RTK
// intensity to dispatch with. Reading them together keeps a concurrent
// settings update from pairing one endpoint with another revision's policy.
// A zero deadline means the caller should fall back to the client's default.
func (c *TokenSaverConfig) HeadroomDispatch() (enabled bool, url string, timeoutMs int, intensity string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	intensity = c.rtkIntensity
	if intensity == "" {
		intensity = "standard"
	}
	return c.headroomEnabled, c.headroomURL, c.headroomTimeoutMs, intensity
}

// SetAll sets all flags atomically.
func (c *TokenSaverConfig) SetAll(rtk, caveman, ponytail bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rtkEnabled = rtk
	c.cavemanEnabled = caveman
	c.ponytailEnabled = ponytail
}
