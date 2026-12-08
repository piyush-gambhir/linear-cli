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
  linear auth rename acme work
  linear auth status --all
  linear --profile work issue mine    # one command against another workspace
  linear auth logout`,
	}
	cmd.AddCommand(newAuthLoginCmd(), newAuthListCmd(), newAuthUseCmd(), newAuthRenameCmd(), newAuthLogoutCmd(), newAuthStatusCmd(), newAuthTokenCmd())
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
				case !canPrompt() && !stderrIsTerminal() && (noBrowser || auth.Headless()):
					return fmt.Errorf("no terminal or browser for an OAuth login; pass --api-key or set LINEAR_API_KEY")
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

			if u := strings.TrimSpace(os.Getenv("LINEAR_API_URL")); u != "" {
				profile.APIURL = u // the login belongs to that endpoint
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
				name = profileNameFor(org.Name, org.URLKey, me.Email)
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
			return printResult("logged in", map[string]any{"profile": name, "workspace": org.Name, "workspace_url_key": org.URLKey, "account": me.Email, "auth_type": profile.EffectiveAuthType(), "team": profile.Team})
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

// profileNameFor names a new login: the profile already saved for this
// workspace and account if there is one (so renamed profiles keep their name),
// else the workspace's URL key, made unique with the account's name when
// another account already uses it.
func profileNameFor(workspace, urlKey, email string) string {
	for _, n := range profileNames() {
		p := cfg.Profiles[n]
		if p.Workspace == workspace && strings.EqualFold(p.Account, email) {
			return n
		}
	}
	base := urlKey
	if base == "" {
		base = "default"
	}
	if p, ok := cfg.Profiles[base]; !ok || p.Account == "" || strings.EqualFold(p.Account, email) {
		return base
	}
	local := strings.ToLower(strings.SplitN(email, "@", 2)[0])
	name := base + "-" + local
	for i := 2; ; i++ {
		if _, taken := cfg.Profiles[name]; !taken {
			return name
		}
		name = fmt.Sprintf("%s-%s-%d", base, local, i)
	}
}

func profileNames() []string {
	names := make([]string, 0, len(cfg.Profiles))
	for n := range cfg.Profiles {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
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
		Use:     "use <profile>",
		Short:   "Switch the current login (by profile, workspace or account name)",
		Example: "  linear auth use acme\n  linear auth use \"Acme Inc\"",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := findProfile(args[0])
			if err != nil {
				return err
			}
			if err := config.Update(func(latest *config.Config) error { return config.SetCurrentProfile(latest, name) }); err != nil {
				return err
			}
			p := cfg.Profiles[name]
			info("Current profile is now %q (%s, %s)", name, dash(p.Workspace), dash(p.Account))
			return printResult("switched", map[string]any{"profile": name, "workspace": p.Workspace, "account": p.Account})
		},
	})
	c.Annotations["writes-local"] = "true"
	return c
}

func newAuthLogoutCmd() *cobra.Command {
	var localOnly, all, yes bool
	c := noClient(&cobra.Command{
		Use:   "logout [profile]",
		Short: "Remove a saved login, revoking its OAuth tokens",
		Long: `Remove a saved login (the current one by default). An OAuth login is revoked
