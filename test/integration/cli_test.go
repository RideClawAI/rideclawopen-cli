package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCLI_LoginThenFlightSearchUsesBearerToken(t *testing.T) {
	home := t.TempDir()
	token := "rdak_test_integration_token"

	login := exec.Command("go", "run", "../../cmd/rideclaw", "login", "--token", token, "--profile", "sandbox")
	login.Env = testEnv(home, "")
	if out, err := login.CombinedOutput(); err != nil {
		t.Fatalf("login failed: %v\n%s", err, out)
	}

	var gotAuth string
	var gotPath string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"ok","data":{"flight_no":"RC100"},"request_id":"req_cli"}`))
	}))
	defer server.Close()

	search := exec.Command("go", "run", "../../cmd/rideclaw", "flight", "search", "--from", "PEK", "--to", "SHA", "--date", "2026-07-01", "-o", "json")
	search.Env = testEnv(home, server.URL)
	out, err := search.CombinedOutput()
	if err != nil {
		t.Fatalf("flight search failed: %v\n%s", err, out)
	}

	if gotAuth != "Bearer "+token {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	if gotPath != "/open/v1/flight/search" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotBody["from_code"] != "PEK" || gotBody["to_code"] != "SHA" {
		t.Fatalf("request body = %#v", gotBody)
	}
	if !strings.Contains(string(out), `"flight_no": "RC100"`) {
		t.Fatalf("output = %s", out)
	}
}

func testEnv(home, baseURL string) []string {
	env := make([]string, 0, len(os.Environ())+2)
	for _, item := range os.Environ() {
		if strings.HasPrefix(item, "HOME=") ||
			strings.HasPrefix(item, "RIDECLAW_BASE_URL=") ||
			strings.HasPrefix(item, "RIDECLAW_TOKEN=") {
			continue
		}
		env = append(env, item)
	}
	env = append(env, "HOME="+home)
	if baseURL != "" {
		env = append(env, "RIDECLAW_BASE_URL="+baseURL)
	}
	return env
}
