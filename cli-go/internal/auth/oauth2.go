package auth

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/config"
)

// BuiltinClientID is the client id of the public OAuth application this
// build logs in with. It is an identifier, not a secret: logins are proven
// with PKCE and no client secret is used. Release builds set it with
// -ldflags "-X .../internal/auth.BuiltinClientID=<id>"; LINEAR_OAUTH_CLIENT_ID
// or --client-id override it.
var BuiltinClientID = ""

var (
	AuthorizeEndpoint = "https://linear.app/oauth/authorize"
	TokenEndpoint     = "https://api.linear.app/oauth/token"
	RevokeEndpoint    = "https://api.linear.app/oauth/revoke"
)

const (
	DefaultScopes    = "read,write"
	CallbackPort     = 47655
	CallbackPath     = "/oauth/callback"
	SecuritySettings = "https://linear.app/settings/account/security"
	APIKeySettings   = "https://linear.app/settings/account/security"
)

var KnownScopes = []string{"read", "write", "issues:create", "comments:create", "timeSchedule:write", "admin"}

func RedirectURI(port int) string {
	if port == 0 {
		port = CallbackPort
	}
	return fmt.Sprintf("http://127.0.0.1:%d%s", port, CallbackPath)
}

// ClientID returns the client id a new OAuth login uses: the explicit value,
// then LINEAR_OAUTH_CLIENT_ID, then the built-in id. Empty means OAuth is not
// available in this build without one.
func ClientID(explicit string) string {
	if explicit != "" {
		return explicit
	}
	if v := strings.TrimSpace(os.Getenv("LINEAR_OAUTH_CLIENT_ID")); v != "" {
		return v
	}
	return BuiltinClientID
}

// ProfileLocker runs fn with exclusive access to the stored profile, saving
// whatever fn leaves in it. It lets parallel processes share one rotating
// refresh token: only one of them renews it, the rest adopt the result.
type ProfileLocker func(fn func(p *config.Profile) error) error

type oauth2Auth struct {
	mu     sync.Mutex
	p      config.Profile
	locker ProfileLocker
	client *http.Client
}

func newOAuth2(p config.Profile, locker ProfileLocker) (*oauth2Auth, error) {
	if p.AccessToken == "" && p.RefreshToken == "" {
		return nil, fmt.Errorf("the OAuth login has no tokens; run 'linear auth login'")
	}
	return &oauth2Auth{p: p, locker: locker, client: httpClient()}, nil
}

func (o *oauth2Auth) Describe() string { return "OAuth" }

func (o *oauth2Auth) Apply(req *http.Request) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if expired(o.p) {
		if err := o.refresh(req.Context()); err != nil {
			return err
		}
	}
	req.Header.Set("Authorization", "Bearer "+o.p.AccessToken)
	return nil
}

func expired(p config.Profile) bool {
	if p.AccessToken == "" {
		return true
	}
	if p.TokenExpiry == 0 || p.RefreshToken == "" {
		return false
	}
	return time.Now().Unix() >= p.TokenExpiry-120
}

func (o *oauth2Auth) refresh(ctx context.Context) error {
	if o.locker == nil {
		return o.refreshInMemory(ctx, &o.p)
	}
	return o.locker(func(latest *config.Profile) error {
		if latest.RefreshToken != "" && latest.RefreshToken != o.p.RefreshToken && !expired(*latest) {
			o.p = *latest
			return nil
		}
		if latest.RefreshToken == "" {
			latest.RefreshToken = o.p.RefreshToken
			latest.ClientID = o.p.ClientID
		}
		if err := o.refreshInMemory(ctx, latest); err != nil {
			return err
		}
		o.p = *latest
		return nil
	})
}

