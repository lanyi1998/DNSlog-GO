package mcpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lanyi1998/DNSlog-GO/internal/config"
)

func TestSessionAndToolResults(t *testing.T) {
	users, domain := config.Config.User, config.Config.Dns.Domain
	t.Cleanup(func() {
		config.Config.User, config.Config.Dns.Domain = users, domain
	})
	config.Config.User = config.UserConfig{"test-secret-a": "alice", "test-secret-b": "bob"}
	config.Config.Dns.Domain = "example.test"
	handler := NewHandler()
	session := ""
	request := func(method, credential, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/mcp", strings.NewReader(body))
		if strings.HasPrefix(credential, "Bearer ") {
			req.Header.Set("Authorization", credential)
		} else {
			req.Header.Set("token", credential)
		}
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("Content-Type", "application/json")
		if session != "" {
			req.Header.Set("Mcp-Session-Id", session)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("unexpected status %d: %s", w.Code, w.Body.String())
		}
		return w
	}
	init := request("POST", "test-secret-a", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`, http.StatusOK)
	session = init.Header().Get("Mcp-Session-Id")
	if session == "" {
		t.Fatal("missing session ID")
	}
	defer request("DELETE", "test-secret-a", "", http.StatusNoContent)
	const verify = `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"verify_token","arguments":{}}}`
	request("POST", "Bearer test-secret-b", verify, http.StatusForbidden)
	request("DELETE", "test-secret-b", "", http.StatusForbidden)
	body := request("POST", "Bearer test-secret-a", verify, http.StatusOK).Body.String()
	if strings.Contains(body, "test-secret-a") || !strings.Contains(body, "alice.example.test") {
		t.Fatal("verify_token must return only the dedicated subdomain")
	}
	for _, length := range []string{"", `"length":1`, `"length":63`, `"length":64`, `"length":0`, `"length":-1`} {
		call := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"random_subdomain","arguments":{` + length + `}}}`
		result := request("POST", "test-secret-a", call, http.StatusOK).Body.String()
		valid := strings.Contains(result, ".alice.example.test")
		if valid != (length == "" || length == `"length":1` || length == `"length":63`) {
			t.Errorf("unexpected result for %q: %s", length, result)
		}
	}
}

func TestPollInterval(t *testing.T) {
	for ms, want := range map[int]int{-1: 500, 0: 500, 1: 100, 100: 100, 250: 250} {
		if got := pollInterval(ms); got != time.Duration(want)*time.Millisecond {
			t.Errorf("interval_ms=%d: got %v, want %dms", ms, got, want)
		}
	}
}
