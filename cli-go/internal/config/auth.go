package config

import (
	"fmt"
	"strconv"
	"strings"
)

type EnvLookupFunc func(string) (string, bool)

type FlagValues struct {
	APIKey string
	Team   string

	APIKeySet bool
	TeamSet   bool
}

func ResolveAuth(flags FlagValues, envLookup EnvLookupFunc, cfg *Config, profileName string) (Profile, error) {
	var base Profile

	pName := profileName
	if pName == "" {
		pName = cfg.CurrentProfile
	}
	if pName != "" {
		p, ok := cfg.Profiles[pName]
		if !ok {
			return Profile{}, fmt.Errorf("profile %q not found", pName)
		}
		base = p
	}

	if envLookup != nil {
		setStr := func(key string, dst *string) {
			if v, ok := envLookup(key); ok && v != "" {
				*dst = v
			}
		}
		setBool := func(key string, dst *bool) {
			if v, ok := envLookup(key); ok && v != "" {
				if b, err := strconv.ParseBool(v); err == nil {
					*dst = b
				}
			}
		}
		if v, ok := envLookup("LINEAR_API_KEY"); ok && v != "" {
			base.APIKey = v
			base.AuthType = AuthAPIKey
		}
		if v, ok := envLookup("LINEAR_ACCESS_TOKEN"); ok && v != "" {
			base = Profile{
				AuthType: AuthOAuth2, AccessToken: v, TokenExpiry: 0,
				Team: base.Team, APIURL: base.APIURL, ReadOnly: base.ReadOnly,
				Workspace: base.Workspace,
			}
		}
		setStr("LINEAR_TEAM", &base.Team)
		setStr("LINEAR_API_URL", &base.APIURL)
		setBool("LINEAR_READ_ONLY", &base.ReadOnly)
	}

	if flags.APIKeySet && flags.APIKey != "" {
		base.APIKey = flags.APIKey
		base.AuthType = AuthAPIKey
	}
	if flags.TeamSet && flags.Team != "" {
		base.Team = flags.Team
	}
	base.Team = strings.TrimSpace(base.Team)
	return base, nil
}

func (p Profile) HasCredentials() bool {
	switch p.EffectiveAuthType() {
	case AuthOAuth2:
		return p.AccessToken != "" || p.RefreshToken != ""
	default:
		return p.APIKey != ""
	}
}
