package auth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/config"
)

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func TestOAuthLoginUsesPKCEWithoutClientSecret(t *testing.T) {
	var challenge string
	token := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("client_secret") != "" {
			t.Errorf("client_secret sent for a PKCE login")
		}
		sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if base64.RawURLEncoding.EncodeToString(sum[:]) != challenge {
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":"invalid_grant","error_description":"PKCE mismatch"}`)
			return
		}
		if r.Form.Get("code") != "the-code" || r.Form.Get("grant_type") != "authorization_code" {
			t.Errorf("unexpected form %v", r.Form)
		}
		fmt.Fprint(w, `{"access_token":"at1","refresh_token":"rt1","expires_in":86399,"scope":"read write","token_type":"Bearer"}`)
	}))
	defer token.Close()
	TokenEndpoint = token.URL

	port := freePort(t)
	status := &syncBuffer{}
	done := make(chan struct{})
	var res *OAuthResult
	var err error
	go func() {
		res, err = OAuthLogin(context.Background(), LoginOptions{ClientID: "cid", Port: port, Status: status, Timeout: 10 * time.Second})
		close(done)
	}()

	var authURL *url.URL
	for i := 0; i < 100 && authURL == nil; i++ {
		time.Sleep(20 * time.Millisecond)
		if m := regexp.MustCompile(`https://linear\.app/oauth/authorize\?\S+`).FindString(status.String()); m != "" {
			authURL, _ = url.Parse(m)
		}
	}
	if authURL == nil {
		t.Fatalf("no authorize URL printed: %q", status.String())
	}
	q := authURL.Query()
	challenge = q.Get("code_challenge")
	if q.Get("code_challenge_method") != "S256" || q.Get("actor") != "user" || q.Get("scope") != "read,write" {
		t.Fatalf("authorize URL params: %v", q)
	}
	if q.Get("redirect_uri") != fmt.Sprintf("http://127.0.0.1:%d/oauth/callback", port) {
		t.Fatalf("redirect_uri = %q", q.Get("redirect_uri"))
	}

	bad, _ := http.Get(fmt.Sprintf("http://127.0.0.1:%d/oauth/callback?code=x&state=wrong", port))
	if bad != nil && bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("state mismatch accepted: %d", bad.StatusCode)
	}
	<-done
	if err == nil || !strings.Contains(err.Error(), "state mismatch") {
		t.Fatalf("want state mismatch error, got %v", err)
	}

	port = freePort(t)
	status = &syncBuffer{}
	done = make(chan struct{})
	go func() {
		res, err = OAuthLogin(context.Background(), LoginOptions{ClientID: "cid", Port: port, Status: status, Timeout: 10 * time.Second})
		close(done)
	}()
	authURL = nil
	for i := 0; i < 100 && authURL == nil; i++ {
		time.Sleep(20 * time.Millisecond)
		if m := regexp.MustCompile(`https://linear\.app/oauth/authorize\?\S+`).FindString(status.String()); m != "" {
			authURL, _ = url.Parse(m)
		}
	}
	challenge = authURL.Query().Get("code_challenge")
	cb := fmt.Sprintf("http://127.0.0.1:%d/oauth/callback?code=the-code&state=%s", port, url.QueryEscape(authURL.Query().Get("state")))
	if resp, gerr := http.Get(cb); gerr != nil || resp.StatusCode != 200 {
		t.Fatalf("callback: %v %v", resp, gerr)
	}
	<-done
	if err != nil {
		t.Fatal(err)
	}
	if res.AccessToken != "at1" || res.RefreshToken != "rt1" || res.TokenExpiry == 0 {
		t.Fatalf("result %+v", res)
	}
}

func TestOAuthLoginAcceptsPastedRedirect(t *testing.T) {
	var challenge atomic.Value
	token := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if base64.RawURLEncoding.EncodeToString(sum[:]) != challenge.Load() {
			w.WriteHeader(400)
			return
		}
		fmt.Fprint(w, `{"access_token":"pasted","expires_in":100}`)
	}))
	defer token.Close()
	TokenEndpoint = token.URL

	pr, pw := io.Pipe()
	status := &syncBuffer{}
	done := make(chan struct{})
	var res *OAuthResult
	var err error
	go func() {
		res, err = OAuthLogin(context.Background(), LoginOptions{ClientID: "cid", Port: freePort(t), Status: status, PasteInput: pr, Timeout: 10 * time.Second})
		close(done)
	}()
	var authURL *url.URL
	for i := 0; i < 100 && authURL == nil; i++ {
		time.Sleep(20 * time.Millisecond)
		if m := regexp.MustCompile(`https://linear\.app/oauth/authorize\?\S+`).FindString(status.String()); m != "" {
			authURL, _ = url.Parse(m)
		}
	}
	challenge.Store(authURL.Query().Get("code_challenge"))
	fmt.Fprintln(pw, "not a url")
	fmt.Fprintf(pw, "http://127.0.0.1:1/oauth/callback?code=c&state=%s\n", url.QueryEscape(authURL.Query().Get("state")))
	<-done
	if err != nil || res.AccessToken != "pasted" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestRefreshRotatesAndSharesTokensUnderLock(t *testing.T) {
	var calls atomic.Int32
	token := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		calls.Add(1)
		if r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("refresh_token") != "rt-old" || r.Form.Get("client_id") != "cid" {
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":"invalid_grant"}`)
			return
		}
		fmt.Fprint(w, `{"access_token":"at-new","refresh_token":"rt-new","expires_in":86399}`)
	}))
	defer token.Close()
	TokenEndpoint = token.URL

	stored := config.Profile{AuthType: config.AuthOAuth2, ClientID: "cid", AccessToken: "at-old", RefreshToken: "rt-old", TokenExpiry: time.Now().Add(-time.Hour).Unix()}
	var mu sync.Mutex
	locker := func(fn func(p *config.Profile) error) error {
		mu.Lock()
		defer mu.Unlock()
		p := stored
		if err := fn(&p); err != nil {
			return err
		}
		stored = p
		return nil
	}

	procA, _ := New(stored, locker)
	procB, _ := New(stored, locker)
	for _, a := range []Authenticator{procA, procB} {
		req, _ := http.NewRequest("POST", "https://api.linear.app/graphql", nil)
		if err := a.Apply(req); err != nil {
			t.Fatal(err)
		}
		if got := req.Header.Get("Authorization"); got != "Bearer at-new" {
			t.Fatalf("Authorization = %q", got)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("token endpoint called %d times; the second process should adopt the stored rotation", calls.Load())
	}
	if stored.RefreshToken != "rt-new" || stored.AccessToken != "at-new" {
		t.Fatalf("stored = %+v", stored)
	}
}

func TestAPIKeyHeaderHasNoBearerPrefix(t *testing.T) {
	a, err := New(config.Profile{APIKey: "lin_api_x"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("POST", "https://api.linear.app/graphql", nil)
	_ = a.Apply(req)
	if req.Header.Get("Authorization") != "lin_api_x" {
		t.Fatalf("got %q", req.Header.Get("Authorization"))
	}
}

func TestNormalizeScopes(t *testing.T) {
	for in, want := range map[string]string{"": "read,write", "write issues:create": "read,write,issues:create", "read,read,admin": "read,admin"} {
		if got := NormalizeScopes(in); got != want {
			t.Errorf("NormalizeScopes(%q) = %q; want %q", in, got, want)
		}
	}
}
