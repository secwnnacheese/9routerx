// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"context"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
)

// postTestConnectionBody is postTestConnection with an explicit JSON body,
// for the opt-in chat probe flag.
func postTestConnectionBody(t *testing.T, repo *db.Repo, id, body string) (int, map[string]any) {
	t.Helper()
	router := setupTestRouter(repo)
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(http.MethodPost, "/api/providers/"+id+"/test", nil)
	} else {
		req = httptest.NewRequest(http.MethodPost, "/api/providers/"+id+"/test", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// stubAntigravityProbeDo answers loadCodeAssist (auth, with a project id)
// and generateContent (chat) separately, recording every URL hit so a test
// can prove the chat lane was — or was not — exercised.
func stubAntigravityProbeDo(t *testing.T, chatStatus int, chatBody string) *[]string {
	t.Helper()
	var urls []string
	original := connectionProbeDo
	t.Cleanup(func() { connectionProbeDo = original })
	connectionProbeDo = func(_ context.Context, _ *http.Client, _ string, rawURL string, _ map[string]string, body []byte) (int, []byte, error) {
		urls = append(urls, rawURL)
		switch {
		case strings.Contains(rawURL, ":loadCodeAssist"):
			return http.StatusOK, []byte(`{"cloudaicompanionProject":"proj-1","currentTier":{"name":"Starter"}}`), nil
		case strings.Contains(rawURL, ":generateContent"):
			if !strings.Contains(string(body), `"maxOutputTokens":1`) {
				t.Errorf("chat probe body must cap output at 1 token: %s", body)
			}
			if !strings.Contains(string(body), `"project":"proj-1"`) {
				t.Errorf("chat probe must carry the loadCodeAssist project id: %s", body)
			}
			return chatStatus, []byte(chatBody), nil
		default:
			t.Errorf("unexpected probe URL %s", rawURL)
			return http.StatusNotFound, nil, nil
		}
	}
	return &urls
}

func seedAntigravityConn(t *testing.T, repo *db.Repo) {
	t.Helper()
	data := `{"accessToken":"tok","refreshToken":"ref"}`
	if err := repo.CreateProviderConnectionFull("ag1", "antigravity", "oauth", "AG", nil, data); err != nil {
		t.Fatalf("create connection: %v", err)
	}
}

// Default OFF: a plain Test Connection stays the auth probe and never
// spends a chat request.
func TestChatProbe_DefaultOffAuthOnly(t *testing.T) {
	repo, cleanup := setupProbeTestDB(t)
	defer cleanup()
	seedAntigravityConn(t, repo)
	urls := stubAntigravityProbeDo(t, http.StatusOK, `{}`)

	status, body := postTestConnectionBody(t, repo, "ag1", "")
	if status != http.StatusOK || body["valid"] != true {
		t.Fatalf("status/body = %d %v", status, body)
	}
	if body["probeKind"] != "auth-loadCodeAssist" || body["chatTested"] != false {
		t.Errorf("probeKind/chatTested = %v/%v, want auth-loadCodeAssist/false", body["probeKind"], body["chatTested"])
	}
	for _, u := range *urls {
		if strings.Contains(u, "generateContent") {
			t.Errorf("default probe must not call chat, hit %s", u)
		}
	}
}

// Opt-in: probeChat runs one minimal generateContent on the daily chat
// host and labels the result with the serving provider/model/host.
func TestChatProbe_OptInServes(t *testing.T) {
	repo, cleanup := setupProbeTestDB(t)
	defer cleanup()
	seedAntigravityConn(t, repo)
	urls := stubAntigravityProbeDo(t, http.StatusOK,
		`{"response":{"modelVersion":"gemini-3.7-flash-tiered","usageMetadata":{"promptTokenCount":2,"candidatesTokenCount":1,"totalTokenCount":3}}}`)

	status, body := postTestConnectionBody(t, repo, "ag1", `{"probeChat":true}`)
	if status != http.StatusOK || body["valid"] != true {
		t.Fatalf("status/body = %d %v", status, body)
	}
	if body["probeKind"] != "chat" || body["chatTested"] != true {
		t.Errorf("probeKind/chatTested = %v/%v, want chat/true", body["probeKind"], body["chatTested"])
	}
	if body["servingProvider"] != "antigravity" {
		t.Errorf("servingProvider = %v, want antigravity", body["servingProvider"])
	}
	if body["probeModel"] != "gemini-3.7-flash-low" {
		t.Errorf("probeModel = %v, want gemini-3.7-flash-low", body["probeModel"])
	}
	if body["probeHost"] != "daily-cloudcode-pa.googleapis.com" {
		t.Errorf("probeHost = %v, want daily-cloudcode-pa.googleapis.com", body["probeHost"])
	}
	chatCalls := 0
	for _, u := range *urls {
		if strings.Contains(u, "daily-cloudcode-pa.googleapis.com/v1internal:generateContent") {
			chatCalls++
		}
	}
	if chatCalls != 1 {
		t.Errorf("chat calls = %d, want exactly 1 (urls %v)", chatCalls, *urls)
	}
	if data := readConnectionData(t, repo, "ag1"); data["testStatus"] != "active" {
		t.Errorf("testStatus = %v, want active", data["testStatus"])
	}
}

// The incident case: auth healthy, chat 429. The opt-in probe must fail
// the connection even though loadCodeAssist passed, and scope the error
// to the probed model.
func TestChatProbe_AuthOkChat429Fails(t *testing.T) {
	repo, cleanup := setupProbeTestDB(t)
	defer cleanup()
	seedAntigravityConn(t, repo)
	stubAntigravityProbeDo(t, http.StatusTooManyRequests,
		`{"error":{"code":429,"message":"RESOURCE_EXHAUSTED","status":"RESOURCE_EXHAUSTED"}}`)

	status, body := postTestConnectionBody(t, repo, "ag1", `{"probeChat":true}`)
	if status != http.StatusOK || body["valid"] != false {
		t.Fatalf("status/body = %d %v, want valid=false", status, body)
	}
	if body["chatTested"] != true || body["probeKind"] != "chat" {
		t.Errorf("probeKind/chatTested = %v/%v, want chat/true", body["probeKind"], body["chatTested"])
	}
	errText, _ := body["error"].(string)
	if !strings.Contains(errText, "gemini-3.7-flash-low") || !strings.Contains(errText, "429") {
		t.Errorf("error = %q, want model-scoped 429", errText)
	}
	if data := readConnectionData(t, repo, "ag1"); data["testStatus"] != "error" {
		t.Errorf("testStatus = %v, want error", data["testStatus"])
	}
}

// probeChat on a provider with no chat probe must not silently pass as a
// chat test: the auth result stands, chatTested stays false, note says so.
func TestChatProbe_UnsupportedProviderNotes(t *testing.T) {
	repo, cleanup := setupProbeTestDB(t)
	defer cleanup()
	data := `{"accessToken":"tok"}`
	if err := repo.CreateProviderConnectionFull("gh1", "github", "oauth", "GH", nil, data); err != nil {
		t.Fatalf("create connection: %v", err)
	}
	stubProbeDo(t, func(_, _ string) (int, []byte) { return http.StatusOK, []byte(`{"login":"x"}`) })

	status, body := postTestConnectionBody(t, repo, "gh1", `{"probeChat":true}`)
	if status != http.StatusOK || body["valid"] != true {
		t.Fatalf("status/body = %d %v", status, body)
	}
	if body["chatTested"] != false {
		t.Errorf("chatTested = %v, want false", body["chatTested"])
	}
	note, _ := body["note"].(string)
	if !strings.Contains(note, "chat probe not supported") {
		t.Errorf("note = %q, want chat-probe-not-supported note", note)
	}
}
