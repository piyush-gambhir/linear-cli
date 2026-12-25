package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestIssueStartAssignUsesSingleMutation(t *testing.T) {
	run := func(t *testing.T, stateID, stateName, stateType string) ([]gqlCall, string) {
		t.Helper()
		var mu sync.Mutex
		var calls []gqlCall
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var c gqlCall
			_ = json.NewDecoder(r.Body).Decode(&c)
			mu.Lock()
			calls = append(calls, c)
			mu.Unlock()
			page := func(nodes string) string {
				return `{"nodes":[` + nodes + `],"pageInfo":{"hasNextPage":false,"endCursor":null}}`
			}
			issue := `{"id":"i1","identifier":"ENG-42","title":"Fix login","priority":2,"priorityLabel":"High","url":"https://linear.app/acme/issue/ENG-42","createdAt":"2026-12-01T00:00:00Z","updatedAt":"2026-12-01T00:00:00Z","state":{"id":"` + stateID + `","name":"` + stateName + `","type":"` + stateType + `"},"team":{"id":"t1","key":"ENG","name":"Engineering"},"labels":{"nodes":[]}}`
			updated := `{"id":"i1","identifier":"ENG-42","title":"Fix login","priority":2,"priorityLabel":"High","url":"https://linear.app/acme/issue/ENG-42","createdAt":"2026-12-01T00:00:00Z","updatedAt":"2026-12-01T00:00:00Z","state":{"id":"s-prog","name":"In Progress","type":"started"},"team":{"id":"t1","key":"ENG","name":"Engineering"},"labels":{"nodes":[]}}`
			var data string
			switch {
			case strings.Contains(c.Query, "viewer"):
				data = `{"viewer":{"id":"u-me","name":"Me","displayName":"me","email":"me@acme.com","active":true}}`
			case strings.Contains(c.Query, "issue(id"):
				data = `{"issue":` + issue + `}`
			case strings.Contains(c.Query, "workflowStates("):
				data = `{"workflowStates":` + page(`{"id":"s-todo","name":"Todo","type":"unstarted","position":0},{"id":"s-prog","name":"In Progress","type":"started","position":1}`) + `}`
			case strings.Contains(c.Query, "issueUpdate("):
				data = `{"issueUpdate":{"success":true,"issue":` + updated + `}}`
			default:
				t.Errorf("unexpected query: %s", c.Query)
				http.Error(w, "unexpected", 500)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":` + data + `}`))
		}))
		defer srv.Close()

		_, stderr, err := runCLI(t, srv.URL, t.TempDir(), "issue", "start", "ENG-42", "--assign", "-o", "json")
		if err != nil {
			t.Fatalf("err=%v stderr=%s", err, stderr)
		}
		return calls, stderr
	}

	calls, stderr := run(t, "s-todo", "Todo", "unstarted")
	if len(calls) != 4 {
		t.Fatalf("expected 4 GraphQL trips (viewer, issue, states, update), got %d", len(calls))
	}
	var updates []gqlCall
	for _, c := range calls {
		if strings.Contains(c.Query, "issueUpdate(") {
			updates = append(updates, c)
		}
	}
	if len(updates) != 1 {
		t.Fatalf("expected 1 issueUpdate mutation, got %d", len(updates))
	}
	in := updates[0].Variables["input"].(map[string]any)
	if in["assigneeId"] != "u-me" || in["stateId"] != "s-prog" {
		t.Fatalf("unexpected input: %v", in)
	}
	if !strings.Contains(stderr, "ENG-42: Todo -> In Progress") {
		t.Fatalf("unexpected stderr: %q", stderr)
	}

	callsAlready, stderrAlready := run(t, "s-prog", "In Progress", "started")
	if len(callsAlready) != 4 {
		t.Fatalf("already-started expected 4 GraphQL trips, got %d", len(callsAlready))
	}
	updates = nil
	for _, c := range callsAlready {
		if strings.Contains(c.Query, "issueUpdate(") {
			updates = append(updates, c)
		}
	}
	if len(updates) != 1 {
		t.Fatalf("already-started expected 1 issueUpdate mutation, got %d", len(updates))
	}
	in = updates[0].Variables["input"].(map[string]any)
	if in["assigneeId"] != "u-me" || in["stateId"] != nil {
		t.Fatalf("already-started input = %v; want only assigneeId", in)
	}
	if !strings.Contains(stderrAlready, "ENG-42 is already In Progress") {
		t.Fatalf("already-started stderr = %q", stderrAlready)
	}
}
