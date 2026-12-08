package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

var testBinary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "linear-e2e")
	if err != nil {
		panic(err)
	}
	testBinary = filepath.Join(dir, "linear")
	build := exec.Command("go", "build", "-o", testBinary, "..")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type gqlCall struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

type mockLinear struct {
	mu        sync.Mutex
	calls     []gqlCall
	duplicate bool
}

func (m *mockLinear) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "lin_api_test" {
			w.WriteHeader(400)
			w.Write([]byte(`{"errors":[{"message":"Authentication required, not authenticated","extensions":{"code":"AUTHENTICATION_ERROR"}}]}`))
			return
		}
		var c gqlCall
		_ = json.NewDecoder(r.Body).Decode(&c)
		m.mu.Lock()
		m.calls = append(m.calls, c)
		dup := m.duplicate
		m.mu.Unlock()
		q := c.Query
		issue := `{"id":"i1","identifier":"ENG-42","title":"Fix login","priority":2,"priorityLabel":"High","url":"https://linear.app/acme/issue/ENG-42","createdAt":"2026-12-01T00:00:00Z","updatedAt":"2026-12-01T00:00:00Z","state":{"id":"s-prog","name":"In Progress","type":"started"},"team":{"id":"t1","key":"ENG","name":"Engineering"},"labels":{"nodes":[]}}`
		page := func(nodes string) string {
			return `{"nodes":[` + nodes + `],"pageInfo":{"hasNextPage":false,"endCursor":null}}`
		}
		var data string
		switch {
		case strings.Contains(q, "teams("):
			data = `{"teams":` + page(`{"id":"t1","key":"ENG","name":"Engineering"}`) + `}`
		case strings.Contains(q, "viewer"):
			data = `{"viewer":{"id":"u-me","name":"Me","displayName":"me","email":"me@acme.com","active":true}}`
		case strings.Contains(q, "workflowStates("):
			data = `{"workflowStates":` + page(`{"id":"s-todo","name":"Todo","type":"unstarted","position":0},{"id":"s-review","name":"In Review","type":"started","position":2},{"id":"s-prog","name":"In Progress","type":"started","position":1}`) + `}`
		case strings.Contains(q, "issueLabels("):
			data = `{"issueLabels":` + page(`{"id":"l-ws","name":"Bug"},{"id":"l-team","name":"bug","team":{"id":"t1","key":"ENG","name":"Engineering"}},{"id":"l-other","name":"bug","team":{"id":"t9","key":"OPS","name":"Ops"}}`) + `}`
		case strings.Contains(q, "issueCreate("):
			data = `{"issueCreate":{"success":true,"issue":` + issue + `}}`
		case strings.Contains(q, "issueUpdate("):
			data = `{"issueUpdate":{"success":true,"issue":` + issue + `}}`
		case strings.Contains(q, "issues("):
			if dup {
				data = `{"issues":` + page(issue) + `}`
			} else {
				data = `{"issues":` + page("") + `}`
			}
		case strings.Contains(q, "issue(id"):
			data = `{"issue":` + issue + `}`
		default:
			data = `null`
			w.Write([]byte(`{"data":null,"errors":[{"message":"Entity not found","extensions":{"code":"INVALID_INPUT","userPresentableMessage":"Could not find referenced Issue."}}]}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":` + data + `}`))
	}
}

func (m *mockLinear) find(substr string) []gqlCall {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []gqlCall
	for _, c := range m.calls {
		if strings.Contains(c.Query, substr) {
			out = append(out, c)
		}
	}
	return out
}