func (o *oauth2Auth) refreshInMemory(ctx context.Context, p *config.Profile) error {
	if p.RefreshToken == "" {
		return fmt.Errorf("the OAuth access token expired and no refresh token is stored; run 'linear auth login'")
	}
	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {p.RefreshToken}}
	if p.ClientID != "" {
		form.Set("client_id", p.ClientID)
	}
	if p.ClientSecret != "" {
		form.Set("client_secret", p.ClientSecret)
	}
	tok, err := tokenRequest(ctx, o.client, form)
	if err != nil {
		return fmt.Errorf("renewing the OAuth login: %w (run 'linear auth login' if it was revoked or unused for 30 days)", err)
	}
	p.AccessToken = tok.AccessToken
	if tok.RefreshToken != "" {
		p.RefreshToken = tok.RefreshToken
	}
	p.TokenExpiry = expiry(tok.ExpiresIn)
	return nil
}

func expiry(expiresIn int) int64 {
	if expiresIn <= 0 {
		return 0
	}
	return time.Now().Unix() + int64(expiresIn)
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        any    `json:"scope"`
	Error        string `json:"error"`
	ErrorDesc    string `json:"error_description"`
}

func (t tokenResponse) scopeString() string {
	switch s := t.Scope.(type) {
	case string:
		return s
	case []any:
		parts := make([]string, 0, len(s))
		for _, v := range s {
			parts = append(parts, fmt.Sprint(v))
		}
		return strings.Join(parts, ",")
	}
	return ""
}

func tokenRequest(ctx context.Context, client *http.Client, form url.Values) (*tokenResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("reading token response: %w", err)
	}
	var tr tokenResponse
	_ = json.Unmarshal(body, &tr)
	if tr.Error != "" {
		if tr.ErrorDesc != "" {
			return nil, fmt.Errorf("token endpoint: %s (%s)", tr.Error, tr.ErrorDesc)
		}
		return nil, fmt.Errorf("token endpoint: %s", tr.Error)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("token endpoint returned HTTP %d", resp.StatusCode)
	}
	if tr.AccessToken == "" {
		return nil, fmt.Errorf("token endpoint returned no access_token")
	}
	return &tr, nil
}

type OAuthResult struct {
	AccessToken  string
	RefreshToken string
	TokenExpiry  int64
	Scope        string
}

type LoginOptions struct {
	ClientID     string
	ClientSecret string
	Scopes       string
	Port         int
	// OpenBrowser opens the link on this machine; false only prints it.
	OpenBrowser bool
	// PasteInput, when set, is read for a pasted redirect URL, for logins
	// whose browser runs on another machine and cannot reach the callback.
	PasteInput io.Reader
	// Status receives human-readable progress lines (stderr).
	Status  io.Writer
	Timeout time.Duration
}

