package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestIssueUpdateBatchesLabelLookups(t *testing.T) {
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
		issue := `{"id":"i1","identifier":"ENG-42","title":"Fix login","priority":2,"priorityLabel":"High","url":"https://linear.app/acme/issue/ENG-42","createdAt":"2026-12-01T00:00:00Z","updatedAt":"2026-12-01T00:00:00Z","state":{"id":"s-prog","name":"In Progress","type":"started"},"team":{"id":"t1","key":"ENG","name":"Engineering"},"labels":{"nodes":[]}}`
		var data string
		switch {
		case strings.Contains(c.Query, "issue(id"):
			data = `{"issue":` + issue + `}`
		case strings.Contains(c.Query, "issueLabels("):
			data = `{"issueLabels":` + page(
				`{"id":"l-ws-bug","name":"Bug"},`+
					`{"id":"l-t1-bug","name":"bug","team":{"id":"t1","key":"ENG","name":"Engineering"}},`+
					`{"id":"l-qa","name":"needs-qa"},`+
					`{"id":"l-wip","name":"wip","team":{"id":"t1","key":"ENG","name":"Engineering"}}`,
			) + `}`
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
	defer srv.Close()

	uuidLabel := "11111111-1111-1111-1111-111111111111"
	_, stderr, err := runCLI(t, srv.URL, t.TempDir(), "issue", "update", "ENG-42",
		"--label", "BUG,"+uuidLabel, "--add-label", "needs-qa,bug", "--remove-label", "wip", "-o", "json")
	if err != nil {
		t.Fatalf("err=%v stderr=%s", err, stderr)
	}
	var labelCalls, updateCalls []gqlCall
	for _, c := range calls {
		if strings.Contains(c.Query, "issueLabels(") {
			labelCalls = append(labelCalls, c)
		}
		if strings.Contains(c.Query, "issueUpdate(") {
			updateCalls = append(updateCalls, c)
		}
	}
	if len(labelCalls) != 1 {
		t.Fatalf("expected 1 batched issueLabels query, got %d", len(labelCalls))
	}
	// Verify case-insensitive dedup of "BUG" and "bug" in the GraphQL filter.
	filter := labelCalls[0].Variables["filter"].(map[string]any)
	ors := filter["or"].([]any)
	if len(ors) != 3 {
		t.Fatalf("expected 3 deduplicated label clauses (bug, needs-qa, wip), got %d: %v", len(ors), ors)
	}
	if len(updateCalls) != 1 {
		t.Fatalf("expected 1 issueUpdate call, got %d", len(updateCalls))
	}
	in := updateCalls[0].Variables["input"].(map[string]any)
	assertSlice := func(key string, want ...string) {
		t.Helper()
		raw, _ := in[key].([]any)
		if len(raw) != len(want) {
			t.Fatalf("%s = %v; want %v", key, raw, want)
		}
		for i, w := range want {
			if raw[i] != w {
				t.Fatalf("%s[%d] = %v; want %q", key, i, raw[i], w)
			}
		}
	}
	assertSlice("labelIds", "l-t1-bug", uuidLabel)
	assertSlice("addedLabelIds", "l-qa", "l-t1-bug")
	assertSlice("removedLabelIds", "l-wip")
}
