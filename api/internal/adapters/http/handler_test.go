package http_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	httpadapter "ebanx/api/internal/adapters/http"
	"ebanx/api/internal/adapters/memory"
	"ebanx/api/internal/application"
)

func TestSpecScenario(t *testing.T) {
	handler := httpadapter.NewHandler(application.NewAccountService(memory.NewAccountRepository()))
	server := httptest.NewServer(handler.Routes())
	defer server.Close()

	steps := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantBody   string
		jsonBody   bool
	}{
		{"reset state", "POST", "/reset", "", 200, "OK", false},
		{"balance of non-existing account", "GET", "/balance?account_id=1234", "", 404, "0", false},
		{"create account with initial balance", "POST", "/event", `{"type":"deposit", "destination":"100", "amount":10}`,
			201, `{"destination": {"id":"100", "balance":10}}`, true},
		{"deposit into existing account", "POST", "/event", `{"type":"deposit", "destination":"100", "amount":10}`,
			201, `{"destination": {"id":"100", "balance":20}}`, true},
		{"balance of existing account", "GET", "/balance?account_id=100", "", 200, "20", false},
		{"withdraw from non-existing account", "POST", "/event", `{"type":"withdraw", "origin":"200", "amount":10}`,
			404, "0", false},
		{"withdraw from existing account", "POST", "/event", `{"type":"withdraw", "origin":"100", "amount":5}`,
			201, `{"origin": {"id":"100", "balance":15}}`, true},
		{"transfer from existing account", "POST", "/event", `{"type":"transfer", "origin":"100", "amount":15, "destination":"300"}`,
			201, `{"origin": {"id":"100", "balance":0}, "destination": {"id":"300", "balance":15}}`, true},
		{"transfer from non-existing account", "POST", "/event", `{"type":"transfer", "origin":"200", "amount":15, "destination":"300"}`,
			404, "0", false},
	}

	for _, step := range steps {
		req, _ := http.NewRequest(step.method, server.URL+step.path, strings.NewReader(step.body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != step.wantStatus {
			t.Errorf("%s: status = %d, want %d", step.name, resp.StatusCode, step.wantStatus)
		}
		if step.jsonBody {
			assertJSONEqual(t, step.name, string(body), step.wantBody)
		} else if string(body) != step.wantBody {
			t.Errorf("%s: body = %q, want %q", step.name, body, step.wantBody)
		}
	}
}

func assertJSONEqual(t *testing.T, name, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Errorf("%s: invalid JSON %q: %v", name, got, err)
		return
	}
	json.Unmarshal([]byte(want), &w)
	if !reflect.DeepEqual(g, w) {
		t.Errorf("%s: body = %s, want %s", name, got, want)
	}
}
