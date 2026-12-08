package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/auth"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/version"
)

const (
	maxRetries = 4
	maxBackoff = 30 * time.Second

	maxBufferedResponseBytes int64 = 64 << 20
)

type Client struct {
	ctx        context.Context
	auth       auth.Authenticator
	endpoint   string
	httpClient *http.Client
	verbose    bool
	backoff    time.Duration
}

func New(a auth.Authenticator, endpoint string, verbose bool) *Client {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        10,
		IdleConnTimeout:     30 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	}
	origin := hostOf(endpoint)
	return &Client{
		ctx:      context.Background(),
		auth:     a,
		endpoint: endpoint,
		verbose:  verbose,
		backoff:  2 * time.Second,
		httpClient: &http.Client{
			Timeout:   60 * time.Second,
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return errors.New("stopped after 10 redirects")
				}
				if hostOf(req.URL.String()) != origin {
					req.Header.Del("Authorization")
				}
				return nil
			},
		},
	}
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

func (c *Client) WithContext(ctx context.Context) *Client {
	if ctx == nil {
		ctx = context.Background()
	}
	c.ctx = ctx
	return c
}

func (c *Client) Context() context.Context { return c.ctx }

func (c *Client) AuthDescription() string { return c.auth.Describe() }

func (c *Client) Endpoint() string { return c.endpoint }

type gqlRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type Response struct {
	Data   json.RawMessage `json:"data"`
	Errors []GraphQLError  `json:"errors,omitempty"`
}

func (c *Client) Query(query string, vars map[string]any, out any) error {
	return c.run(query, vars, out, true)
}

func (c *Client) Mutate(query string, vars map[string]any, out any) error {
	return c.run(query, vars, out, false)
}

func (c *Client) run(query string, vars map[string]any, out any, idempotent bool) error {
	resp, err := c.Do(query, vars, idempotent)
	if err != nil {
		return err
	}
	if len(resp.Errors) > 0 {
		return &APIError{StatusCode: http.StatusOK, Errors: resp.Errors}
	}
	if out == nil || len(resp.Data) == 0 || string(resp.Data) == "null" {
		return nil
	}
	if err := json.Unmarshal(resp.Data, out); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}
	return nil
}

func (c *Client) Do(query string, vars map[string]any, idempotent bool) (*Response, error) {
	body, err := json.Marshal(gqlRequest{Query: query, Variables: vars})
	if err != nil {
		return nil, fmt.Errorf("encoding request: %w", err)
	}
	backoff := c.backoff
	for attempt := 0; ; attempt++ {
		status, header, data, err := c.post(body)
		canRetry := attempt < maxRetries
		if err != nil {
			if idempotent && canRetry && c.ctx.Err() == nil {
				if err := sleepContext(c.ctx, jitter(backoff)); err != nil {
					return nil, err
				}
				backoff = nextBackoff(backoff)
				continue
			}
			return nil, err
		}
		var resp Response
		decodeErr := json.Unmarshal(data, &resp)
		rateLimited := status == http.StatusTooManyRequests || hasCode(resp.Errors, "RATELIMITED")
		serverErr := status >= 500 && status != http.StatusNotImplemented
		if canRetry && (rateLimited || (idempotent && serverErr)) {
			if err := sleepContext(c.ctx, retryAfter(header, backoff)); err != nil {
				return nil, err
			}
			backoff = nextBackoff(backoff)
			continue
		}
		if status >= 400 || decodeErr != nil {
			if decodeErr == nil && len(resp.Errors) > 0 {
				return nil, &APIError{StatusCode: status, Errors: resp.Errors}
			}
			return nil, &APIError{StatusCode: status, Raw: snippet(data)}
		}
		return &resp, nil
	}
}

func (c *Client) post(body []byte) (int, http.Header, []byte, error) {
	req, err := http.NewRequestWithContext(c.ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, nil, nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "linear-cli/"+version.Version)
	if err := c.auth.Apply(req); err != nil {
		return 0, nil, nil, err
	}
	start := time.Now()
	if c.verbose {
		fmt.Fprintf(os.Stderr, "--> POST %s (%d bytes)\n", c.endpoint, len(body))
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		if c.verbose {
			fmt.Fprintf(os.Stderr, "<-- ERROR: %v (%v)\n", err, time.Since(start))
		}
		return 0, nil, nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()
	data, err := readAllLimited(resp.Body)
	if c.verbose {
		fmt.Fprintf(os.Stderr, "<-- %s (%v) complexity=%s requests-remaining=%s\n", resp.Status, time.Since(start),
			dashIfEmpty(resp.Header.Get("X-Complexity")), dashIfEmpty(resp.Header.Get("X-RateLimit-Requests-Remaining")))
	}
	if err != nil {
		return 0, nil, nil, fmt.Errorf("reading response: %w", err)
	}
	return resp.StatusCode, resp.Header, data, nil
}

func dashIfEmpty(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func readAllLimited(r io.Reader) ([]byte, error) {
	limited := &io.LimitedReader{R: r, N: maxBufferedResponseBytes + 1}
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBufferedResponseBytes {
		return nil, fmt.Errorf("response exceeds %d MiB limit; narrow the query", maxBufferedResponseBytes>>20)
	}
	return data, nil
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 500 {
		s = s[:500] + "..."
	}
	return s
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func retryAfter(h http.Header, backoff time.Duration) time.Duration {
	if ra := h.Get("Retry-After"); ra != "" {
		if secs, err := strconv.Atoi(strings.TrimSpace(ra)); err == nil && secs >= 0 {
			d := time.Duration(secs) * time.Second
			if d > maxBackoff*2 {
				d = maxBackoff * 2
			}
			return d
		}
	}
	return jitter(backoff)
}

func nextBackoff(b time.Duration) time.Duration {
	b *= 2
	if b > maxBackoff {
		return maxBackoff
	}
	return b
}

func jitter(d time.Duration) time.Duration {
	factor := 0.7 + rand.Float64()*0.6
	return time.Duration(float64(d) * factor)
}

func (c *Client) PutFile(uploadURL string, headers map[string]string, contentType string, data []byte) error {
	req, err := http.NewRequestWithContext(c.ctx, http.MethodPut, uploadURL, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Cache-Control", "public, max-age=31536000")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	req.ContentLength = int64(len(data))
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("uploading file: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("upload failed: HTTP %d %s", resp.StatusCode, snippet(b))
	}
	return nil
}
