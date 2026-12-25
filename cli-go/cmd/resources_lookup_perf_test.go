package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const (
	testProjectUUID = "11111111-2222-3333-4444-555555556666"
	testProjectSlug = "8c1e5f0e9d1a"
	testProjectURL  = "https://linear.app/acme/project/api-v2-8c1e5f0e9d1a"
	testTeamUUID    = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	testUserUUID    = "99999999-8888-7777-6666-555555554444"
)

func gqlPage(nodes string) string {
	return `{"nodes":[` + nodes + `],"pageInfo":{"hasNextPage":false,"endCursor":null}}`
}

func newRecordingHandler(t *testing.T, fn func(c gqlCall) (string, string)) (*httptest.Server, func() []gqlCall) {
	t.Helper()
	var mu sync.Mutex
	var calls []gqlCall
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var c gqlCall
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			t.Errorf("decode request: %v", err)
			http.Error(w, "bad request", 400)
			return
		}
		mu.Lock()
		calls = append(calls, c)
		mu.Unlock()
		data, rawErr := fn(c)
		w.Header().Set("Content-Type", "application/json")
		if rawErr != "" {
			_, _ = w.Write([]byte(rawErr))
			return
		}
		_, _ = w.Write([]byte(`{"data":` + data + `}`))
	}))
	t.Cleanup(srv.Close)
	return srv, func() []gqlCall {
		mu.Lock()
		defer mu.Unlock()
		return append([]gqlCall(nil), calls...)
	}
}

func TestTeamGetDropsDuplicateLookup(t *testing.T) {
	teamJSON := `{"id":"` + testTeamUUID + `","key":"ENG","name":"Engineering","description":"Core","private":false,"timezone":"UTC","issueCount":12,"cyclesEnabled":true,"triageEnabled":true,"createdAt":"2026-01-01T00:00:00Z","activeCycle":{"id":"c1","number":7,"name":"Sprint 7"},"parent":{"id":"t0","key":"ROOT","name":"Root"}}`
	handler := func(c gqlCall) (string, string) {
		switch {
		case strings.Contains(c.Query, "teams("):
			return `{"teams":` + gqlPage(teamJSON) + `}`, ""
		case strings.Contains(c.Query, "team(id:"):
			return `{"team":` + teamJSON + `}`, ""
		default:
			t.Errorf("unexpected query: %s", c.Query)
			return "", `{"data":null,"errors":[{"message":"unexpected"}]}`
		}
	}

	t.Run("key", func(t *testing.T) {
		srv, calls := newRecordingHandler(t, handler)
		stdout, stderr, err := runCLI(t, srv.URL, t.TempDir(), "team", "get", "ENG", "-o", "json")
		if err != nil {
			t.Fatalf("err=%v stderr=%s", err, stderr)
		}
		got := calls()
		if len(got) != 1 || !strings.Contains(got[0].Query, "teams(") {
			t.Fatalf("expected 1 teams query, got %d: %+v", len(got), got)
		}
		var team map[string]any
		if err := json.Unmarshal([]byte(stdout), &team); err != nil {
			t.Fatalf("invalid json: %v (%q)", err, stdout)
		}
		if team["id"] != testTeamUUID || team["description"] != "Core" || team["timezone"] != "UTC" || team["activeCycle"] == nil || team["parent"] == nil {
			t.Fatalf("missing fields in team json: %s", stdout)
		}
	})

	t.Run("uuid", func(t *testing.T) {
		srv, calls := newRecordingHandler(t, handler)
		_, stderr, err := runCLI(t, srv.URL, t.TempDir(), "team", "get", testTeamUUID, "-o", "json")
		if err != nil {
			t.Fatalf("err=%v stderr=%s", err, stderr)
		}
		got := calls()
		if len(got) != 1 || !strings.Contains(got[0].Query, "team(id:") {
			t.Fatalf("expected 1 team(id) query, got %d: %+v", len(got), got)
		}
	})
}

