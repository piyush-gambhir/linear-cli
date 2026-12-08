package config

const (
	AuthAPIKey = "api_key"
	AuthOAuth2 = "oauth2"

	DefaultAPIURL = "https://api.linear.app/graphql"
)

type Config struct {
	CurrentProfile string             `yaml:"current_profile"`
	Profiles       map[string]Profile `yaml:"profiles"`
	Defaults       Defaults           `yaml:"defaults"`
}

type Profile struct {
	AuthType string `yaml:"auth_type"`
	APIKey   string `yaml:"api_key,omitempty"`

	ClientID     string `yaml:"client_id,omitempty"`
	ClientSecret string `yaml:"client_secret,omitempty"`
	AccessToken  string `yaml:"access_token,omitempty"`
	RefreshToken string `yaml:"refresh_token,omitempty"`
	TokenExpiry  int64  `yaml:"token_expiry,omitempty"`
	Scopes       string `yaml:"scopes,omitempty"`

	Workspace string `yaml:"workspace,omitempty"`
	Account   string `yaml:"account,omitempty"`
	Team      string `yaml:"team,omitempty"`
	APIURL    string `yaml:"api_url,omitempty"`
	ReadOnly  bool   `yaml:"read_only,omitempty"`
}

type Defaults struct {
	Output string `yaml:"output,omitempty"`
}

func (p Profile) EffectiveAuthType() string {
	if p.AuthType != "" {
		return p.AuthType
	}
	if p.APIKey == "" && (p.AccessToken != "" || p.RefreshToken != "") {
		return AuthOAuth2
	}
	return AuthAPIKey
}

func (p Profile) EffectiveAPIURL() string {
	if p.APIURL != "" {
		return p.APIURL
	}
	return DefaultAPIURL
}