at Linear first; if Linear cannot be reached the login is kept so you can retry.
--local-only forgets it without revoking (revoke it later in Linear's settings).
--all removes every saved login. API keys are only forgotten: delete the key in
Linear's settings to revoke it. Removing the current login makes another saved
login current.`,
		Example: "  linear auth logout\n  linear auth logout acme\n  linear auth logout --all --yes",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var targets []string
			switch {
			case all:
				if len(args) > 0 {
					return fmt.Errorf("pass a profile or --all, not both")
				}
				targets = profileNames()
				if len(targets) == 0 {
					return fmt.Errorf("no saved logins")
				}
				if err := confirm(fmt.Sprintf("Remove all %d saved logins (%s)?", len(targets), strings.Join(targets, ", ")), yes); err != nil {
					return err
				}
			case len(args) == 1:
				n, err := findProfile(args[0])
				if err != nil {
					return err
				}
				targets = []string{n}
			default:
				if cfg.CurrentProfile == "" {
					return fmt.Errorf("no profile to remove; name one (see 'linear auth list')")
				}
				targets = []string{cfg.CurrentProfile}
			}
			for _, target := range targets {
				if err := logoutProfile(cmd, target, localOnly); err != nil {
					return err
				}
			}
			var now string
			if err := config.Update(func(latest *config.Config) error {
				if latest.CurrentProfile == "" && len(latest.Profiles) > 0 {
					names := make([]string, 0, len(latest.Profiles))
					for n := range latest.Profiles {
						names = append(names, n)
					}
					sort.Strings(names)
					latest.CurrentProfile, now = names[0], names[0]
				}
				return nil
			}); err != nil {
				return err
			}
			if now != "" {
				info("Current profile is now %q", now)
			}
			return nil
		},
	})
	c.Flags().BoolVar(&localOnly, "local-only", false, "Forget an OAuth login without revoking it at Linear")
	c.Flags().BoolVar(&all, "all", false, "Remove every saved login")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt (with --all)")
	c.Annotations["writes-local"] = "true"
	return c
}

func logoutProfile(cmd *cobra.Command, target string, localOnly bool) error {
	p := cfg.Profiles[target]
	if p.EffectiveAuthType() == config.AuthOAuth2 && !localOnly {
		tok := p.RefreshToken
		if tok == "" {
			tok = p.AccessToken
		}
		if err := auth.Revoke(cmd.Context(), tok); err != nil {
			return fmt.Errorf("revoking the OAuth login %q: %w (the login was kept; retry, or pass --local-only)", target, err)
		}
		info("Revoked the OAuth login for %q at Linear", target)
	}
	if err := config.Update(func(latest *config.Config) error { return config.DeleteProfile(latest, target) }); err != nil {
		return err
	}
	info("Removed profile %q", target)
	if p.EffectiveAuthType() == config.AuthAPIKey {
		info("The API key itself still works until you delete it at %s", auth.APIKeySettings)
	}
	return nil
}

// findProfile matches a profile by name, then by workspace name or account
// (case-insensitive), and fails listing the choices when none or several match.
func findProfile(ref string) (string, error) {
	if _, ok := cfg.Profiles[ref]; ok {
		return ref, nil
	}
	var matches []string
	for _, n := range profileNames() {
		p := cfg.Profiles[n]
		if strings.EqualFold(n, ref) || strings.EqualFold(p.Workspace, ref) || strings.EqualFold(p.Account, ref) {
			matches = append(matches, n)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		if len(cfg.Profiles) == 0 {
			return "", fmt.Errorf("profile %q not found; no saved logins (run 'linear auth login')", ref)
		}
		return "", fmt.Errorf("profile %q not found; saved: %s", ref, strings.Join(profileNames(), ", "))
	default:
		return "", fmt.Errorf("%q matches several profiles (%s); use the profile name", ref, strings.Join(matches, ", "))
	}
}

func newAuthRenameCmd() *cobra.Command {
	c := noClient(&cobra.Command{
		Use:     "rename <profile> <new-name>",
		Short:   "Rename a saved login",
		Example: "  linear auth rename piyush-personal-workspace personal",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			from, err := findProfile(args[0])
			if err != nil {
				return err
			}
			to := strings.TrimSpace(args[1])
			if to == "" || strings.ContainsAny(to, " \t/") {
				return fmt.Errorf("invalid profile name %q (no spaces or slashes)", args[1])
			}
			if err := config.Update(func(latest *config.Config) error {
				p, ok := latest.Profiles[from]
				if !ok {
					return fmt.Errorf("profile %q not found", from)
				}
				if _, taken := latest.Profiles[to]; taken {
					return fmt.Errorf("a profile named %q already exists", to)
				}
				delete(latest.Profiles, from)
				latest.Profiles[to] = p
				if latest.CurrentProfile == from {
					latest.CurrentProfile = to
				}
				return nil
			}); err != nil {
				return err
			}
			info("Renamed profile %q to %q", from, to)
			return printResult("renamed", map[string]any{"from": from, "to": to})
		},
	})
	c.Annotations["writes-local"] = "true"
	return c
}

type profileCheck struct {
	Name      string `json:"name"`
	Current   bool   `json:"current"`
	OK        bool   `json:"ok"`
	AuthType  string `json:"auth_type"`
	Workspace string `json:"workspace,omitempty"`
	User      string `json:"user,omitempty"`
	Email     string `json:"email,omitempty"`
	Team      string `json:"team,omitempty"`
	Expires   string `json:"access_token_expires,omitempty"`
	Error     string `json:"error,omitempty"`
}

// authStatusAll checks every saved login against Linear.
func authStatusAll(cmd *cobra.Command) error {
	names := profileNames()
	if len(names) == 0 {
		info("No saved logins. Run 'linear auth login'.")
	}
	checks := []profileCheck{}
	failed := 0
	for _, n := range names {
		p := cfg.Profiles[n]
		pc := profileCheck{Name: n, Current: n == cfg.CurrentProfile, AuthType: p.EffectiveAuthType(), Team: p.Team,
			Workspace: p.Workspace, Email: p.Account}
		err := connect(cmd.Context(), p, n)
		if err == nil {
			err = func() error {
				me, err := lc.Viewer()
				if err != nil {
					return err
				}
				org, err := lc.Organization()
				if err != nil {
					return err
				}
				pc.Workspace, pc.User, pc.Email = org.Name, me.DisplayName, me.Email
				return nil
			}()
		}
		if err != nil {
			pc.Error = err.Error()
			failed++
		} else {
			pc.OK = true
		}
		if latest, lerr := config.Load(); lerr == nil {
			if lp, ok := latest.Profiles[n]; ok && lp.TokenExpiry > 0 {
				pc.Expires = time.Unix(lp.TokenExpiry, 0).Format(time.RFC3339)
			}
		}
		checks = append(checks, pc)
	}
	if err := render(checks, &output.TableDef{
		Headers: []string{"", "NAME", "STATUS", "WORKSPACE", "ACCOUNT", "AUTH", "TEAM"},
		RowFunc: func(item any) []string {
			c := item.(profileCheck)
			cur, status := "", "ok"
			if c.Current {
				cur = "*"
			}
			if !c.OK {
				status = "error: " + truncate(c.Error, 60)
			}
			return []string{cur, c.Name, status, dash(c.Workspace), dash(c.Email), c.AuthType, dash(c.Team)}
		},
	}); err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d saved logins failed; run 'linear auth login' again for them", failed, len(names))
	}
	return nil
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
	var all bool
	c := noClient(&cobra.Command{
		Use:     "status",
		Aliases: []string{"current", "whoami"},
		Short:   "Show which login is in use and check that it works (--all: every saved login)",
		Example: "  linear auth status\n  linear auth status --all",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if all {
				return authStatusAll(cmd)
			}
			profile, err := resolveProfile(cmd)
			if err != nil {
				return err
			}
			if err := connect(cmd.Context(), profile, activeProfileName); err != nil {
				return err
			}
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
	})
	c.Flags().BoolVar(&all, "all", false, "Check every saved login")
	return c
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