func TestUserGetReusesLookupRecord(t *testing.T) {
	meJSON := `{"id":"` + testUserUUID + `","name":"Me User","displayName":"me","email":"me@acme.com","active":true,"admin":true,"guest":false,"isMe":true,"timezone":"UTC","title":"Engineer","url":"https://linear.app/acme/profiles/me","createdAt":"2026-01-01T00:00:00Z","lastSeen":"2026-12-25T00:00:00Z"}`
	aliceJSON := `{"id":"u-alice","name":"Alice Smith","displayName":"alice","email":"alice@acme.com","active":true,"admin":false,"guest":false,"isMe":false,"timezone":"PST","title":"Staff","url":"https://linear.app/acme/profiles/alice","createdAt":"2026-01-02T00:00:00Z","lastSeen":"2026-12-24T00:00:00Z"}`
	handler := func(c gqlCall) (string, string) {
		switch {
		case strings.Contains(c.Query, "viewer"):
			return `{"viewer":` + meJSON + `}`, ""
		case strings.Contains(c.Query, "users("):
			f, _ := json.Marshal(c.Variables["filter"])
			if strings.Contains(string(f), "containsIgnoreCase") || strings.Contains(string(f), "alice@acme.com") {
				return `{"users":` + gqlPage(aliceJSON) + `}`, ""
			}
			return `{"users":` + gqlPage("") + `}`, ""
		case strings.Contains(c.Query, "user(id:"):
			return `{"user":` + aliceJSON + `}`, ""
		default:
			t.Errorf("unexpected query: %s", c.Query)
			return "", `{"data":null,"errors":[{"message":"unexpected"}]}`
		}
	}

	for _, tc := range []struct {
		name      string
		arg       string
		wantCalls int
		wantSub   []string
		wantTitle string
	}{
		{"me", "@me", 1, []string{"viewer"}, "Engineer"},
		{"email", "alice@acme.com", 1, []string{"users("}, "Staff"},
		{"fallback", "ali", 2, []string{"users(", "users("}, "Staff"},
		{"uuid", testUserUUID, 1, []string{"user(id:"}, "Staff"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, calls := newRecordingHandler(t, handler)
			stdout, stderr, err := runCLI(t, srv.URL, t.TempDir(), "user", "get", tc.arg, "-o", "json")
			if err != nil {
				t.Fatalf("err=%v stderr=%s", err, stderr)
			}
			got := calls()
			if len(got) != tc.wantCalls {
				t.Fatalf("expected %d calls, got %d: %+v", tc.wantCalls, len(got), got)
			}
			for i, sub := range tc.wantSub {
				if !strings.Contains(got[i].Query, sub) {
					t.Fatalf("call %d = %q; want substring %q", i, got[i].Query, sub)
				}
			}
			var u map[string]any
			if err := json.Unmarshal([]byte(stdout), &u); err != nil {
				t.Fatalf("invalid json: %v (%q)", err, stdout)
			}
			if u["title"] != tc.wantTitle || u["timezone"] == nil || u["url"] == nil || u["lastSeen"] == nil {
				t.Fatalf("missing fields in user json: %s", stdout)
			}
		})
	}

	t.Run("none", func(t *testing.T) {
		srv, calls := newRecordingHandler(t, handler)
		_, stderr, err := runCLI(t, srv.URL, t.TempDir(), "user", "get", "none", "-o", "json")
		if err == nil || !strings.Contains(stderr, "name a user") {
			t.Fatalf("expected 'name a user' error, got err=%v stderr=%q", err, stderr)
		}
		if got := calls(); len(got) != 0 {
			t.Fatalf("expected 0 calls, got %d", len(got))
		}
	})
}

