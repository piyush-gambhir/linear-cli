package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/auth"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/config"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/output"
)

func noClient(c *cobra.Command) *cobra.Command {
	if c.Annotations == nil {
		c.Annotations = map[string]string{}
	}
	c.Annotations["no-client"] = "true"
	return c
}

func newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Log in to Linear workspaces and manage saved logins",
		Long: `Log in to Linear and manage saved logins (profiles), one per workspace.

Two ways to log in:
  OAuth (default)  approve the CLI in your browser; nothing to copy or paste.
                   Tokens renew automatically; logout revokes them.
  API key          paste a personal API key from Linear's settings. Best for CI,
                   or set LINEAR_API_KEY and skip logging in entirely.

Examples:
  linear auth login                  # browser OAuth (falls back to an API key)
  linear auth login --type api_key   # paste an API key
  linear auth login --api-key "$KEY" # non-interactive
  linear auth list
  linear auth use acme
  linear auth status
  linear auth logout`,
	}
	cmd.AddCommand(newAuthLoginCmd(), newAuthListCmd(), newAuthUseCmd(), newAuthLogoutCmd(), newAuthStatusCmd(), newAuthTokenCmd())
	return cmd
}

func newAuthLoginCmd() *cobra.Command {
	var (
		authType     string
		name         string
		clientID     string
		clientSecret string
		scopes       string
		port         int
		noBrowser    bool
		team         string
	)
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Log in to a Linear workspace and save it as a profile",
		Long: `Log in to a Linear workspace and save the login as a profile named after
the workspace (override with --name). The first login becomes the current one.

--type oauth (the default when this build has an OAuth client id) opens
Linear's consent page in your browser. Choose the workspace and approve; the
browser returns to http://127.0.0.1:47655/oauth/callback and the login is saved.
The CLI proves the login with PKCE, so no client secret is involved. Access
renews automatically; a login unused for 30 days must log in again.

On SSH sessions or machines without a display, no browser is opened: open the
printed link anywhere, approve, then paste the address your browser fails to
load (http://127.0.0.1:47655/oauth/callback?code=...) at the URL prompt. Or
forward the port: ssh -L 47655:127.0.0.1:47655 <host>.

--type api_key asks for a personal API key (create one at
https://linear.app/settings/account/security). Passing --api-key implies it.
Without a terminal (CI, agents) use --api-key or just set LINEAR_API_KEY.

Examples:
  linear auth login
  linear auth login --no-browser
  linear auth login --type api_key
  linear auth login --api-key "$LINEAR_API_KEY" --team ENG
  linear auth login --client-id <your app's id>      # your own OAuth app`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			at := strings.ToLower(strings.TrimSpace(authType))
			cid := auth.ClientID(clientID)
			switch at {
			case "":
				switch {
				case apiKeyFlag != "":
					at = "api_key"
				case cid == "":
					at = "api_key"
					if canPrompt() {
						info("OAuth login is not available in this build (no OAuth client id); logging in with an API key.")
						info("(To use OAuth, pass --client-id or set LINEAR_OAUTH_CLIENT_ID; see 'linear auth login --help'.)")
					}
				case !canPrompt() && !stderrIsTerminal():
					return fmt.Errorf("no terminal for a browser login; pass --api-key or set LINEAR_API_KEY")
				default:
					at = "oauth"
				}
			case "oauth", "oauth2", "browser":
				at = "oauth"
			case "api_key", "apikey", "api-key", "key", "token":
				at = "api_key"
			default:
				return fmt.Errorf("unknown --type %q (use oauth or api_key)", authType)
			}

			profile := config.Profile{}
			switch at {
			case "api_key":
				key := apiKeyFlag
				if key == "" {
					if !canPrompt() {
						return fmt.Errorf("an API key is required: pass --api-key or set LINEAR_API_KEY (create one at %s)", auth.APIKeySettings)
					}
					info("Create a personal API key at %s", auth.APIKeySettings)
					var err error
					if key, err = promptSecret("API key: "); err != nil {
						return err
					}
				}
				key = strings.TrimSpace(key)
				if key == "" {
					return fmt.Errorf("an API key is required")
				}
				profile.AuthType = config.AuthAPIKey
				profile.APIKey = key
			case "oauth":
				if cid == "" {
					return fmt.Errorf("OAuth needs a client id: pass --client-id or set LINEAR_OAUTH_CLIENT_ID (register an app in Linear: Settings > API > OAuth applications, redirect URI %s), or log in with --type api_key", auth.RedirectURI(port))
				}
				opts := auth.LoginOptions{
					ClientID:     cid,
					ClientSecret: clientSecret,
					Scopes:       scopes,
					Port:         port,
					OpenBrowser:  !noBrowser && !auth.Headless(),
					Status:       os.Stderr,
				}
				if stdinIsTerminal() && !noInputFlag && (noBrowser || auth.Headless()) {
					opts.PasteInput = os.Stdin
				}
				res, err := auth.OAuthLogin(cmd.Context(), opts)
				if err != nil {
					return err
				}
				profile.AuthType = config.AuthOAuth2
				profile.ClientID = cid
				profile.ClientSecret = clientSecret
				profile.AccessToken = res.AccessToken
				profile.RefreshToken = res.RefreshToken
				profile.TokenExpiry = res.TokenExpiry
				profile.Scopes = res.Scope
			}

			if err := loadConfigOnly(); err != nil {
				return err
			}
			if err := connect(cmd.Context(), profile, ""); err != nil {
				return err
			}
			me, err := lc.Viewer()
			if err != nil {
				return fmt.Errorf("checking the login: %w", err)
			}
			org, err := lc.Organization()
			if err != nil {
				return fmt.Errorf("reading the workspace: %w", err)
			}
			profile.Workspace = org.Name
			profile.Account = me.Email

			if name == "" {
				name = org.URLKey
			}
			if name == "" {
				name = "default"
			}
			if team == "" {
				team = teamFlag
			}
			if team == "" {
				team = pickDefaultTeam()
			}
			if team != "" {
				t, err := resolveTeam(team)
				if err != nil {
					return err
				}
				profile.Team = t.Key
			}

			var previous config.Profile
			if err := config.Update(func(c *config.Config) error {
				previous = c.Profiles[name]
				if previous.Team != "" && profile.Team == "" {
					profile.Team = previous.Team
				}
				profile.ReadOnly = previous.ReadOnly
				config.SetProfile(c, name, profile)
				c.CurrentProfile = name
				return nil
			}); err != nil {
				return err
			}
			if previous.EffectiveAuthType() == config.AuthOAuth2 && previous.RefreshToken != "" && previous.RefreshToken != profile.RefreshToken {
				_ = auth.Revoke(cmd.Context(), previous.RefreshToken)
			}

			info("Logged in to %s (%s) as %s <%s> with %s", org.Name, org.URLKey, me.DisplayName, me.Email, map[string]string{"oauth": "OAuth", "api_key": "an API key"}[at])
			if profile.Team != "" {
				info("Default team: %s", profile.Team)
			}
			info("Saved profile %q in %s (now current)", name, config.ConfigPath())
			return nil
		},
	}
	cmd.Flags().StringVar(&authType, "type", "", "Login method: oauth (browser) or api_key; default oauth when available")
	cmd.Flags().StringVar(&name, "name", "", "Profile name (default: the workspace's URL key)")
	cmd.Flags().StringVar(&clientID, "client-id", "", "OAuth application client id (default: built in, or LINEAR_OAUTH_CLIENT_ID)")
	cmd.Flags().StringVar(&clientSecret, "client-secret", "", "OAuth client secret (only for apps that require one; PKCE needs none)")
	cmd.Flags().StringVar(&scopes, "scopes", auth.DefaultScopes, "OAuth scopes, comma-separated: "+strings.Join(auth.KnownScopes, ", "))
	cmd.Flags().IntVar(&port, "port", auth.CallbackPort, "Loopback port for the OAuth callback (must match the app's redirect URI)")
	cmd.Flags().BoolVar(&noBrowser, "no-browser", false, "Print the OAuth link instead of opening a browser")
	cmd.Flags().StringVar(&team, "default-team", "", "Default team key to save with the profile")
	cmd.Annotations = map[string]string{"writes-local": "true", "interactive": "true", "no-client": "true"}
	return cmd
}

