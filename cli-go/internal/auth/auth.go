package auth

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/config"
)

type Authenticator interface {
	Apply(req *http.Request) error
	Describe() string
}

func New(p config.Profile, locker ProfileLocker) (Authenticator, error) {
	switch p.EffectiveAuthType() {
	case config.AuthAPIKey:
		key := strings.TrimSpace(p.APIKey)
		if key == "" {
			return nil, fmt.Errorf("no Linear credentials configured. Run 'linear auth login' or set LINEAR_API_KEY")
		}
		return apiKeyAuth{key: key}, nil
	case config.AuthOAuth2:
		return newOAuth2(p, locker)
	default:
		return nil, fmt.Errorf("unknown auth_type %q (use api_key or oauth2)", p.AuthType)
	}
}

type apiKeyAuth struct{ key string }

func (a apiKeyAuth) Apply(req *http.Request) error {
	req.Header.Set("Authorization", a.key)
	return nil
}

func (a apiKeyAuth) Describe() string { return "API key" }

func httpClient() *http.Client {
	return &http.Client{Timeout: 30 * time.Second}
}