func TestProjectGetSkipsDuplicateDetailFetch(t *testing.T) {
	briefJSON := `{"id":"` + testProjectUUID + `","name":"API v2","slugId":"` + testProjectSlug + `","url":"` + testProjectURL + `","state":"planned","teams":{"nodes":[]}}`
	detailJSON := `{"id":"` + testProjectUUID + `","name":"API v2","slugId":"` + testProjectSlug + `","url":"` + testProjectURL + `","state":"planned","content":"Full brief","teams":{"nodes":[]},"members":{"nodes":[{"id":"u1","name":"Alice","displayName":"alice","email":"alice@acme.com"}]},"projectMilestones":{"nodes":[{"id":"m1","name":"Beta"}]}}`
	handler := func(c gqlCall) (string, string) {
		switch {
		case strings.Contains(c.Query, "project(id:"):
			return `{"project":` + detailJSON + `}`, ""
		case strings.Contains(c.Query, "projects("):
			return `{"projects":` + gqlPage(briefJSON) + `}`, ""
		default:
			t.Errorf("unexpected query: %s", c.Query)
			return "", `{"data":null,"errors":[{"message":"unexpected"}]}`
		}
	}

	for _, tc := range []struct {
		name   string
		arg    string
		wantID string
	}{
		{"uuid", testProjectUUID, testProjectUUID},
		{"slug", testProjectSlug, testProjectSlug},
		{"url", testProjectURL, testProjectSlug},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, calls := newRecordingHandler(t, handler)
			stdout, stderr, err := runCLI(t, srv.URL, t.TempDir(), "project", "get", tc.arg, "-o", "json")
			if err != nil {
				t.Fatalf("err=%v stderr=%s", err, stderr)
			}
			got := calls()
			if len(got) != 1 || !strings.Contains(got[0].Query, "project(id:") || got[0].Variables["id"] != tc.wantID {
				t.Fatalf("expected 1 project(id=%s) query, got %+v", tc.wantID, got)
			}
			var p map[string]any
			if err := json.Unmarshal([]byte(stdout), &p); err != nil {
				t.Fatalf("invalid json: %v (%q)", err, stdout)
			}
			if p["content"] != "Full brief" || p["members"] == nil || p["projectMilestones"] == nil {
				t.Fatalf("missing detail fields in project json: %s", stdout)
			}
		})
	}

	t.Run("name-still-fetches-detail", func(t *testing.T) {
		srv, calls := newRecordingHandler(t, handler)
		stdout, stderr, err := runCLI(t, srv.URL, t.TempDir(), "project", "get", "API v2", "-o", "json")
		if err != nil {
			t.Fatalf("err=%v stderr=%s", err, stderr)
		}
		got := calls()
		if len(got) != 2 || !strings.Contains(got[0].Query, "projects(") || !strings.Contains(got[1].Query, "project(id:") {
			t.Fatalf("expected projects() then project(id), got %+v", got)
		}
		var p map[string]any
		if err := json.Unmarshal([]byte(stdout), &p); err != nil || p["content"] != "Full brief" || p["members"] == nil || p["projectMilestones"] == nil {
			t.Fatalf("expected detail fields after name lookup, got err=%v out=%s", err, stdout)
		}
	})
}

func TestProjectCommandsSkipPreflightForDirectRefs(t *testing.T) {
	detailJSON := `{"id":"` + testProjectUUID + `","name":"API v2","slugId":"` + testProjectSlug + `","url":"` + testProjectURL + `","state":"planned","teams":{"nodes":[]}}`
	handler := func(c gqlCall) (string, string) {
		switch {
		case strings.Contains(c.Query, "projectUpdate("):
			return `{"projectUpdate":{"success":true,"project":` + detailJSON + `}}`, ""
		case strings.Contains(c.Query, "projectDelete("):
			return `{"projectDelete":{"success":true}}`, ""
		case strings.Contains(c.Query, "project(id: $id) { projectMilestones("):
			return `{"project":{"projectMilestones":` + gqlPage(`{"id":"m1","name":"Beta"}`) + `}}`, ""
		case strings.Contains(c.Query, "project(id: $id) { projectUpdates("):
			return `{"project":{"projectUpdates":` + gqlPage(`{"id":"pu1","body":"On track","health":"onTrack"}`) + `}}`, ""
		case strings.Contains(c.Query, "project(id: $id) { issues("):
			return `{"project":{"issues":` + gqlPage("") + `}}`, ""
		case strings.Contains(c.Query, "project(id:"):
			return `{"project":` + detailJSON + `}`, ""
		default:
			t.Errorf("unexpected query: %s", c.Query)
			return "", `{"data":null,"errors":[{"message":"unexpected"}]}`
		}
	}

	for _, refCase := range []struct {
		name   string
		arg    string
		wantID string
	}{
		{"uuid", testProjectUUID, testProjectUUID},
		{"slug", testProjectSlug, testProjectSlug},
		{"url", testProjectURL, testProjectSlug},
	} {
		for _, cmdCase := range []struct {
			name    string
			args    []string
			wantSub string
		}{
			{"update", []string{"project", "update", refCase.arg, "--name", "Renamed", "-o", "json"}, "projectUpdate("},
			{"issues", []string{"project", "issues", refCase.arg, "-o", "json"}, "issues("},
			{"milestone-list", []string{"milestone", "list", "-p", refCase.arg, "-o", "json"}, "projectMilestones("},
			{"project-update-list", []string{"project-update", "list", refCase.arg, "-o", "json"}, "projectUpdates("},
		} {
			t.Run(cmdCase.name+"/"+refCase.name, func(t *testing.T) {
				srv, calls := newRecordingHandler(t, handler)
				_, stderr, err := runCLI(t, srv.URL, t.TempDir(), cmdCase.args...)
				if err != nil {
					t.Fatalf("err=%v stderr=%s", err, stderr)
				}
				got := calls()
				if len(got) != 1 || !strings.Contains(got[0].Query, cmdCase.wantSub) || got[0].Variables["id"] != refCase.wantID {
					t.Fatalf("expected 1 %s call with id=%s, got %+v", cmdCase.wantSub, refCase.wantID, got)
				}
			})
		}
	}

	t.Run("update-no-flags-zero-calls", func(t *testing.T) {
		srv, calls := newRecordingHandler(t, handler)
		_, stderr, err := runCLI(t, srv.URL, t.TempDir(), "project", "update", testProjectUUID, "-o", "json")
		if err == nil || !strings.Contains(stderr, "nothing to change") {
			t.Fatalf("expected 'nothing to change', got err=%v stderr=%q", err, stderr)
		}
		if got := calls(); len(got) != 0 {
			t.Fatalf("expected 0 calls, got %d", len(got))
		}
	})

	t.Run("delete-uuid-skips-preflight", func(t *testing.T) {
		srv, calls := newRecordingHandler(t, handler)
		_, stderr, err := runCLI(t, srv.URL, t.TempDir(), "project", "delete", testProjectUUID, "--yes", "-o", "json")
		if err != nil {
			t.Fatalf("err=%v stderr=%s", err, stderr)
		}
		got := calls()
		if len(got) != 1 || !strings.Contains(got[0].Query, "projectDelete(") || got[0].Variables["id"] != testProjectUUID {
			t.Fatalf("expected 1 projectDelete call, got %+v", got)
		}
	})

	t.Run("delete-slug-still-resolves-first", func(t *testing.T) {
		srv, calls := newRecordingHandler(t, handler)
		_, stderr, err := runCLI(t, srv.URL, t.TempDir(), "project", "delete", testProjectSlug, "--yes", "-o", "json")
		if err != nil {
			t.Fatalf("err=%v stderr=%s", err, stderr)
		}
		got := calls()
		if len(got) != 2 || !strings.Contains(got[0].Query, "project(id:") || !strings.Contains(got[1].Query, "projectDelete(") || got[1].Variables["id"] != testProjectUUID {
			t.Fatalf("expected project(id) then projectDelete(%s), got %+v", testProjectUUID, got)
		}
	})
}

