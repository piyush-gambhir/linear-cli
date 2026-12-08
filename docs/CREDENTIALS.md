# Authentication and configuration

## Which credential is used

For each command, the first of these that is set wins:

1. `--api-key <key>`
2. `LINEAR_ACCESS_TOKEN` (an OAuth access token from elsewhere; never refreshed)
3. `LINEAR_API_KEY`
4. The profile named by `--profile` or `LINEAR_PROFILE`
5. The current profile (`linear auth use <name>`)

`linear auth status` shows which one is in use.

## OAuth (browser login)

```bash
linear auth login            # OAuth when this build has a client id, else API key
linear auth login --type oauth
linear auth login --no-browser
```

The CLI opens `https://linear.app/oauth/authorize`. You pick the workspace and approve. Linear then
redirects the browser to `http://127.0.0.1:47655/oauth/callback`, where the CLI is listening.

- **No client secret.** The CLI is a public client: each login is proven with PKCE (S256). The
  client id is an identifier, not a secret.
- **Scopes:** `read,write` by default (`--scopes read,write,issues:create,...`). It never asks for `admin`
  unless you pass it. Webhooks need it: `linear auth login --scopes read,write,admin` (an API key has
  your full permissions and needs no scopes).
- **Renewal:** access tokens last about 24 hours and are renewed automatically with a rotating
  refresh token. A login unused for 30 days expires; run `linear auth login` again.
- **Parallel processes:** renewal happens under the config file lock, so several `linear` processes
  (e.g. agents in parallel) share one login. Exactly one of them renews it; the others reuse the result.
- **Logout** revokes the tokens at Linear (`--local-only` to just forget them). Logging in again to
  the same workspace revokes the previous OAuth login. You can also revoke it under Settings → Security
  & access → Authorized applications.

### Remote machines (SSH, containers)

Over SSH, or on Linux without a display, the CLI prints the link instead of opening a browser. You
can finish the login in either of two ways:

- **Paste:** open the link on your own computer and approve. The browser then fails to load
  `http://127.0.0.1:47655/oauth/callback?code=...`; copy that address and paste it at the `URL:` prompt.
  The code is single-use and worthless without the PKCE verifier held in the CLI's memory.
- **Forward the port:** connect with `ssh -L 47655:127.0.0.1:47655 <host>` and the redirect reaches the CLI.

### The OAuth application

Release builds embed the client id of the project's public OAuth app (set at build time from
`LINEAR_OAUTH_CLIENT_ID`). To use your own app instead, for example when your workspace requires admin
approval of third-party apps:

1. In Linear: Settings → API → OAuth applications → New. Set the redirect URI to
   `http://127.0.0.1:47655/oauth/callback`. Enable "Public" if people outside your workspace will log in.
2. `export LINEAR_OAUTH_CLIENT_ID=<client id>` (or pass `--client-id`), then run `linear auth login`.

A login remembers the client id it was made with, so later changes to the variable don't break it.
Building from source: `make build LINEAR_OAUTH_CLIENT_ID=<id>`.

## API keys

```bash
linear auth login --type api_key                  # prompts (hidden input)
linear auth login --api-key "$KEY" --default-team ENG
export LINEAR_API_KEY=lin_api_...                  # no login at all
```

Create keys at https://linear.app/settings/account/security. The CLI sends a key as
`Authorization: <key>`, with no "Bearer" prefix, as Linear requires. A key is only forgotten on logout.
Delete it in Linear to revoke it.

## Profiles

Each `linear auth login` adds a profile, so log in once per workspace (pick the workspace on Linear's
consent page; sign in to the other account in the browser first if it uses a different email).

```bash
linear auth list                 # * marks the current profile
linear auth use side-project     # by profile name, workspace name or account email
linear --profile acme issue mine # one command against another workspace (or LINEAR_PROFILE=acme)
linear auth rename acme work     # profiles keep their name when you log in again
linear auth status               # who, which workspace, how
linear auth status --all         # check every saved login; exits 1 if any is broken
linear auth token [--header]     # print the credential for curl
linear auth logout [name] [--local-only]
linear auth logout --all --yes
```

Naming: a profile is named after the workspace's URL key (`acme`). Logging in again as the same
account in the same workspace refreshes that profile, even after a rename. A different account in the
same workspace gets `acme-<user>` instead of replacing it. Removing the current profile makes the next
saved one current.

Profiles live in `~/.config/linear-cli/config.yaml` (or `$XDG_CONFIG_HOME/linear-cli/`), mode `0600`,
directory `0700`, with atomic writes and a lock file.

## Settings

```bash
linear config set team ENG          # default team for this profile
linear config set read_only true    # block all writes for this profile
linear config set output json       # default output format (all profiles)
linear config list
```

## Environment variables

| Variable | Meaning |
|---|---|
| `LINEAR_API_KEY` | API key; overrides profiles |
| `LINEAR_ACCESS_TOKEN` | OAuth access token; overrides profiles; not refreshed |
| `LINEAR_PROFILE` | Profile to use |
| `LINEAR_TEAM` | Default team key |
| `LINEAR_READ_ONLY` | `1` blocks writes |
| `LINEAR_NO_INPUT` | `1` disables prompts |
| `LINEAR_QUIET` | `1` hides informational stderr lines |
| `LINEAR_OAUTH_CLIENT_ID` | OAuth app for new logins |
| `LINEAR_NO_UPDATE_NOTIFIER` / `NO_UPDATE_NOTIFIER` | Disable the daily update notice |
| `LINEAR_NO_BUG_REPORTS` / `NO_BUG_REPORTS` | Turn off `report-bug` and the recording of failed commands |
| `LINEAR_API_URL` | GraphQL endpoint override (testing) |
