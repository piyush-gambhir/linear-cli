package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeGH installs a gh stub that logs each call and answers `issue list` with
// listJSON; it returns the log path.
func fakeGH(t *testing.T, listJSON string) (binDir, logPath string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell stub")
	}
	binDir = t.TempDir()
	logPath = filepath.Join(binDir, "calls.log")
	script := `#!/bin/sh
echo "ARGS: $*" >> "` + logPath + `"
case "$1 $2" in
  "issue list") printf '%s' '` + listJSON + `' ;;
  "issue create") cat >> "` + logPath + `"; echo "https://github.com/piyush-gambhir/linear-cli/issues/42" ;;
  "issue comment") cat >> "` + logPath + `" ;;
esac
`
	if err := os.WriteFile(filepath.Join(binDir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return binDir, logPath
}

func runReport(t *testing.T, binDir, cfgHome string, args ...string) (string, string, error) {
	t.Helper()
	_, apiURL := newMock(t) // answers unknown issues with "not found" at once
	cmd := exec.Command(testBinary, args...)
	cmd.Env = append(os.Environ(), "PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"XDG_CONFIG_HOME="+cfgHome, "LINEAR_NO_UPDATE_NOTIFIER=1", "LINEAR_API_KEY=lin_api_test", "LINEAR_API_URL="+apiURL)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

func TestReportBugFilesScrubbedIssueWithLastFailure(t *testing.T) {
	bin, log := fakeGH(t, `[]`)
	cfg := t.TempDir()
	// a failing command with private values
	_, _, _ = runReport(t, bin, cfg, "issue", "get", "ACME-77", "--comments", "3")
	out, stderr, err := runReport(t, bin, cfg, "report-bug", "-t", "issue get fails for bob@acme.com", "-d", "while checking ACME-77", "-o", "json")
	if err != nil {
		t.Fatalf("%v %s", err, stderr)
	}
	var res struct{ Action, URL string }
	if jerr := json.Unmarshal([]byte(out), &res); jerr != nil || res.Action != "created" || !strings.HasSuffix(res.URL, "/issues/42") {
		t.Fatalf("result = %q (%v)", out, jerr)
	}
	calls, _ := os.ReadFile(log)
	c := string(calls)
	for _, want := range []string{"issue create -R piyush-gambhir/linear-cli --title [linear] issue get fails for <email>",
		"--label agent-report", "linear issue get <value> --comments <value>", "### Error"} {
		if !strings.Contains(c, want) {
			t.Errorf("gh calls lack %q:\n%s", want, c)
		}
	}
	for _, leak := range []string{"ACME-77", "bob@", "lin_api_test"} {
		if strings.Contains(c, leak) {
			t.Errorf("report leaked %q:\n%s", leak, c)
		}
	}
}

func TestReportBugCommentsOnDuplicateAndDryRunFilesNothing(t *testing.T) {
	bin, log := fakeGH(t, `[{"number":7,"title":"[linear] crash on list","url":"https://github.com/piyush-gambhir/linear-cli/issues/7"}]`)
	cfg := t.TempDir()
	if out, stderr, err := runReport(t, bin, cfg, "report-bug", "-t", "crash on list", "--dry-run"); err != nil || !strings.Contains(out, "Title: [linear] crash on list") {
		t.Fatalf("dry run: %v %q %q", err, out, stderr)
	}
	if calls, _ := os.ReadFile(log); len(calls) != 0 {
		t.Fatalf("dry run called gh: %s", calls)
	}
	out, stderr, err := runReport(t, bin, cfg, "report-bug", "-t", "crash on list", "-o", "json")
	if err != nil || !strings.Contains(out, `"commented"`) || !strings.Contains(out, "/issues/7") {
		t.Fatalf("duplicate: %v %q %q", err, out, stderr)
	}
	if calls, _ := os.ReadFile(log); !strings.Contains(string(calls), "ARGS: issue comment 7") || strings.Contains(string(calls), "issue create") {
		t.Fatalf("expected a comment on #7, got:\n%s", calls)
	}
}

func TestReportBugWithoutGHPrintsLink(t *testing.T) {
	cfg := t.TempDir()
	empty := t.TempDir() // no gh on PATH
	cmd := exec.Command(testBinary, "report-bug", "-t", "something broke")
	cmd.Env = append(os.Environ(), "PATH="+empty, "XDG_CONFIG_HOME="+cfg, "LINEAR_NO_UPDATE_NOTIFIER=1")
	out, err := cmd.Output()
	if err != nil || !strings.HasPrefix(string(out), "https://github.com/piyush-gambhir/linear-cli/issues/new?") {
		t.Fatalf("%v %q", err, out)
	}
}

func TestReportBugOffSwitch(t *testing.T) {
	bin, log := fakeGH(t, `[]`)
	cfg := t.TempDir()
	_, apiURL := newMock(t)
	run := func(args ...string) (string, error) {
		cmd := exec.Command(testBinary, args...)
		cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "XDG_CONFIG_HOME="+cfg,
			"LINEAR_NO_UPDATE_NOTIFIER=1", "LINEAR_API_KEY=lin_api_test", "LINEAR_API_URL="+apiURL, "LINEAR_NO_BUG_REPORTS=1")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	_, _ = run("issue", "get", "ACME-1")
	if _, err := os.Stat(filepath.Join(cfg, "linear-cli", "last-failure.json")); err == nil {
		t.Fatal("a failure was recorded with LINEAR_NO_BUG_REPORTS=1")
	}
	out, err := run("report-bug", "-t", "something broke")
	if err == nil || !strings.Contains(out, "LINEAR_NO_BUG_REPORTS") {
		t.Fatalf("report-bug while off: %v %q", err, out)
	}
	if calls, _ := os.ReadFile(log); len(calls) != 0 {
		t.Fatalf("gh was called while reporting is off: %s", calls)
	}
}