func TestProjectCommandsPreserveNotFoundErrors(t *testing.T) {
	missingProjectResp := `{"data":null,"errors":[{"message":"Entity not found","extensions":{"code":"INVALID_INPUT","userPresentableMessage":"Could not find referenced Project."}}]}`
	missingUserResp := `{"data":null,"errors":[{"message":"Entity not found","extensions":{"code":"INVALID_INPUT","userPresentableMessage":"Could not find referenced User."}}]}`
	handler := func(c gqlCall) (string, string) {
		if strings.Contains(c.Query, "projectUpdate(") {
			in, _ := c.Variables["input"].(map[string]any)
			if in["leadId"] != nil {
				return "", missingUserResp
			}
		}
		return "", missingProjectResp
	}

	for _, tc := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"delete-uuid", []string{"project", "delete", testProjectUUID, "--yes", "-o", "json"}, "project " + testProjectUUID + " not found"},
		{"update-missing-project", []string{"project", "update", testProjectUUID, "--name", "X", "-o", "json"}, "Could not find referenced Project."},
		{"update-missing-lead", []string{"project", "update", testProjectUUID, "--lead", testUserUUID, "-o", "json"}, "Could not find referenced User."},
		{"issues-missing-slug", []string{"project", "issues", testProjectSlug, "-o", "json"}, "project " + testProjectSlug + " not found"},
		{"milestone-list-missing-slug", []string{"milestone", "list", "-p", testProjectSlug, "-o", "json"}, "project " + testProjectSlug + " not found"},
		{"project-update-list-missing-slug", []string{"project-update", "list", testProjectSlug, "-o", "json"}, "project " + testProjectSlug + " not found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, calls := newRecordingHandler(t, handler)
			_, stderr, err := runCLI(t, srv.URL, t.TempDir(), tc.args...)
			if err == nil {
				t.Fatalf("expected error, got nil (stderr=%q)", stderr)
			}
			var e struct {
				Error string `json:"error"`
			}
			if jerr := json.Unmarshal([]byte(stderr), &e); jerr != nil || !strings.Contains(e.Error, tc.wantErr) {
				t.Fatalf("expected error containing %q, got stderr=%q", tc.wantErr, stderr)
			}
			if got := calls(); len(got) != 1 {
				t.Fatalf("expected 1 GraphQL call, got %d", len(got))
			}
		})
	}
}
