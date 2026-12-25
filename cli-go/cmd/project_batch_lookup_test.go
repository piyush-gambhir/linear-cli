package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestProjectCreateBatchesUsersAndTeams(t *testing.T) {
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
		var data string
		switch {
		case strings.Contains(c.Query, "projectCreate("):
			data = `{"projectCreate":{"success":true,"project":{"id":"p1","name":"Launch","slugId":"launch","url":"https://linear.app/acme/project/launch","state":"planned","teams":{"nodes":[]}}}}`
		case strings.Contains(c.Query, "users("):
			// Simulate >10 users across fallback matching: if caller passed first=10,
			// truncation would hide ambiguous matches and break the test.
			if first, ok := c.Variables["first"].(float64); ok && first == 10 {
				t.Errorf("batched users query must use limit 0 (full page size), got first=10")
			}
			f, _ := json.Marshal(c.Variables["filter"])
			if strings.Contains(string(f), "containsIgnoreCase") {
				data = `{"users":` + page(`{"id":"u-carol","name":"Carol Danvers","displayName":"cdanvers","email":"carol@acme.com","active":true}`) + `}`
			} else {
				data = `{"users":` + page(
					`{"id":"u-alice","name":"Alice","displayName":"alice","email":"alice@acme.com","active":true},`+
						`{"id":"u-bob","name":"Bob","displayName":"bob","email":"bob@acme.com","active":true}`,
				) + `}`
			}
		case strings.Contains(c.Query, "teams("):
			data = `{"teams":` + page(
				`{"id":"t1","key":"APP","name":"App"},`+
					`{"id":"t2","key":"WEB","name":"Web"}`,
			) + `}`
		default:
			t.Errorf("unexpected query: %s", c.Query)
			http.Error(w, "unexpected", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":` + data + `}`))
	}))
	defer srv.Close()

	_, stderr, err := runCLI(t, srv.URL, t.TempDir(), "project", "create",
		"--name", "Launch",
		"--lead", "alice@acme.com",
		"--member", "alice@acme.com",
		"--member", "Bob",
		"--member", "Danvers",
		"--member", "bob",
		"--teams", "APP",
		"--teams", "WEB",
		"-o", "json")
	if err != nil {
		t.Fatalf("err=%v stderr=%s", err, stderr)
	}
	var userCalls, teamCalls, createCalls []gqlCall
	for _, c := range calls {
		switch {
		case strings.Contains(c.Query, "projectCreate("):
			createCalls = append(createCalls, c)
		case strings.Contains(c.Query, "users("):
			userCalls = append(userCalls, c)
		case strings.Contains(c.Query, "teams("):
			teamCalls = append(teamCalls, c)
		}
	}
	// 1 exact users batch + 1 containsIgnoreCase fallback batch (for "Danvers" only).
	if len(userCalls) != 2 {
		t.Fatalf("expected 2 batched users queries (exact + fallback), got %d", len(userCalls))
	}
	if first, _ := userCalls[0].Variables["first"].(float64); first != 100 {
		t.Fatalf("expected first=100 (limit: 0) on batched users query, got %v", userCalls[0].Variables["first"])
	}
	if len(teamCalls) != 1 {
		t.Fatalf("expected 1 batched teams query, got %d", len(teamCalls))
	}
	if len(createCalls) != 1 {
		t.Fatalf("expected 1 projectCreate call, got %d", len(createCalls))
	}
	in := createCalls[0].Variables["input"].(map[string]any)
	if in["leadId"] != "u-alice" {
		t.Fatalf("leadId = %v; want u-alice", in["leadId"])
	}
	memberIDs, _ := in["memberIds"].([]any)
	wantMembers := []string{"u-alice", "u-bob", "u-carol", "u-bob"}
	if len(memberIDs) != len(wantMembers) {
		t.Fatalf("memberIds = %v; want %v", memberIDs, wantMembers)
	}
	for i, w := range wantMembers {
		if memberIDs[i] != w {
			t.Fatalf("memberIds[%d] = %v; want %q", i, memberIDs[i], w)
		}
	}
	teamIDs, _ := in["teamIds"].([]any)
	if len(teamIDs) != 2 || teamIDs[0] != "t1" || teamIDs[1] != "t2" {
		t.Fatalf("teamIds = %v; want [t1 t2]", teamIDs)
	}
}

func TestProjectCreateBatchedUserAmbiguityError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var c gqlCall
		_ = json.NewDecoder(r.Body).Decode(&c)
		page := func(nodes string) string {
			return `{"nodes":[` + nodes + `],"pageInfo":{"hasNextPage":false,"endCursor":null}}`
		}
		var data string
		if strings.Contains(c.Query, "users(") {
			data = `{"users":` + page(
				`{"id":"u-a","name":"Alice One","displayName":"alice1","email":"alice1@acme.com","active":true},`+
					`{"id":"u-a2","name":"Alice Two","displayName":"alice2","email":"alice2@acme.com","active":true},`+
					`{"id":"u-b","name":"Bob","displayName":"bob","email":"bob@acme.com","active":true}`,
			) + `}`
		} else {
			t.Errorf("unexpected query: %s", c.Query)
			http.Error(w, "unexpected", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":` + data + `}`))
	}))
	defer srv.Close()

	_, stderr, err := runCLI(t, srv.URL, t.TempDir(), "project", "create",
		"--name", "Launch",
		"--member", "Bob",
		"--member", "Alice",
		"--teams", "APP",
		"-o", "json")
	var e struct {
		Error string `json:"error"`
	}
	want := `user "Alice" matches several people: alice1 <alice1@acme.com>, alice2 <alice2@acme.com>; use an email`
	if err == nil || json.Unmarshal([]byte(stderr), &e) != nil || e.Error != want {
		t.Fatalf("expected ambiguity error %q, got err=%v stderr=%q", want, err, stderr)
	}
}
