package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func releaseServer(t *testing.T, tag string, status int) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/o/r/releases/latest" {
			t.Errorf("unexpected request %s (the redirect must not be followed)", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		hits.Add(1)
		if status != 0 {
			w.WriteHeader(status)
			return
		}
		http.Redirect(w, r, "/o/r/releases/tag/"+tag, http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func newChecker(t *testing.T, srv *httptest.Server, c *clock) *Checker {
	return &Checker{Repo: "o/r", CacheDir: t.TempDir(), BaseURL: srv.URL, Client: srv.Client(), Now: c.now}
}

func TestLatestIsCachedForADayAndForceBypassesTheCache(t *testing.T) {
	srv, hits := releaseServer(t, "v0.1.11", 0)
	c := &clock{time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)}
	ch := newChecker(t, srv, c)

	for range 2 {
		got, err := ch.Latest(context.Background(), false)
		if err != nil || got != "0.1.11" {
			t.Fatalf("Latest = %q, %v; want 0.1.11", got, err)
		}
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d; want 1 (second call served from the cache)", hits.Load())
	}
	if _, err := ch.Latest(context.Background(), true); err != nil || hits.Load() != 2 {
		t.Fatalf("force: err=%v hits=%d; want a fresh request", err, hits.Load())
	}
	c.t = c.t.Add(25 * time.Hour)
	if _, err := ch.Latest(context.Background(), false); err != nil || hits.Load() != 3 {
		t.Fatalf("after 25h: err=%v hits=%d; want a fresh request", err, hits.Load())
	}
}

func TestFailedCheckIsCachedToo(t *testing.T) {
	srv, hits := releaseServer(t, "", http.StatusInternalServerError)
	ch := newChecker(t, srv, &clock{time.Now()})
	for range 3 {
		if _, err := ch.Latest(context.Background(), false); err == nil {
			t.Fatal("want an error from a failing release API")
		}
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d; want 1 (a failure is cached, no retry storm)", hits.Load())
	}
	if _, ok := ch.CachedLatest(); ok {
		t.Fatal("CachedLatest reported a version after a failed check")
	}
}

func TestCachedLatestNeverUsesTheNetworkAndExpires(t *testing.T) {
	srv, hits := releaseServer(t, "v0.2.0", 0)
	c := &clock{time.Now()}
	ch := newChecker(t, srv, c)
	if _, ok := ch.CachedLatest(); ok {
		t.Fatal("CachedLatest with no cache reported a version")
	}
	if hits.Load() != 0 {
		t.Fatal("CachedLatest used the network")
	}
	if _, err := ch.Latest(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if v, ok := ch.CachedLatest(); !ok || v != "0.2.0" {
		t.Fatalf("CachedLatest = %q, %v; want 0.2.0", v, ok)
	}
	c.t = c.t.Add(25 * time.Hour)
	if _, ok := ch.CachedLatest(); ok {
		t.Fatal("CachedLatest reported a check older than a day")
	}
}

func TestClaimNoticeOncePerVersionPerDay(t *testing.T) {
	srv, _ := releaseServer(t, "v0.1.11", 0)
	c := &clock{time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)}
	ch := newChecker(t, srv, c)
	if !ch.ClaimNotice("0.1.11") {
		t.Fatal("first notice for 0.1.11 was suppressed")
	}
	c.t = c.t.Add(time.Hour)
	if ch.ClaimNotice("v0.1.11") {
		t.Fatal("notice for 0.1.11 shown twice within a day")
	}
	if !ch.ClaimNotice("0.1.12") {
		t.Fatal("notice for a newer version 0.1.12 was suppressed")
	}
	c.t = c.t.Add(25 * time.Hour)
	if !ch.ClaimNotice("0.1.12") {
		t.Fatal("notice for 0.1.12 suppressed after a day")
	}
}

func TestVersions(t *testing.T) {
	for _, v := range []string{"0.1.10", "v1.2.3", " 10.0.0 "} {
		if !IsRelease(v) {
			t.Errorf("IsRelease(%q) = false", v)
		}
	}
	for _, v := range []string{"", "dev", "0.1", "0.1.10-3-gabc1234-dirty", "v0.1.10+meta", "01.2.3", "a.b.c"} {
		if IsRelease(v) {
			t.Errorf("IsRelease(%q) = true", v)
		}
	}
	for _, tc := range []struct {
		latest, current string
		want            bool
	}{
		{"0.1.11", "0.1.10", true},
		{"v0.2.0", "0.1.99", true},
		{"1.0.0", "0.9.9", true},
		{"0.1.10", "0.1.10", false},
		{"0.1.9", "0.1.10", false},
		{"0.1.11", "dev", false},
		{"", "0.1.10", false},
	} {
		if got := Newer(tc.latest, tc.current); got != tc.want {
			t.Errorf("Newer(%q, %q) = %v; want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

func TestNoticeFormat(t *testing.T) {
	got := Notice("linear", "piyush-gambhir/linear-cli", "0.1.10", "v0.1.11", "linear update")
	want := "\nA new version of linear is available: v0.1.10 -> v0.1.11\n" +
		"Update with: linear update\n" +
		"Release notes: https://github.com/piyush-gambhir/linear-cli/releases/tag/v0.1.11\n"
	if got != want {
		t.Fatalf("Notice =\n%q\nwant\n%q", got, want)
	}
}

func TestNotifierDisabledByEnv(t *testing.T) {
	env := map[string]string{}
	getenv := func(k string) string { return env[k] }
	if NotifierDisabledByEnv("LINEAR", getenv) {
		t.Fatal("disabled with an empty environment")
	}
	for _, key := range []string{"CI", "LINEAR_NO_UPDATE_NOTIFIER", "NO_UPDATE_NOTIFIER"} {
		env = map[string]string{key: "anything"}
		if !NotifierDisabledByEnv("LINEAR", getenv) {
			t.Errorf("%s set: notifier still enabled", key)
		}
	}
}

func TestInGoBin(t *testing.T) {
	home := t.TempDir()
	gobin := t.TempDir()
	gopath1, gopath2 := t.TempDir(), t.TempDir()
	other := t.TempDir()
	for _, d := range []string{filepath.Join(home, "go", "bin"), filepath.Join(gopath2, "bin")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"GOBIN": gobin, "GOPATH": gopath1 + string(filepath.ListSeparator) + gopath2}
	getenv := func(k string) string { return env[k] }
	for _, tc := range []struct {
		exe  string
		want bool
	}{
		{filepath.Join(gobin, "linear"), true},
		{filepath.Join(gopath2, "bin", "linear"), true},
		{filepath.Join(home, "go", "bin", "linear"), true},
		{filepath.Join(other, "linear"), false},
	} {
		if got := InGoBin(tc.exe, getenv, home); got != tc.want {
			t.Errorf("InGoBin(%s) = %v; want %v", tc.exe, got, tc.want)
		}
	}
}

func TestClaimNoticeFailsWhenItCannotBeRecorded(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permissions and a non-root user")
	}
	srv, _ := releaseServer(t, "v0.1.11", 0)
	ch := newChecker(t, srv, &clock{time.Now()})
	if _, err := ch.Latest(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ch.CacheDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ch.CacheDir, 0o755) })
	if ch.ClaimNotice("0.1.11") {
		t.Fatal("ClaimNotice reported true without recording the claim, so the notice would repeat on every command")
	}
}

func TestRecordAttemptFailsWhenUnwritable(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permissions and a non-root user")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	ch := &Checker{Repo: "o/r", CacheDir: dir}
	if err := ch.RecordAttempt(); err == nil {
		t.Fatal("RecordAttempt succeeded on a read-only directory")
	}
}

func TestCachedRespectsAttemptedAt(t *testing.T) {
	clk := &clock{time.Date(2026, 10, 4, 12, 0, 0, 0, time.UTC)}
	ch := &Checker{Repo: "o/r", CacheDir: t.TempDir(), Now: clk.now}
	if err := ch.RecordAttempt(); err != nil {
		t.Fatal(err)
	}
	if latest, ok := ch.Cached(); !ok || latest != "" {
		t.Fatalf("Cached() after RecordAttempt = (%q, %v), want (\"\", true)", latest, ok)
	}
	clk.t = clk.t.Add(CheckInterval + time.Minute)
	if _, ok := ch.Cached(); ok {
		t.Fatal("Cached() still fresh after CheckInterval elapsed")
	}
}

func TestLatestFromTheReleasesRedirect(t *testing.T) {
	for name, tc := range map[string]struct {
		location string
		status   int
		want     string
	}{
		"good tag":           {location: "/o/r/releases/tag/v0.1.11", status: http.StatusFound, want: "0.1.11"},
		"absolute same host": {location: "SELF/o/r/releases/tag/v1.2.3", status: http.StatusFound, want: "1.2.3"},
		"missing Location":   {status: http.StatusFound},
		"foreign host":       {location: "https://evil.example/o/r/releases/tag/v9.9.9", status: http.StatusFound},
		"non-semver tag":     {location: "/o/r/releases/tag/nightly", status: http.StatusFound},
		"tag without v":      {location: "/o/r/releases/tag/0.1.11", status: http.StatusFound},
		"prerelease tag":     {location: "/o/r/releases/tag/v0.2.0-rc.1", status: http.StatusFound},
		"no releases":        {location: "/o/r/releases", status: http.StatusFound},
		"other repo":         {location: "/x/y/releases/tag/v0.1.11", status: http.StatusFound},
		"not a redirect":     {status: http.StatusOK},
		"not a 302":          {location: "/o/r/releases/tag/v0.1.11", status: http.StatusNotModified},
		"encoded space":      {location: "/o/r/releases/tag/v1.2.3%20", status: http.StatusFound},
		"encoded newline":    {location: "/o/r/releases/tag/v1.2.3%0A", status: http.StatusFound},
		"trailing segment":   {location: "/o/r/releases/tag/v1.2.3/x", status: http.StatusFound},
		"rate limited":       {status: http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			var followed atomic.Int32
			var srv *httptest.Server
			srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/o/r/releases/latest" {
					followed.Add(1)
					return
				}
				if tc.location != "" {
					w.Header().Set("Location", strings.Replace(tc.location, "SELF", srv.URL, 1))
				}
				w.WriteHeader(tc.status)
			}))
			t.Cleanup(srv.Close)
			ch := &Checker{Repo: "o/r", CacheDir: t.TempDir(), BaseURL: srv.URL, Client: srv.Client()}
			got, err := ch.Latest(context.Background(), true)
			if tc.want == "" {
				if err == nil {
					t.Fatalf("Latest = %q; want a failed check", got)
				}
				if _, ok := ch.Cached(); !ok {
					t.Fatal("failed check was not cached")
				}
			} else if err != nil || got != tc.want {
				t.Fatalf("Latest = %q, %v; want %s", got, err, tc.want)
			}
			if followed.Load() != 0 {
				t.Fatalf("the redirect was followed %d times", followed.Load())
			}
		})
	}
}
