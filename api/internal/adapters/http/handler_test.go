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

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	handler := httpadapter.NewHandler(application.NewAccountService(memory.NewAccountRepository()))
	server := httptest.NewServer(handler.Routes())
	t.Cleanup(server.Close)
	return server
}

func send(t *testing.T, server *httptest.Server, method, path, body string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(method, server.URL+path, strings.NewReader(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(respBody)
}

func TestSpecScenario(t *testing.T) {
	server := newServer(t)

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
		status, body := send(t, server, step.method, step.path, step.body)

		if status != step.wantStatus {
			t.Errorf("%s: status = %d, want %d", step.name, status, step.wantStatus)
		}
		if step.jsonBody {
			assertJSONEqual(t, step.name, body, step.wantBody)
		} else if body != step.wantBody {
			t.Errorf("%s: body = %q, want %q", step.name, body, step.wantBody)
		}
	}
}

func TestErrorResponses(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"malformed JSON", `{"type":`, http.StatusBadRequest},
		{"amount with wrong type", `{"type":"deposit", "destination":"100", "amount":"10"}`, http.StatusBadRequest},
		{"unknown event type", `{"type":"refund", "destination":"100", "amount":10}`, http.StatusBadRequest},
		{"invalid amount", `{"type":"deposit", "destination":"100", "amount":0}`, http.StatusBadRequest},
		{"deposit without destination", `{"type":"deposit", "amount":10}`, http.StatusBadRequest},
		{"withdraw without origin", `{"type":"withdraw", "amount":5}`, http.StatusBadRequest},
		{"transfer without destination", `{"type":"transfer", "origin":"100", "amount":5}`, http.StatusBadRequest},
		{"transfer to same account", `{"type":"transfer", "origin":"100", "amount":5, "destination":"100"}`, http.StatusBadRequest},
		{"non-existing account", `{"type":"withdraw", "origin":"200", "amount":5}`, http.StatusNotFound},
		{"withdraw with insufficient funds", `{"type":"withdraw", "origin":"100", "amount":11}`, http.StatusUnprocessableEntity},
		{"transfer with insufficient funds", `{"type":"transfer", "origin":"100", "amount":11, "destination":"300"}`, http.StatusUnprocessableEntity},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newServer(t)
			send(t, server, "POST", "/event", `{"type":"deposit", "destination":"100", "amount":10}`)

			status, body := send(t, server, "POST", "/event", tt.body)

			if status != tt.wantStatus || body != "0" {
				t.Fatalf("got %d %q, want %d \"0\"", status, body, tt.wantStatus)
			}
		})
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
