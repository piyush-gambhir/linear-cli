package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// accounts maps an API key to the workspace and user it logs in as.
var accounts = map[string]struct{ org, urlKey, user, email, team string }{
	"lin_api_acme_jane": {"Acme Inc", "acme", "jane", "jane@acme.com", "ENG"},
	"lin_api_acme_bob":  {"Acme Inc", "acme", "bob", "bob@acme.com", "ENG"},
	"lin_api_side":      {"Side Project", "side", "jane", "jane@side.dev", "SIDE"},
	"lin_api_revoked":   {"Gone Co", "gone", "x", "x@gone.co", "GO"},
}

func multiWorkspaceServer(t *testing.T) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Authorization")
		a, ok := accounts[key]
		if !ok || key == "lin_api_revoked" {
			w.WriteHeader(400)
			w.Write([]byte(`{"errors":[{"message":"Authentication required, not authenticated","extensions":{"code":"AUTHENTICATION_ERROR"}}]}`))
			return
		}
		var c gqlCall
		_ = json.NewDecoder(r.Body).Decode(&c)
		var data string
		switch {
		case strings.Contains(c.Query, "teams("):
			data = `{"teams":{"nodes":[{"id":"t-` + a.team + `","key":"` + a.team + `","name":"` + a.team + `"}],"pageInfo":{"hasNextPage":false}}}`
		case strings.Contains(c.Query, "organization"):
			data = `{"organization":{"id":"o-` + a.urlKey + `","name":"` + a.org + `","urlKey":"` + a.urlKey + `"}}`
		case strings.Contains(c.Query, "viewer"):
			data = `{"viewer":{"id":"u-` + a.user + `","name":"` + a.user + `","displayName":"` + a.user + `","email":"` + a.email + `","active":true}}`
		default:
			data = `null`
		}
		w.Write([]byte(`{"data":` + data + `}`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

type profileEnv struct {
	t       *testing.T
	url     string
	cfgHome string
}

func newProfileEnv(t *testing.T) *profileEnv {
	return &profileEnv{t: t, url: multiWorkspaceServer(t), cfgHome: t.TempDir()}
}

// run executes the CLI with only this test's config; extra entries in env override.
func (e *profileEnv) run(env []string, args ...string) (string, string, error) {
	e.t.Helper()
	cmd := exec.Command(testBinary, args...)
	cmd.Env = append(os.Environ(), "LINEAR_API_URL="+e.url, "XDG_CONFIG_HOME="+e.cfgHome,
		"LINEAR_NO_UPDATE_NOTIFIER=1", "LINEAR_API_KEY=", "LINEAR_ACCESS_TOKEN=", "LINEAR_PROFILE=", "LINEAR_TEAM=")
	cmd.Env = append(cmd.Env, env...)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

func (e *profileEnv) ok(args ...string) string {
	e.t.Helper()
	out, stderr, err := e.run(nil, args...)
	if err != nil {
		e.t.Fatalf("linear %s: %v\n%s", strings.Join(args, " "), err, stderr)
	}
	return out
}

func (e *profileEnv) login(key string, extra ...string) map[string]any {
	e.t.Helper()
	var res map[string]any
	out := e.ok(append([]string{"auth", "login", "--api-key", key, "-o", "json"}, extra...)...)
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		e.t.Fatalf("login output %q: %v", out, err)
	}
	return res
}

func (e *profileEnv) profiles() map[string]bool {
	e.t.Helper()
	var list []profileSummary
	if err := json.Unmarshal([]byte(e.ok("auth", "list", "-o", "json")), &list); err != nil {
		e.t.Fatal(err)
	}
	m := map[string]bool{}
	for _, p := range list {
		m[p.Name] = p.Current
	}
	return m
}

func (e *profileEnv) whoami(args ...string) string {
	e.t.Helper()
	var u struct{ Email string }
	if err := json.Unmarshal([]byte(e.ok(append(args, "whoami", "-o", "json")...)), &u); err != nil {
		e.t.Fatal(err)
	}
	return u.Email
}

func TestProfilesOnePerWorkspaceAndSwitching(t *testing.T) {
	e := newProfileEnv(t)
	if r := e.login("lin_api_acme_jane"); r["profile"] != "acme" || r["team"] != "ENG" {
		t.Fatalf("first login = %v", r)
	}
	if r := e.login("lin_api_side"); r["profile"] != "side" {
		t.Fatalf("second login = %v", r)
	}
	if got := e.profiles(); len(got) != 2 || !got["side"] || got["acme"] {
		t.Fatalf("profiles = %v; want acme and side, side current", got)
	}
	if got := e.whoami(); got != "jane@side.dev" {
		t.Fatalf("current login is %s", got)
	}
	if got := e.whoami("--profile", "acme"); got != "jane@acme.com" {
		t.Fatalf("--profile acme is %s", got)
	}
	out, stderr, err := e.run([]string{"LINEAR_PROFILE=acme"}, "whoami", "-o", "json")
	if err != nil || !strings.Contains(out, "jane@acme.com") {
		t.Fatalf("LINEAR_PROFILE=acme: %v %s %s", err, out, stderr)
	}

	// use: by profile name, by workspace name, and helpful when unknown
	e.ok("auth", "use", "Acme Inc")
	if got := e.whoami(); got != "jane@acme.com" {
		t.Fatalf("after 'auth use \"Acme Inc\"' current is %s", got)
	}
	if _, stderr, err := e.run(nil, "auth", "use", "nope"); err == nil || !strings.Contains(stderr, "acme, side") {
		t.Fatalf("unknown profile: err=%v stderr=%q", err, stderr)
	}

	// status --all checks every login
	var checks []profileCheck
	if err := json.Unmarshal([]byte(e.ok("auth", "status", "--all", "-o", "json")), &checks); err != nil {
		t.Fatal(err)
	}
	if len(checks) != 2 || !checks[0].OK || !checks[1].OK || checks[0].Workspace != "Acme Inc" || checks[1].Workspace != "Side Project" {
		t.Fatalf("status --all = %+v", checks)
	}
}

func TestProfileNamingSameWorkspaceDifferentAccounts(t *testing.T) {
	e := newProfileEnv(t)
	e.login("lin_api_acme_jane")
	if r := e.login("lin_api_acme_bob"); r["profile"] != "acme-bob" {
		t.Fatalf("second account in the same workspace got profile %v; want acme-bob (not overwriting jane)", r["profile"])
	}
	if got := e.profiles(); len(got) != 2 {
		t.Fatalf("profiles = %v", got)
	}
	// logging in again as jane reuses her profile rather than adding another
	if r := e.login("lin_api_acme_jane"); r["profile"] != "acme" {
		t.Fatalf("re-login got %v", r["profile"])
	}
	if got := e.profiles(); len(got) != 2 {
		t.Fatalf("re-login added a profile: %v", got)
	}
}

func TestProfileRenameSurvivesRelogin(t *testing.T) {
	e := newProfileEnv(t)
	e.login("lin_api_acme_jane", "--default-team", "ENG")
	e.ok("auth", "rename", "acme", "work")
	if got := e.profiles(); !got["work"] || len(got) != 1 {
		t.Fatalf("after rename: %v (want work, current)", got)
	}
	if r := e.login("lin_api_acme_jane"); r["profile"] != "work" {
		t.Fatalf("re-login after rename went to %v; want the renamed profile", r["profile"])
	}
	e.login("lin_api_side")
	if _, stderr, err := e.run(nil, "auth", "rename", "work", "side"); err == nil || !strings.Contains(stderr, "already exists") {
		t.Fatalf("rename onto an existing name: err=%v %q", err, stderr)
	}
	if _, stderr, err := e.run(nil, "auth", "rename", "work", "has space"); err == nil || !strings.Contains(stderr, "invalid") {
		t.Fatalf("rename to invalid name: err=%v %q", err, stderr)
	}
}

func TestProfileLogoutSwitchesCurrentAndAll(t *testing.T) {
	e := newProfileEnv(t)
	e.login("lin_api_acme_jane")
	e.login("lin_api_side") // current
	_, stderr, err := e.run(nil, "auth", "logout")
	if err != nil || !strings.Contains(stderr, `Current profile is now "acme"`) {
		t.Fatalf("logout of current: %v %q", err, stderr)
	}
	if got := e.profiles(); len(got) != 1 || !got["acme"] {
		t.Fatalf("after logout: %v", got)
	}
	e.login("lin_api_side")
	if _, _, err := e.run([]string{"LINEAR_NO_INPUT=1"}, "auth", "logout", "--all"); err == nil {
		t.Fatal("logout --all without --yes and no terminal should refuse")
	}
	e.ok("auth", "logout", "--all", "--yes")
	if got := e.profiles(); len(got) != 0 {
		t.Fatalf("after logout --all: %v", got)
	}
}

func TestProfileStatusAllReportsBrokenLogin(t *testing.T) {
	e := newProfileEnv(t)
	e.login("lin_api_side")
	// a login whose key was deleted in Linear
	e.ok("auth", "login", "--api-key", "lin_api_acme_jane", "--name", "old")
	cfg, err := os.ReadFile(e.cfgHome + "/linear-cli/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.cfgHome+"/linear-cli/config.yaml", []byte(strings.Replace(string(cfg), "lin_api_acme_jane", "lin_api_revoked", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, err := e.run(nil, "auth", "status", "--all", "-o", "json")
	if err == nil {
		t.Fatal("status --all should fail when a login is broken")
	}
	var checks []profileCheck
	if jerr := json.Unmarshal([]byte(out), &checks); jerr != nil {
		t.Fatalf("stdout %q: %v", out, jerr)
	}
	byName := map[string]profileCheck{}
	for _, c := range checks {
		byName[c.Name] = c
	}
	if byName["old"].OK || !strings.Contains(byName["old"].Error, "Authentication") || !byName["side"].OK {
		t.Fatalf("checks = %+v", checks)
	}
}
