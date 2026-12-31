// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"testing"
	"time"
)

// A member backed by a pool must report the pool's state, not the last
// connection's: one usable connection is ok even while a sibling cools
// down, and a fully parked pool reports cooldown until its earliest
// recovery (the reset instant the 429 named).
func TestComboMemberHealthPoolAggregation(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	early := time.Now().UTC().Add(30 * time.Minute).Truncate(time.Second)
	late := time.Now().UTC().Add(5 * time.Hour).Truncate(time.Second)
	seed := func(id, provider, data string) {
		t.Helper()
		if _, err := repo.RawDB().Exec(
			`INSERT INTO providerConnections (id, provider, authType, name, isActive, data, createdAt, updatedAt)
			 VALUES (?, ?, 'apikey', ?, 1, ?, '2027-01-01T00:00:00Z', '2027-01-01T00:00:00Z')`,
			id, provider, id, data); err != nil {
			t.Fatal(err)
		}
	}
	// Pool A: first connection healthy, second parked — the old
	// last-connection-wins loop reported cooldown here.
	seed("a-ok", "glm", `{}`)
	seed("a-parked", "glm", `{"rateLimitedUntil":"`+late.Format(time.RFC3339)+`","lastError":{"message":"1308 usage limit","timestamp":"2027-01-01T00:00:00Z"}}`)
	// Pool B: every connection parked, at different resets.
	seed("b-late", "synthetic", `{"modelLock_hf:zai-org/GLM-5.2":"`+late.Format(time.RFC3339)+`"}`)
	seed("b-early", "synthetic", `{"rateLimitedUntil":"`+early.Format(time.RFC3339)+`","lastError":{"message":"429 rate limited","timestamp":"2027-01-01T00:00:00Z"}}`)

	h := &DashboardHandler{Repo: repo}
	health := h.comboMemberHealth([]string{"glm/glm-5.2", "synthetic/hf:zai-org/GLM-5.2"}, nil)
	if len(health) != 2 {
		t.Fatalf("health = %+v", health)
	}
	if health[0].Status != "ok" || health[0].Until != "" {
		t.Errorf("pool with a healthy connection = %+v, want ok with no until", health[0])
	}
	if health[1].Status != "cooldown" || health[1].Until != early.Format(time.RFC3339) {
		t.Errorf("fully parked pool = %+v, want cooldown until earliest reset %s", health[1], early.Format(time.RFC3339))
	}
	if health[1].LastError != "429 rate limited" {
		t.Errorf("fully parked pool lastError = %q, want the earliest-recovering connection's error", health[1].LastError)
	}
}
