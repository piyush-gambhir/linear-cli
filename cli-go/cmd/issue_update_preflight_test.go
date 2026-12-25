package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestIssueUpdateSkipsPreflightWhenContextUnused(t *testing.T) {
	newSrv := func(t *testing.T) (*[]gqlCall, *httptest.Server) {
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
			issue := `{"id":"i1","identifier":"ENG-42","title":"Fix login","priority":2,"priorityLabel":"High","url":"https://linear.app/acme/issue/ENG-42","createdAt":"2026-12-01T00:00:00Z","updatedAt":"2026-12-01T00:00:00Z","state":{"id":"s-prog","name":"In Progress","type":"started"},"team":{"id":"t1","key":"ENG","name":"Engineering"},"project":{"id":"p1","name":"Alpha"},"labels":{"nodes":[]}}`
			var data string
			switch {
			case strings.Contains(c.Query, "issue(id"):
				data = `{"issue":` + issue + `}`
			case strings.Contains(c.Query, "workflowStates("):
				data = `{"workflowStates":` + page(`{"id":"s-prog","name":"In Progress","type":"started","position":1}`) + `}`
			case strings.Contains(c.Query, "issueUpdate("):
				data = `{"issueUpdate":{"success":true,"issue":` + issue + `}}`
			default:
				t.Errorf("unexpected query: %s", c.Query)
				http.Error(w, "unexpected", 500)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":` + data + `}`))
		}))
		t.Cleanup(srv.Close)
		return &calls, srv
	}
	count := func(calls []gqlCall, substr string) int {
		n := 0
		for _, c := range calls {
			if strings.Contains(c.Query, substr) {
				n++
			}
		}
		return n
	}

	// Independent update: 1 call total, 0 preflight issue(id) calls.
	calls, srv := newSrv(t)
	if _, stderr, err := runCLI(t, srv.URL, t.TempDir(), "issue", "update", "ENG-42", "--title", "New", "--priority", "high", "-o", "json"); err != nil {
		t.Fatalf("independent update failed: %v %s", err, stderr)
	}
	if len(*calls) != 1 || count(*calls, "issue(id") != 0 || count(*calls, "issueUpdate(") != 1 {
		t.Fatalf("independent update expected 1 issueUpdate and 0 issue(id), got %d calls", len(*calls))
	}

	// UUID state + UUID label: 0 preflight issue(id) calls.
	uuidVal := "11111111-1111-1111-1111-111111111111"
	calls, srv = newSrv(t)
	if _, stderr, err := runCLI(t, srv.URL, t.TempDir(), "issue", "update", "ENG-42", "--state", uuidVal, "--label", uuidVal, "-o", "json"); err != nil {
		t.Fatalf("uuid update failed: %v %s", err, stderr)
	}
	if len(*calls) != 1 || count(*calls, "issue(id") != 0 || count(*calls, "issueUpdate(") != 1 {
		t.Fatalf("uuid update expected 1 issueUpdate and 0 issue(id), got %d calls", len(*calls))
	}

	// UUID milestone without --project: MUST keep preflight issue(id) check for projectID.
	calls, srv = newSrv(t)
	if _, stderr, err := runCLI(t, srv.URL, t.TempDir(), "issue", "update", "ENG-42", "--milestone", uuidVal, "-o", "json"); err != nil {
		t.Fatalf("milestone update failed: %v %s", err, stderr)
	}
	if count(*calls, "issue(id") != 1 || count(*calls, "issueUpdate(") != 1 {
		t.Fatalf("milestone uuid without --project must fetch issue(id), got %d issue(id) calls", count(*calls, "issue(id"))
	}

	// Non-UUID state without --move-to-team: MUST keep preflight issue(id) check.
	calls, srv = newSrv(t)
	if _, stderr, err := runCLI(t, srv.URL, t.TempDir(), "issue", "update", "ENG-42", "--state", "started", "-o", "json"); err != nil {
		t.Fatalf("state update failed: %v %s", err, stderr)
	}
	if count(*calls, "issue(id") != 1 || count(*calls, "workflowStates(") != 1 || count(*calls, "issueUpdate(") != 1 {
		t.Fatalf("non-UUID state must fetch issue(id), got %d calls", len(*calls))
	}

	// No flags: fail immediately with 0 HTTP calls.
	calls, srv = newSrv(t)
	_, stderr, err := runCLI(t, srv.URL, t.TempDir(), "issue", "update", "ENG-42")
	if err == nil || !strings.Contains(stderr, "nothing to change") || len(*calls) != 0 {
		t.Fatalf("no-flag update err=%v stderr=%q calls=%d", err, stderr, len(*calls))
	}
}