func pickDefaultTeam() string {
	teams, err := lc.Teams(nil, false, 0)
	if err != nil || len(teams) == 0 {
		return ""
	}
	if len(teams) == 1 {
		return teams[0].Key
	}
	if !canPrompt() {
		return ""
	}
	fmt.Fprintln(stderr(), "Teams in this workspace:")
	for i, t := range teams {
		fmt.Fprintf(stderr(), "  [%d] %-8s %s\n", i+1, t.Key, t.Name)
	}
	choice, err := prompt("Default team for new issues (number or key, Enter to skip): ")
	if err != nil || choice == "" {
		return ""
	}
	var n int
	if _, err := fmt.Sscanf(choice, "%d", &n); err == nil && n >= 1 && n <= len(teams) {
		return teams[n-1].Key
	}
	return choice
}

type profileSummary struct {
	Name      string `json:"name"`
	Current   bool   `json:"current"`
	AuthType  string `json:"auth_type"`
	Workspace string `json:"workspace,omitempty"`
	Account   string `json:"account,omitempty"`
	Team      string `json:"team,omitempty"`
	ReadOnly  bool   `json:"read_only,omitempty"`
}

func newAuthListCmd() *cobra.Command {
	return noClient(&cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List saved logins (current marked *)",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			summaries := []profileSummary{}
			for name, p := range cfg.Profiles {
				summaries = append(summaries, profileSummary{
					Name: name, Current: name == cfg.CurrentProfile, AuthType: p.EffectiveAuthType(),
					Workspace: p.Workspace, Account: p.Account, Team: p.Team, ReadOnly: p.ReadOnly,
				})
			}
			sort.Slice(summaries, func(i, j int) bool { return summaries[i].Name < summaries[j].Name })
			if len(summaries) == 0 {
				info("No saved logins. Run 'linear auth login'.")
			}
			return render(summaries, &output.TableDef{
				Headers: []string{"", "NAME", "AUTH", "WORKSPACE", "ACCOUNT", "TEAM"},
				RowFunc: func(item any) []string {
					s := item.(profileSummary)
					cur := ""
					if s.Current {
						cur = "*"
					}
					return []string{cur, s.Name, s.AuthType, dash(s.Workspace), dash(s.Account), dash(s.Team)}
				},
			})
		},
	})
}