// OAuthLogin runs the authorization-code flow with PKCE against a loopback
// callback and returns the tokens.
func OAuthLogin(ctx context.Context, opts LoginOptions) (*OAuthResult, error) {
	if opts.ClientID == "" {
		return nil, errors.New("no OAuth client id: pass --client-id or set LINEAR_OAUTH_CLIENT_ID (or log in with an API key: --type api_key)")
	}
	status := opts.Status
	if status == nil {
		status = io.Discard
	}
	scopes := NormalizeScopes(opts.Scopes)
	port := opts.Port
	if port == 0 {
		port = CallbackPort
	}
	redirectURI := RedirectURI(port)
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 10 * time.Minute
	}

	state, err := randomString(24)
	if err != nil {
		return nil, err
	}
	verifier, err := randomString(48)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	type result struct {
		code string
		err  error
	}
	results := make(chan result, 4)
	send := func(r result) {
		select {
		case results <- r:
		default:
		}
	}
	check := func(q url.Values) result {
		if e := q.Get("error"); e != "" {
			return result{err: fmt.Errorf("authorization denied: %s %s", e, q.Get("error_description"))}
		}
		if q.Get("state") != state {
			return result{err: errors.New("state mismatch (possible CSRF); aborting")}
		}
		if q.Get("code") == "" {
			return result{err: errors.New("the callback carried no authorization code")}
		}
		return result{code: q.Get("code")}
	}

	mux := http.NewServeMux()
	mux.HandleFunc(CallbackPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		res := check(r.URL.Query())
		if res.err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "<html><body><h2>Login failed</h2><p>%s</p></body></html>", html.EscapeString(res.err.Error()))
		} else {
			fmt.Fprint(w, "<html><body style=\"font-family:system-ui;padding:2rem\"><h2>Logged in to Linear</h2><p>You can close this tab and return to the terminal.</p></body></html>")
		}
		send(res)
	})

	listening := true
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		if opts.PasteInput == nil {
			return nil, fmt.Errorf("cannot listen on %s for the OAuth callback (is another login running?): %w", redirectURI, err)
		}
		listening = false
		fmt.Fprintf(status, "Port %d is busy, so the browser cannot return here; paste the redirected URL instead.\n", port)
	}
	if listening {
		srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
		go func() { _ = srv.Serve(ln) }()
		defer func() {
			sctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = srv.Shutdown(sctx)
		}()
	}

	authURL := AuthorizeEndpoint + "?" + url.Values{
		"client_id":             {opts.ClientID},
		"redirect_uri":          {redirectURI},
		"response_type":         {"code"},
		"scope":                 {scopes},
		"state":                 {state},
		"actor":                 {"user"},
		"prompt":                {"consent"},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
	}.Encode()

	if opts.OpenBrowser && openBrowser(authURL) == nil {
		fmt.Fprintf(status, "Opened your browser to approve the login. If it did not open, visit:\n  %s\n", authURL)
	} else {
		fmt.Fprintf(status, "Open this link in a browser to log in:\n  %s\n", authURL)
	}

	if opts.PasteInput != nil {
		fmt.Fprintf(status, "\nIf the browser runs on another machine, it will fail to load %s?code=...\nCopy that whole address and paste it here, then press Enter.\nURL: ", redirectURI)
		go func() {
			sc := bufio.NewScanner(opts.PasteInput)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if line == "" {
					continue
				}
				u, err := url.Parse(line)
				if err != nil || u.Query().Get("code") == "" {
					fmt.Fprint(status, "That is not the redirected address (it should contain ?code=...). URL: ")
					continue
				}
				send(check(u.Query()))
				return
			}
		}()
	} else {
		fmt.Fprintln(status, "Waiting for the browser ...")
	}

	var code string
	select {
	case res := <-results:
		if res.err != nil {
			return nil, res.err
		}
		code = res.code
	case <-time.After(timeout):
		return nil, errors.New("timed out waiting for the browser login")
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"client_id":     {opts.ClientID},
		"code_verifier": {verifier},
	}
	if opts.ClientSecret != "" {
		form.Set("client_secret", opts.ClientSecret)
	}
	tok, err := tokenRequest(ctx, httpClient(), form)
	if err != nil {
		return nil, err
	}
	scope := tok.scopeString()
	if scope == "" {
		scope = scopes
	}
	return &OAuthResult{AccessToken: tok.AccessToken, RefreshToken: tok.RefreshToken, TokenExpiry: expiry(tok.ExpiresIn), Scope: scope}, nil
}

// Revoke revokes an OAuth token (access or refresh) at Linear.
func Revoke(ctx context.Context, token string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, RevokeEndpoint, strings.NewReader(url.Values{"token": {token}}.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusOK:
		return nil
	case resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized:
		return nil
	default:
		return fmt.Errorf("revoke endpoint returned HTTP %d", resp.StatusCode)
	}
}

// NormalizeScopes accepts comma- or space-separated scopes, drops duplicates
// and always includes read. Linear expects them comma-separated.
func NormalizeScopes(raw string) string {
	if strings.TrimSpace(raw) == "" {
		raw = DefaultScopes
	}
	fields := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ' ' })
	seen := map[string]bool{}
	var out []string
	for _, f := range fields {
		if f != "" && !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	if !seen["read"] {
		out = append([]string{"read"}, out...)
	}
	return strings.Join(out, ",")
}

// Headless reports whether a browser on this machine is unlikely to reach
// the user: an SSH session, or Linux without a display.
func Headless() bool {
	for _, k := range []string{"SSH_CONNECTION", "SSH_CLIENT", "SSH_TTY"} {
		if os.Getenv(k) != "" {
			return true
		}
	}
	if runtime.GOOS == "linux" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return true
	}
	return false
}

func randomString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating random value: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func openBrowser(u string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", u).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
	default:
		return exec.Command("xdg-open", u).Start()
	}
}