func runCLI(t *testing.T, srvURL, dir string, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.Command(testBinary, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"LINEAR_API_URL="+srvURL, "LINEAR_API_KEY=lin_api_test",
		"XDG_CONFIG_HOME="+t.TempDir(), "LINEAR_NO_UPDATE_NOTIFIER=1",
		"LINEAR_TEAM=", "LINEAR_READ_ONLY=", "LINEAR_PROFILE=",
	)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

func newMock(t *testing.T) (*mockLinear, string) {
	m := &mockLinear{}
	srv := httptest.NewServer(m.handler(t))
	t.Cleanup(srv.Close)
	return m, srv.URL
}

func TestIssueCreateResolvesNames(t *testing.T) {
	m, url := newMock(t)
	out, stderr, err := runCLI(t, url, t.TempDir(), "issue", "create", "-t", "Fix login", "--team", "eng", "--label", "bug",
		"-a", "@me", "--state", "started", "--priority", "high", "-d", "Steps", "-o", "json")
	if err != nil {
		t.Fatalf("err=%v stderr=%s", err, stderr)
	}
	creates := m.find("issueCreate(")
	if len(creates) != 1 {
		t.Fatalf("issueCreate calls = %d", len(creates))
	}
	in := creates[0].Variables["input"].(map[string]any)
	want := map[string]any{"teamId": "t1", "assigneeId": "u-me", "stateId": "s-prog", "priority": float64(2), "title": "Fix login", "description": "Steps"}
	for k, v := range want {
		if in[k] != v {
			t.Errorf("input[%s] = %v; want %v", k, in[k], v)
		}
	}
	if labels, _ := in["labelIds"].([]any); len(labels) != 1 || labels[0] != "l-team" {
		t.Errorf("labelIds = %v; want the team's own label l-team", in["labelIds"])
	}
	var issue map[string]any
	if err := json.Unmarshal([]byte(out), &issue); err != nil || issue["identifier"] != "ENG-42" {
		t.Fatalf("stdout is not the created issue: %q", out)
	}
	if !strings.Contains(stderr, "Created ENG-42") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestIssueCreateReturnsRecentDuplicate(t *testing.T) {
	m, url := newMock(t)
	m.mu.Lock()
	m.duplicate = true
	m.mu.Unlock()
	_, stderr, err := runCLI(t, url, t.TempDir(), "issue", "create", "-t", "Fix login", "--team", "ENG")
	if err != nil {
		t.Fatalf("err=%v %s", err, stderr)
	}
	if n := len(m.find("issueCreate(")); n != 0 {
		t.Fatalf("created %d issues despite a recent duplicate", n)
	}
	if !strings.Contains(stderr, "allow-duplicate") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestReadOnlyBlocksWritesBeforeAnyRequest(t *testing.T) {
	m, url := newMock(t)
	for _, args := range [][]string{
		{"--read-only", "issue", "create", "-t", "x", "--team", "ENG"},
		{"--read-only", "issue", "start", "ENG-1"},
		{"--read-only", "api", "mutation { issueArchive(id: \"ENG-1\") { success } }"},
	} {
		_, stderr, err := runCLI(t, url, t.TempDir(), args...)
		if err == nil || !strings.Contains(stderr, "read-only") {
			t.Errorf("%v: err=%v stderr=%q", args, err, stderr)
		}
	}
	if n := len(m.find("mutation")); n != 0 {
		t.Fatalf("%d mutations reached the API in read-only mode", n)
	}
	if _, stderr, err := runCLI(t, url, t.TempDir(), "--read-only", "api", "query { viewer { id } }"); err != nil {
		t.Fatalf("read-only should allow queries: %v %s", err, stderr)
	}
}

func TestIssueListDefaultsToOpenIssuesInTeam(t *testing.T) {
	m, url := newMock(t)
	if _, stderr, err := runCLI(t, url, t.TempDir(), "issue", "list", "--team", "ENG", "-o", "json"); err != nil {
		t.Fatalf("%v %s", err, stderr)
	}
	calls := m.find("issues(")
	if len(calls) != 1 {
		t.Fatalf("issues calls = %d", len(calls))
	}
	f, _ := json.Marshal(calls[0].Variables["filter"])
	for _, want := range []string{`"team":{"id":{"eq":"t1"}}`, `"nin":["completed","canceled"]`} {
		if !strings.Contains(string(f), want) {
			t.Errorf("filter %s lacks %s", f, want)
		}
	}
}

func TestIssueFromGitBranch(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "eng-42-fix-login"}, {"-c", "user.email=a@b", "-c", "user.name=a", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "x"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	m, url := newMock(t)
	_, stderr, err := runCLI(t, url, dir, "issue", "get", "-o", "json")
	if err != nil {
		t.Fatalf("%v %s", err, stderr)
	}
	calls := m.find("issue(id")
	if len(calls) == 0 || calls[0].Variables["id"] != "ENG-42" {
		t.Fatalf("issue lookup = %+v", calls)
	}
}

func TestAPIErrorsAreReadableAndJSONUnderOutputJSON(t *testing.T) {
	_, url := newMock(t)
	_, stderr, err := runCLI(t, url, t.TempDir(), "comment", "get", "nope", "-o", "json")
	if err == nil {
		t.Fatal("expected failure")
	}
	var e struct {
		Error string `json:"error"`
	}
	if jerr := json.Unmarshal([]byte(stderr), &e); jerr != nil || !strings.Contains(e.Error, "not found") {
		t.Fatalf("stderr = %q", stderr)
	}

	cmd := exec.Command(testBinary, "whoami")
	cmd.Env = append(os.Environ(), "LINEAR_API_URL="+url, "LINEAR_API_KEY=wrong", "XDG_CONFIG_HOME="+t.TempDir())
	out, _ := cmd.CombinedOutput()
	if !strings.Contains(string(out), "Authentication required") || !strings.Contains(string(out), "linear auth login") {
		t.Fatalf("auth error = %q", out)
	}
}

func TestNotLoggedInExplainsHowToLogIn(t *testing.T) {
	cmd := exec.Command(testBinary, "issue", "mine")
	cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+t.TempDir(), "LINEAR_API_KEY=", "LINEAR_ACCESS_TOKEN=")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "linear auth login") {
		t.Fatalf("err=%v out=%q", err, out)
	}
}