func newAuthUseCmd() *cobra.Command {
	c := noClient(&cobra.Command{
		Use:   "use <profile>",
		Short: "Switch the current login",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := config.Update(func(latest *config.Config) error { return config.SetCurrentProfile(latest, args[0]) }); err != nil {
				return err
			}
			info("Current profile is now %q", args[0])
			return nil
		},
	})
	c.Annotations["writes-local"] = "true"
	return c
}

func newAuthLogoutCmd() *cobra.Command {
	var localOnly bool
	c := noClient(&cobra.Command{
		Use:   "logout [profile]",
		Short: "Remove a saved login, revoking its OAuth tokens",
		Long: `Remove a saved login (the current one by default). An OAuth login is revoked
at Linear first; if Linear cannot be reached the login is kept so you can retry.
--local-only forgets it without revoking (revoke it later in Linear's settings).
API keys are only forgotten: delete the key in Linear's settings to revoke it.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := cfg.CurrentProfile
			if len(args) == 1 {
				target = args[0]
			}
			if target == "" {
				return fmt.Errorf("no profile to remove; name one (see 'linear auth list')")
			}
			p, ok := cfg.Profiles[target]
			if !ok {
				return fmt.Errorf("profile %q not found", target)
			}
			if p.EffectiveAuthType() == config.AuthOAuth2 && !localOnly {
				tok := p.RefreshToken
				if tok == "" {
					tok = p.AccessToken
				}
				if err := auth.Revoke(cmd.Context(), tok); err != nil {
					return fmt.Errorf("revoking the OAuth login: %w (the login was kept; retry, or pass --local-only)", err)
				}
				info("Revoked the OAuth login at Linear")
			}
			if err := config.Update(func(latest *config.Config) error { return config.DeleteProfile(latest, target) }); err != nil {
				return err
			}
			info("Removed profile %q", target)
			if p.EffectiveAuthType() == config.AuthAPIKey {
				info("The API key itself still works until you delete it at %s", auth.APIKeySettings)
			}
			return nil
		},
	})
	c.Flags().BoolVar(&localOnly, "local-only", false, "Forget an OAuth login without revoking it at Linear")
	c.Annotations["writes-local"] = "true"
	return c
}

type authStatus struct {
	Profile   string `json:"profile,omitempty"`
	Source    string `json:"source"`
	AuthType  string `json:"auth_type"`
	Workspace string `json:"workspace"`
	URLKey    string `json:"workspace_url_key"`
	User      string `json:"user"`
	Email     string `json:"email"`
	UserID    string `json:"user_id"`
	Team      string `json:"default_team,omitempty"`
	Scopes    string `json:"scopes,omitempty"`
	Expires   string `json:"access_token_expires,omitempty"`
	ReadOnly  bool   `json:"read_only"`
}

func newAuthStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "status",
		Aliases: []string{"current", "whoami"},
		Short:   "Show which login is in use and check that it works",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			me, err := lc.Viewer()
			if err != nil {
				return err
			}
			org, err := lc.Organization()
			if err != nil {
				return err
			}
			st := authStatus{
				Profile: activeProfileName, Source: credentialSource(), AuthType: activeProfile.EffectiveAuthType(),
				Workspace: org.Name, URLKey: org.URLKey, User: me.DisplayName, Email: me.Email, UserID: me.ID,
				Team: activeProfile.Team, Scopes: activeProfile.Scopes, ReadOnly: readOnlyActive(),
			}
			if p, ok := cfg.Profiles[activeProfileName]; ok && p.TokenExpiry > 0 && st.Source == "profile" {
				st.Expires = time.Unix(p.TokenExpiry, 0).Format(time.RFC3339)
			}
			if machineOutput() {
				return render(st, nil)
			}
			w := os.Stdout
			kv(w, "Workspace", fmt.Sprintf("%s (%s)", st.Workspace, st.URLKey))
			kv(w, "User", fmt.Sprintf("%s <%s>", st.User, st.Email))
			kv(w, "Auth", st.AuthType+" via "+st.Source)
			kv(w, "Profile", st.Profile)
			kv(w, "Team", st.Team)
			kv(w, "Scopes", st.Scopes)
			kv(w, "Expires", st.Expires)
			if st.ReadOnly {
				kv(w, "Read-only", "yes")
			}
			return nil
		},
	}
}

func credentialSource() string {
	switch {
	case apiKeyFlag != "":
		return "--api-key flag"
	case os.Getenv("LINEAR_ACCESS_TOKEN") != "":
		return "LINEAR_ACCESS_TOKEN"
	case os.Getenv("LINEAR_API_KEY") != "":
		return "LINEAR_API_KEY"
	default:
		return "profile"
	}
}

func newAuthTokenCmd() *cobra.Command {
	var header bool
	c := &cobra.Command{
		Use:   "token",
		Short: "Print the API key or OAuth access token in use (for curl and scripts)",
		Long: `Print the credential the CLI would send, renewing an OAuth token first if it
is about to expire. --header prints the whole Authorization header value.

  curl -H "Authorization: $(linear auth token --header)" https://api.linear.app/graphql ...`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := lc.Viewer(); err != nil {
				return err
			}
			p := activeProfile
			if stored, ok := cfg.Profiles[activeProfileName]; ok && credentialSource() == "profile" {
				if latest, err := config.Load(); err == nil {
					stored = latest.Profiles[activeProfileName]
				}
				p = stored
			}
			if p.EffectiveAuthType() == config.AuthOAuth2 {
				if header {
					fmt.Println("Bearer " + p.AccessToken)
				} else {
					fmt.Println(p.AccessToken)
				}
				return nil
			}
			fmt.Println(p.APIKey)
			return nil
		},
	}
	c.Annotations = map[string]string{"secret-output": "true"}
	c.Flags().BoolVar(&header, "header", false, "Print the full Authorization header value")
	return c
}

func newWhoamiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show the authenticated user",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			me, err := lc.Viewer()
			if err != nil {
				return err
			}
			info("Authenticated with %s", lc.AuthDescription())
			return render(me, userTable)
		},
	}
}

var userTable = &output.TableDef{
	Headers: []string{"ID", "NAME", "EMAIL", "ACTIVE", "ADMIN"},
	RowFunc: func(item any) []string {
		u := toUser(item)
		return []string{u.ID, dash(u.DisplayName), dash(u.Email), fmt.Sprint(u.Active), fmt.Sprint(u.Admin)}
	},
}

func toUser(item any) client.User {
	switch v := item.(type) {
	case *client.User:
		return *v
	case client.User:
		return v
	}
	return client.User{}
}
