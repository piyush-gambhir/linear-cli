# linear command reference

Generated from `linear --help` by `cli-go/scripts/gen-commands.sh`; do not edit by hand.

## linear

```text
A command-line interface for Linear (linear.app) over its GraphQL API.

Manage issues, comments, attachments, relations, projects, milestones, cycles,
teams, labels, documents, initiatives, views, notifications and webhooks from
the terminal. Designed for both humans and coding agents.

Quick start:
  linear auth login                    # log in with your browser (OAuth) or an API key
  linear issue mine                    # your open issues
  linear issue create -t "Fix login" --team ENG
  linear issue start                   # start the issue named in your git branch
  linear issue get ENG-123 -o json

Every list/get command supports -o json and -o yaml for machine-readable output.
Raw GraphQL: linear api 'query { viewer { id name } }'

Full command reference (for agents/LLMs): https://github.com/piyush-gambhir/linear-cli/blob/main/docs/llms.txt
Claude Code skill: https://github.com/piyush-gambhir/linear-cli/blob/main/linear/SKILL.md

Usage:
  linear [flags]
  linear [command]

Available Commands:
  api            Run a raw GraphQL query or mutation against Linear's API
  auth           Log in to Linear workspaces and manage saved logins
  commands       Offline command discovery for agents
  comment        Get, edit, resolve and delete comments (add them with 'linear issue comment')
  completion     Generate the autocompletion script for the specified shell
  config         Show or change settings of the current profile
  cycle          List cycles and their issues
  document       Manage documents
  help           Help about any command
  initiative     List and view initiatives
  issue          List, view, create and change issues
  label          Manage issue labels
  milestone      Manage project milestones
  notification   Read and triage your Linear inbox
  org            Show the workspace (organization)
  project        List, view, create and change projects
  project-update Read and post project status updates
  report-bug     Report a bug in this CLI to its maintainers (scrubbed GitHub issue)
  state          List workflow states
  status         Check connectivity, the login, and API rate-limit headroom
  team           List teams and their members
  update         Update linear to the latest release
  user           List and look up workspace users
  version        Print the CLI version
  view           List custom views and their issues
  webhook        Manage webhooks (admin)
  whoami         Show the authenticated user

Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
  -h, --help[=true|false]        help for linear
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear [command] --help" for more information about a command.
```

## linear api

```text
Run any GraphQL document against https://api.linear.app/graphql with your
login, and print the JSON response. The document comes from the argument,
a file (@query.graphql), or stdin (-).

Variables: --var key=value (numbers, true/false and null are typed; prefix
the value with : to force a string, e.g. --var id=:123), or --vars '{"json":1}'.

Mutations are blocked in read-only mode. A response with errors exits 1 and
still prints the data and errors.

--paginate <path> follows a connection's cursors (the query must take
$first: Int and $after: String) and prints the collected nodes as one array.

Schema reference: https://studio.apollographql.com/public/Linear-API/variant/current/schema/reference

Examples:
  linear api 'query { viewer { id name email } }'
  linear api 'query($id: String!) { issue(id: $id) { title state { name } } }' --var id=ENG-123
  linear api @query.graphql --vars '{"team":"ENG"}'
  linear api 'query($first: Int, $after: String) { issues(first: $first, after: $after) { nodes { identifier } pageInfo { hasNextPage endCursor } } }' --paginate issues --limit 500

Usage:
  linear api <query | @file | -> [flags]

Aliases:
  api, graphql, gql

Flags:
  -h, --help[=true|false]   help for api
      --limit int           With --paginate: stop after this many nodes (0 = all)
      --paginate string     Dot path to a connection to page through, e.g. issues or team.issues
  -f, --var stringArray     Variable key=value (repeatable)
      --vars string         Variables as a JSON object

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear auth

```text
Log in to Linear and manage saved logins (profiles), one per workspace.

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
  linear auth logout

Usage:
  linear auth [flags]
  linear auth [command]

Available Commands:
  list        List saved logins (current marked *)
  login       Log in to a Linear workspace and save it as a profile
  logout      Remove a saved login, revoking its OAuth tokens
  rename      Rename a saved login
  status      Show which login is in use and check that it works (--all: every saved login)
  token       Print the API key or OAuth access token in use (for curl and scripts)
  use         Switch the current login (by profile, workspace or account name)

Flags:
  -h, --help[=true|false]   help for auth

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear auth [command] --help" for more information about a command.
```

## linear auth list

```text
List saved logins (current marked *)

Usage:
  linear auth list [flags]

Aliases:
  list, ls

Flags:
  -h, --help[=true|false]   help for list

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear auth login

```text
Log in to a Linear workspace and save the login as a profile named after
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
  linear auth login --client-id <your app's id>      # your own OAuth app

Usage:
  linear auth login [flags]

Flags:
      --client-id string          OAuth application client id (default: built in, or LINEAR_OAUTH_CLIENT_ID)
      --client-secret string      OAuth client secret (only for apps that require one; PKCE needs none)
      --default-team string       Default team key to save with the profile
  -h, --help[=true|false]         help for login
      --name string               Profile name (default: the workspace's URL key)
      --no-browser[=true|false]   Print the OAuth link instead of opening a browser
      --port int                  Loopback port for the OAuth callback (must match the app's redirect URI) (default 47655)
      --scopes string             OAuth scopes, comma-separated: read, write, issues:create, comments:create, timeSchedule:write, admin (default "read,write")
      --type string               Login method: oauth (browser) or api_key; default oauth when available

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear auth logout

```text
Remove a saved login (the current one by default). An OAuth login is revoked
at Linear first; if Linear cannot be reached the login is kept so you can retry.
--local-only forgets it without revoking (revoke it later in Linear's settings).
--all removes every saved login. API keys are only forgotten: delete the key in
Linear's settings to revoke it. Removing the current login makes another saved
login current.

Usage:
  linear auth logout [profile] [flags]

Examples:
  linear auth logout
  linear auth logout acme
  linear auth logout --all --yes

Flags:
      --all[=true|false]          Remove every saved login
  -h, --help[=true|false]         help for logout
      --local-only[=true|false]   Forget an OAuth login without revoking it at Linear
  -y, --yes[=true|false]          Skip the confirmation prompt (with --all)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear auth rename

```text
Rename a saved login

Usage:
  linear auth rename <profile> <new-name> [flags]

Examples:
  linear auth rename piyush-personal-workspace personal

Flags:
  -h, --help[=true|false]   help for rename

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear auth status

```text
Show which login is in use and check that it works (--all: every saved login)

Usage:
  linear auth status [flags]

Aliases:
  status, current, whoami

Examples:
  linear auth status
  linear auth status --all

Flags:
      --all[=true|false]    Check every saved login
  -h, --help[=true|false]   help for status

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear auth token

```text
Print the credential the CLI would send, renewing an OAuth token first if it
is about to expire. --header prints the whole Authorization header value.

  curl -H "Authorization: $(linear auth token --header)" https://api.linear.app/graphql ...

Usage:
  linear auth token [flags]

Flags:
      --header[=true|false]   Print the full Authorization header value
  -h, --help[=true|false]     help for token

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear auth use

```text
Switch the current login (by profile, workspace or account name)

Usage:
  linear auth use <profile> [flags]

Examples:
  linear auth use acme
  linear auth use "Acme Inc"

Flags:
  -h, --help[=true|false]   help for use

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear commands

```text
Offline command discovery for agents

Usage:
  linear commands [flags]
  linear commands [command]

Available Commands:
  resolve     Show the command, effect and flags that arguments would run, without running them

Flags:
  -h, --help[=true|false]   help for commands

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear commands [command] --help" for more information about a command.
```

## linear commands resolve

```text
Show the command, effect and flags that arguments would run, without running them

Usage:
  linear commands resolve -- <arguments> [flags]

Examples:
  linear commands resolve -- issue get ENG-123
  linear commands resolve -- -o json issue delete ENG-123 --yes

Flags:
  -h, --help[=true|false]   help for resolve

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear comment

```text
Get, edit, resolve and delete comments (add them with 'linear issue comment')

Usage:
  linear comment [flags]
  linear comment [command]

Aliases:
  comment, comments

Available Commands:
  delete      Delete a comment
  get         Show a comment
  resolve     Resolve a comment thread
  unresolve   Unresolve a comment thread
  update      Replace a comment's body

Flags:
  -h, --help[=true|false]   help for comment

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear comment [command] --help" for more information about a command.
```

## linear comment delete

```text
Delete a comment

Usage:
  linear comment delete <comment-id> [flags]

Flags:
  -h, --help[=true|false]   help for delete
  -y, --yes[=true|false]    Skip the confirmation prompt

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear comment get

```text
Show a comment

Usage:
  linear comment get <comment-id> [flags]

Flags:
  -h, --help[=true|false]   help for get

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear comment resolve

```text
Resolve a comment thread

Usage:
  linear comment resolve <comment-id> [flags]

Flags:
  -h, --help[=true|false]   help for resolve

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear comment unresolve

```text
Unresolve a comment thread

Usage:
  linear comment unresolve <comment-id> [flags]

Flags:
  -h, --help[=true|false]   help for unresolve

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear comment update

```text
Replace a comment's body

Usage:
  linear comment update <comment-id> [flags]

Aliases:
  update, edit

Flags:
  -b, --body string         New text in Markdown ("-" reads stdin)
  -F, --body-file string    Read the new text from a file
  -h, --help[=true|false]   help for update

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear config

```text
Show or change settings. Keys:
  team       default team key for commands that need one (per profile)
  read_only  true blocks every write command (per profile; agent safety)
  output     default output format: table, json or yaml (all profiles)

Examples:
  linear config set team ENG
  linear config set read_only true
  linear config get team
  linear config list
  linear config path

Usage:
  linear config [flags]
  linear config [command]

Available Commands:
  get         Print one setting
  list        Show the settings of the current profile
  path        Print the config file path
  set         Change a setting (use "" to clear)

Flags:
  -h, --help[=true|false]   help for config

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear config [command] --help" for more information about a command.
```

## linear config get

```text
Print one setting

Usage:
  linear config get <key> [flags]

Flags:
  -h, --help[=true|false]   help for get

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear config list

```text
Show the settings of the current profile

Usage:
  linear config list [flags]

Flags:
  -h, --help[=true|false]   help for list

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear config path

```text
Print the config file path

Usage:
  linear config path [flags]

Flags:
  -h, --help[=true|false]   help for path

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear config set

```text
Change a setting (use "" to clear)

Usage:
  linear config set <key> <value> [flags]

Flags:
  -h, --help[=true|false]   help for set

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear cycle

```text
List cycles and their issues

Usage:
  linear cycle [flags]
  linear cycle [command]

Aliases:
  cycle, cycles, sprint

Available Commands:
  get         Show a cycle: current (default), next, previous, a number or id
  issues      List a cycle's issues (current cycle by default; includes done issues)
  list        List the default team's cycles, newest first

Flags:
  -h, --help[=true|false]   help for cycle

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear cycle [command] --help" for more information about a command.
```

## linear cycle get

```text
Show a cycle: current (default), next, previous, a number or id

Usage:
  linear cycle get [cycle] [flags]

Aliases:
  get, view, current

Flags:
  -h, --help[=true|false]   help for get

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear cycle issues

```text
List a cycle's issues (current cycle by default; includes done issues)

Usage:
  linear cycle issues [cycle] [flags]

Flags:
      --all[=true|false]            Fetch every page (ignores --limit)
  -a, --assignee string             Assignee: @me, email, name, or none
      --created-since string        Created since (24h, 7d, 2w, YYYY-MM-DD)
      --creator string              Creator: @me, email or name
      --filter string               Raw IssueFilter JSON merged into the filter (see Linear's GraphQL schema)
  -h, --help[=true|false]           help for issues
      --include-done[=true|false]   Include completed and canceled issues (excluded by default unless --state is given)
  -l, --label stringArray           Label name; repeatable (issues must have every label)
  -n, --limit int                   Maximum number of results (default 250)
      --mine[=true|false]           Only issues assigned to you (same as --assignee @me)
      --parent string               Only sub-issues of this issue
      --priority string             Priority: urgent, high, medium, low, none
  -p, --project string              Project name, id, slug or URL
  -s, --state stringArray           State name or type (triage, backlog, unstarted, started, completed, canceled); repeatable
      --updated-since string        Updated since (24h, 7d, 2w, YYYY-MM-DD)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear cycle list

```text
List the default team's cycles, newest first

Usage:
  linear cycle list [flags]

Aliases:
  list, ls

Flags:
      --all[=true|false]        Fetch every page (ignores --limit)
  -h, --help[=true|false]       help for list
  -n, --limit int               Maximum number of results (default 10)
      --past[=true|false]       Only past cycles
      --upcoming[=true|false]   Only future cycles

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear document

```text
Manage documents

Usage:
  linear document [flags]
  linear document [command]

Aliases:
  document, documents, doc, docs

Available Commands:
  create      Create a document (in a project, an issue, or the default team)
  delete      Move a document to the trash
  get         Show a document (prints Markdown)
  list        List documents (filter by --project or --query)
  update      Change a document's title or content

Flags:
  -h, --help[=true|false]   help for document

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear document [command] --help" for more information about a command.
```

## linear document create

```text
Create a document (in a project, an issue, or the default team)

Usage:
  linear document create [flags]

Flags:
      --content string        Content in Markdown ("-" reads stdin)
  -F, --content-file string   Read the content from a file
  -h, --help[=true|false]     help for create
      --icon string           Icon
      --issue string          Issue to put the document in (moves it on update)
  -p, --project string        Project to put the document in (moves it on update)
      --title string          Title

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear document delete

```text
Move a document to the trash

Usage:
  linear document delete <document-id> [flags]

Flags:
  -h, --help[=true|false]   help for delete
  -y, --yes[=true|false]    Skip the confirmation prompt

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear document get

```text
Show a document (prints Markdown)

Usage:
  linear document get <document-id> [flags]

Aliases:
  get, view

Flags:
  -h, --help[=true|false]   help for get

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear document list

```text
List documents (filter by --project or --query)

Usage:
  linear document list [flags]

Aliases:
  list, ls

Flags:
      --all[=true|false]    Fetch every page (ignores --limit)
  -h, --help[=true|false]   help for list
  -n, --limit int           Maximum number of results (default 50)
  -p, --project string      Only documents in this project
      --query string        Title contains

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear document update

```text
Change a document's title or content

Usage:
  linear document update <document-id> [flags]

Flags:
      --content string        Content in Markdown ("-" reads stdin)
  -F, --content-file string   Read the content from a file
  -h, --help[=true|false]     help for update
      --icon string           Icon
      --issue string          Issue to put the document in (moves it on update)
  -p, --project string        Project to put the document in (moves it on update)
      --title string          Title

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear initiative

```text
List and view initiatives

Usage:
  linear initiative [flags]
  linear initiative [command]

Aliases:
  initiative, initiatives

Available Commands:
  get         Show an initiative and its projects
  list        List initiatives

Flags:
  -h, --help[=true|false]   help for initiative

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear initiative [command] --help" for more information about a command.
```

## linear initiative get

```text
Show an initiative and its projects

Usage:
  linear initiative get <initiative-id> [flags]

Aliases:
  get, view

Flags:
  -h, --help[=true|false]   help for get

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear initiative list

```text
List initiatives

Usage:
  linear initiative list [flags]

Aliases:
  list, ls

Flags:
      --all[=true|false]                Fetch every page (ignores --limit)
  -h, --help[=true|false]               help for list
      --include-archived[=true|false]   Include archived initiatives
  -n, --limit int                       Maximum number of results (default 50)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue

```text
Work with Linear issues.

An issue argument can be an identifier (ENG-123), a Linear issue URL, a bare
number in the default team (123), or an id. Leave it out (or pass @git) to use
the issue named in the current git branch, e.g. "eng-123-fix-login".

Examples:
  linear issue mine
  linear issue list --team ENG --state "In Progress" --assignee @me
  linear issue search "login timeout"
  linear issue get ENG-123
  linear issue create -t "Fix login" -d "Steps..." --priority high --label bug
  linear issue update ENG-123 --state "In Review" --add-label needs-qa
  linear issue start                 # git branch's issue -> first "started" state
  linear issue comment ENG-123 -b "Shipped in #42"

Usage:
  linear issue [flags]
  linear issue [command]

Aliases:
  issue, issues, i

Available Commands:
  archive     Archive an issue
  assign      Assign an issue (@me, email, name, or none to unassign)
  attach      Upload files and attach them to an issue
  attachments List an issue's attachments and links
  backlog     Move an issue to its team's backlog state
  branch      Print the git branch name Linear suggests for an issue
  cancel      Move an issue to its team's canceled state
  comment     Add a comment to an issue (Markdown)
  comments    List an issue's comments, oldest first
  create      Create an issue
  delete      Move an issue to the trash (restorable for 30 days; --permanent skips the trash)
  detach      Delete an attachment (ids from 'linear issue attachments')
  done        Move an issue to its team's completed state
  get         Show an issue with its description, sub-issues, relations and attachments
  link        Attach a URL to an issue (GitHub PRs, Slack, Sentry, docs ... render richly)
  list        List issues (open issues in the default team unless filtered)
  mine        List open issues assigned to you, across all teams
  move        Change an issue's workflow state
  relate      Relate an issue to others (blocks, blocked by, related, duplicate of)
  relations   List an issue's relations in both directions
  search      Full-text search for issues
  start       Move an issue to its team's first started state
  subscribe   Subscribe to an issue's notifications
  unarchive   Unarchive an issue, or restore it from the trash
  unrelate    Remove an issue relation (ids from 'linear issue relations')
  unsubscribe Unsubscribe from an issue's notifications
  update      Change an issue's fields (only the flags you pass)
  url         Print an issue's URL

Flags:
  -h, --help[=true|false]   help for issue

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear issue [command] --help" for more information about a command.
```

## linear issue archive

```text
Archive an issue

Usage:
  linear issue archive <issue> [flags]

Flags:
  -h, --help[=true|false]   help for archive

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue assign

```text
Assign an issue (@me, email, name, or none to unassign)

Usage:
  linear issue assign [issue] <user> [flags]

Examples:
  linear issue assign ENG-123 @me
  linear issue assign ENG-123 jane@acme.com
  linear issue assign ENG-123 none

Flags:
  -h, --help[=true|false]   help for assign

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue attach

```text
Upload files to Linear (private to your workspace) and attach them to an
issue. Each file becomes an attachment titled with its file name (or --title
when attaching one file).

Examples:
  linear issue attach ENG-123 ./screenshot.png
  linear issue attach ENG-123 ./crash.log ./trace.json

Usage:
  linear issue attach <issue> <file>... [flags]

Flags:
  -h, --help[=true|false]   help for attach
      --title string        Attachment title (single file only)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue attachments

```text
List an issue's attachments and links

Usage:
  linear issue attachments [issue] [flags]

Flags:
  -h, --help[=true|false]   help for attachments

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue backlog

```text
Move an issue to its team's backlog state. Without an argument, uses the issue named in the current git branch.

Usage:
  linear issue backlog [issue] [flags]

Flags:
  -h, --help[=true|false]   help for backlog

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue branch

```text
Print the git branch name Linear suggests for an issue

Usage:
  linear issue branch [issue] [flags]

Flags:
  -h, --help[=true|false]   help for branch

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue cancel

```text
Move an issue to its team's canceled state. Without an argument, uses the issue named in the current git branch.

Usage:
  linear issue cancel [issue] [flags]

Flags:
  -h, --help[=true|false]   help for cancel

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue comment

```text
Add a comment. The body is Markdown, from -b, -F <file>, or stdin ("-b -").
--attach uploads files and links them in the comment (images inline).

Examples:
  linear issue comment ENG-123 -b "Fixed in #42"
  linear issue comment -b "Ready for review"          # git branch's issue
  linear issue comment ENG-123 -F notes.md --attach screenshot.png
  linear issue comment ENG-123 -b "Agreed" --reply-to <commentId>

Usage:
  linear issue comment [issue] [flags]

Flags:
      --attach stringArray   Upload a file and link it in the comment (repeatable)
  -b, --body string          Comment text in Markdown ("-" reads stdin)
  -F, --body-file string     Read the comment from a file ("-" for stdin)
  -h, --help[=true|false]    help for comment
      --reply-to string      Reply in the thread of this comment id

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue comments

```text
List an issue's comments, oldest first

Usage:
  linear issue comments [issue] [flags]

Flags:
      --all[=true|false]    Fetch every page (ignores --limit)
  -h, --help[=true|false]   help for comments
  -n, --limit int           Maximum number of results (default 50)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue create

```text
Create an issue in the default team (or --team). Names are resolved for you:
states, labels and cycles within the team, users by email or name, projects by
name. The description is Markdown.

Rerunning the same create is safe: if you created an issue with the same title
in the same team in the last 10 minutes, that issue is returned instead of a
second one. Pass --allow-duplicate to create it anyway.

Examples:
  linear issue create -t "Fix login" --team ENG
  linear issue create -t "Crash on save" -d "Steps:\n1. ..." --priority urgent --label bug -a @me
  git log -1 --format=%B | linear issue create -t "Follow-up" -F -
  linear issue create -t "Subtask" --parent ENG-120 --state started --cycle current

Usage:
  linear issue create [flags]

Flags:
      --allow-duplicate[=true|false]   Create even if you just created an issue with the same title
  -a, --assignee string                Assignee: @me, email, name (none to unassign)
      --cycle string                   Cycle: current, next, a number (none to remove)
  -d, --description string             Description in Markdown ("-" reads stdin)
  -F, --description-file string        Read the description from a file ("-" for stdin)
      --due string                     Due date YYYY-MM-DD (none to clear)
      --estimate float                 Estimate points
  -h, --help[=true|false]              help for create
  -l, --label stringArray              Label name (repeatable)
      --milestone string               Project milestone name (none to remove)
      --parent string                  Parent issue, making this a sub-issue (none to detach)
      --priority string                Priority: urgent, high, medium, low, none (or 0-4)
  -p, --project string                 Project name, id or URL (none to remove)
  -s, --state string                   Workflow state name or type (e.g. "In Progress", started)
  -t, --title string                   Title

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue delete

```text
Move an issue to the trash (restorable for 30 days; --permanent skips the trash)

Usage:
  linear issue delete <issue> [flags]

Flags:
  -h, --help[=true|false]        help for delete
      --permanent[=true|false]   Delete permanently instead of trashing (needs admin)
  -y, --yes[=true|false]         Skip the confirmation prompt

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue detach

```text
Delete an attachment (ids from 'linear issue attachments')

Usage:
  linear issue detach <attachment-id> [flags]

Flags:
  -h, --help[=true|false]   help for detach
  -y, --yes[=true|false]    Skip the confirmation prompt

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue done

```text
Move an issue to its team's completed state. Without an argument, uses the issue named in the current git branch.

Usage:
  linear issue done [issue] [flags]

Flags:
  -h, --help[=true|false]   help for done

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue get

```text
Show an issue. Without an argument, shows the issue named in the current git
branch. -o json returns the full issue (description, children, relations,
inverseRelations, attachments, subscribers; with --comments, comments too).

Examples:
  linear issue get ENG-123
  linear issue get                     # issue from the git branch
  linear issue get ENG-123 --comments 10 -o json

Usage:
  linear issue get [issue] [flags]

Aliases:
  get, view, show

Flags:
  -c, --comments int        Also show the first N comments
  -h, --help[=true|false]   help for get

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue link

```text
Attach a URL to an issue (GitHub PRs, Slack, Sentry, docs ... render richly)

Usage:
  linear issue link <issue> <url> [flags]

Examples:
  linear issue link ENG-123 https://github.com/acme/app/pull/42
  linear issue link ENG-123 https://docs.acme.com/spec --title "Spec"

Flags:
  -h, --help[=true|false]   help for link
      --title string        Link title

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue list

```text
List issues (open issues in the default team unless filtered).

Completed and canceled issues are left out unless you pass --state or
--include-done. With a default team (--team, LINEAR_TEAM, or 'linear config
set team'), list shows that team; --all-teams lists every team.

Examples:
  linear issue list --team ENG
  linear issue list --assignee @me --state started -o json
  linear issue list --label bug --label regression --priority urgent
  linear issue list --project "Mobile launch" --include-done --all
  linear issue list --cycle current --team ENG
  linear issue list --updated-since 7d --order-by updated

Usage:
  linear issue list [flags]

Aliases:
  list, ls

Flags:
      --all[=true|false]                Fetch every page (ignores --limit)
      --all-teams[=true|false]          Ignore the default team and list across all teams
  -a, --assignee string                 Assignee: @me, email, name, or none
      --created-since string            Created since (24h, 7d, 2w, YYYY-MM-DD)
      --creator string                  Creator: @me, email or name
      --cycle string                    Cycle: current, next, previous, a number, or id (needs a team)
      --filter string                   Raw IssueFilter JSON merged into the filter (see Linear's GraphQL schema)
  -h, --help[=true|false]               help for list
      --include-archived[=true|false]   Include archived issues
      --include-done[=true|false]       Include completed and canceled issues (excluded by default unless --state is given)
  -l, --label stringArray               Label name; repeatable (issues must have every label)
  -n, --limit int                       Maximum number of results (default 50)
      --mine[=true|false]               Only issues assigned to you (same as --assignee @me)
      --order-by string                 Sort by: updated or created (newest first) (default "updated")
      --parent string                   Only sub-issues of this issue
      --priority string                 Priority: urgent, high, medium, low, none
  -p, --project string                  Project name, id, slug or URL
  -s, --state stringArray               State name or type (triage, backlog, unstarted, started, completed, canceled); repeatable
      --updated-since string            Updated since (24h, 7d, 2w, YYYY-MM-DD)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue mine

```text
List open issues assigned to you, across all teams.

Completed and canceled issues are left out unless you pass --state or
--include-done. With a default team (--team, LINEAR_TEAM, or 'linear config
set team'), list shows that team; --all-teams lists every team.

Examples:
  linear issue list --team ENG
  linear issue list --assignee @me --state started -o json
  linear issue list --label bug --label regression --priority urgent
  linear issue list --project "Mobile launch" --include-done --all
  linear issue list --cycle current --team ENG
  linear issue list --updated-since 7d --order-by updated

Usage:
  linear issue mine [flags]

Flags:
      --all[=true|false]                Fetch every page (ignores --limit)
  -a, --assignee string                 Assignee: @me, email, name, or none
      --created-since string            Created since (24h, 7d, 2w, YYYY-MM-DD)
      --creator string                  Creator: @me, email or name
      --cycle string                    Cycle: current, next, previous, a number, or id (needs a team)
      --filter string                   Raw IssueFilter JSON merged into the filter (see Linear's GraphQL schema)
  -h, --help[=true|false]               help for mine
      --include-archived[=true|false]   Include archived issues
      --include-done[=true|false]       Include completed and canceled issues (excluded by default unless --state is given)
  -l, --label stringArray               Label name; repeatable (issues must have every label)
  -n, --limit int                       Maximum number of results (default 50)
      --mine[=true|false]               Only issues assigned to you (same as --assignee @me)
      --order-by string                 Sort by: updated or created (newest first) (default "updated")
      --parent string                   Only sub-issues of this issue
      --priority string                 Priority: urgent, high, medium, low, none
  -p, --project string                  Project name, id, slug or URL
  -s, --state stringArray               State name or type (triage, backlog, unstarted, started, completed, canceled); repeatable
      --updated-since string            Updated since (24h, 7d, 2w, YYYY-MM-DD)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue move

```text
Move an issue to a workflow state by name ("In Review") or type (started,
completed, ...). With one argument, moves the git branch's issue.

Examples:
  linear issue move ENG-123 "In Review"
  linear issue move done

Usage:
  linear issue move [issue] <state> [flags]

Aliases:
  move, status, transition

Flags:
  -h, --help[=true|false]   help for move

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue relate

```text
Relate an issue to others (blocks, blocked by, related, duplicate of)

Usage:
  linear issue relate <issue> [flags]

Examples:
  linear issue relate ENG-1 --blocks ENG-2
  linear issue relate ENG-1 --blocked-by ENG-3 --related ENG-4
  linear issue relate ENG-5 --duplicate-of ENG-1

Flags:
      --blocked-by stringArray     Issue that blocks this one (repeatable)
      --blocks stringArray         Issue that this one blocks (repeatable)
      --duplicate-of stringArray   Mark this issue a duplicate of another
  -h, --help[=true|false]          help for relate
      --related stringArray        Related issue (repeatable)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue relations

```text
List an issue's relations in both directions

Usage:
  linear issue relations [issue] [flags]

Flags:
  -h, --help[=true|false]   help for relations

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue search

```text
Search issues by text (title, description, and optionally comments).
Searches every team unless --team is given. Filters from 'issue list' narrow
the results; unlike list, done issues are included unless you pass --state.

Examples:
  linear issue search "login timeout"
  linear issue search "oauth" --team ENG --include-comments -o json

Usage:
  linear issue search <text> [flags]

Flags:
      --all[=true|false]                Fetch every page (ignores --limit)
  -a, --assignee string                 Assignee: @me, email, name, or none
      --created-since string            Created since (24h, 7d, 2w, YYYY-MM-DD)
      --creator string                  Creator: @me, email or name
      --cycle string                    Cycle: current, next, previous, a number, or id (needs a team)
      --filter string                   Raw IssueFilter JSON merged into the filter (see Linear's GraphQL schema)
  -h, --help[=true|false]               help for search
      --include-archived[=true|false]   Include archived issues
      --include-comments[=true|false]   Also match comment text
      --include-done[=true|false]       Include completed and canceled issues (excluded by default unless --state is given)
  -l, --label stringArray               Label name; repeatable (issues must have every label)
  -n, --limit int                       Maximum number of results (default 25)
      --mine[=true|false]               Only issues assigned to you (same as --assignee @me)
      --parent string                   Only sub-issues of this issue
      --priority string                 Priority: urgent, high, medium, low, none
  -p, --project string                  Project name, id, slug or URL
  -s, --state stringArray               State name or type (triage, backlog, unstarted, started, completed, canceled); repeatable
      --updated-since string            Updated since (24h, 7d, 2w, YYYY-MM-DD)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue start

```text
Move an issue to its team's first started state. Without an argument, uses the issue named in the current git branch.

Usage:
  linear issue start [issue] [flags]

Flags:
      --assign[=true|false]   Also assign the issue to yourself
  -h, --help[=true|false]     help for start

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue subscribe

```text
Subscribe to an issue's notifications

Usage:
  linear issue subscribe [issue] [flags]

Flags:
  -h, --help[=true|false]   help for subscribe
      --user string         Subscribe someone else (email or name) instead of you

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue unarchive

```text
Unarchive an issue, or restore it from the trash

Usage:
  linear issue unarchive <issue> [flags]

Aliases:
  unarchive, restore

Flags:
  -h, --help[=true|false]   help for unarchive

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue unrelate

```text
Remove an issue relation (ids from 'linear issue relations')

Usage:
  linear issue unrelate <relation-id> [flags]

Flags:
  -h, --help[=true|false]   help for unrelate

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue unsubscribe

```text
Unsubscribe from an issue's notifications

Usage:
  linear issue unsubscribe [issue] [flags]

Flags:
  -h, --help[=true|false]   help for unsubscribe
      --user string         Subscribe someone else (email or name) instead of you

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue update

```text
Change only the fields you pass. Use "none" to clear assignee, project,
milestone, cycle, parent or due date.

Examples:
  linear issue update ENG-123 --state "In Review" --assignee jane@acme.com
  linear issue update ENG-123 --add-label needs-qa --remove-label wip
  linear issue update ENG-123 --priority high --due 2026-12-31 --cycle next
  linear issue update ENG-123 -F notes.md          # replace the description
  linear issue update ENG-123 --move-to-team OPS

Usage:
  linear issue update [issue] [flags]

Aliases:
  update, edit

Flags:
      --add-label stringArray      Add a label (repeatable)
  -a, --assignee string            Assignee: @me, email, name (none to unassign)
      --cycle string               Cycle: current, next, a number (none to remove)
  -d, --description string         Description in Markdown ("-" reads stdin)
  -F, --description-file string    Read the description from a file ("-" for stdin)
      --due string                 Due date YYYY-MM-DD (none to clear)
      --estimate float             Estimate points
  -h, --help[=true|false]          help for update
  -l, --label stringArray          Replace all labels with these (repeatable)
      --milestone string           Project milestone name (none to remove)
      --move-to-team string        Move the issue to another team
      --parent string              Parent issue, making this a sub-issue (none to detach)
      --priority string            Priority: urgent, high, medium, low, none (or 0-4)
  -p, --project string             Project name, id or URL (none to remove)
      --remove-label stringArray   Remove a label (repeatable)
  -s, --state string               Workflow state name or type (e.g. "In Progress", started)
  -t, --title string               Title

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear issue url

```text
Print an issue's URL

Usage:
  linear issue url [issue] [flags]

Flags:
  -h, --help[=true|false]   help for url

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear label

```text
Manage issue labels

Usage:
  linear label [flags]
  linear label [command]

Aliases:
  label, labels

Available Commands:
  create      Create a label in the default team (or --workspace)
  delete      Delete a label
  list        List workspace labels and the default team's labels
  update      Rename or recolor a label

Flags:
  -h, --help[=true|false]   help for label

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear label [command] --help" for more information about a command.
```

## linear label create

```text
Create a label in the default team (or --workspace)

Usage:
  linear label create <name> [flags]

Examples:
  linear label create regression --color '#EB5757' --team ENG
  linear label create customer --workspace

Flags:
      --color string             Hex color, e.g. #EB5757
      --description string       Description
      --group string             Label group (parent) name or id
  -h, --help[=true|false]        help for create
      --workspace[=true|false]   Create a workspace-wide label instead of a team label

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear label delete

```text
Delete a label

Usage:
  linear label delete <label-id> [flags]

Flags:
  -h, --help[=true|false]   help for delete
  -y, --yes[=true|false]    Skip the confirmation prompt

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear label list

```text
List workspace labels and the default team's labels

Usage:
  linear label list [flags]

Aliases:
  list, ls

Flags:
  -h, --help[=true|false]             help for list
      --team-only[=true|false]        Only the team's own labels
      --workspace-only[=true|false]   Only workspace-wide labels

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear label update

```text
Rename or recolor a label

Usage:
  linear label update <label-id> [flags]

Flags:
      --color string         New hex color
      --description string   New description
  -h, --help[=true|false]    help for update
      --name string          New name

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear milestone

```text
Manage project milestones

Usage:
  linear milestone [flags]
  linear milestone [command]

Aliases:
  milestone, milestones

Available Commands:
  create      Create a milestone in a project
  delete      Delete a milestone
  list        List a project's milestones
  update      Change a milestone

Flags:
  -h, --help[=true|false]   help for milestone

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear milestone [command] --help" for more information about a command.
```

## linear milestone create

```text
Create a milestone in a project

Usage:
  linear milestone create [flags]

Examples:
  linear milestone create -p "API v2" --name Beta --target 2027-02-01

Flags:
      --description string   Description (Markdown)
  -h, --help[=true|false]    help for create
      --name string          Name (required)
  -p, --project string       Project name, id or URL (required)
      --target string        Target date YYYY-MM-DD

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear milestone delete

```text
Delete a milestone

Usage:
  linear milestone delete <milestone-id> [flags]

Flags:
  -h, --help[=true|false]   help for delete
  -y, --yes[=true|false]    Skip the confirmation prompt

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear milestone list

```text
List a project's milestones

Usage:
  linear milestone list [flags]

Aliases:
  list, ls

Flags:
  -h, --help[=true|false]   help for list
  -p, --project string      Project name, id or URL (required)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear milestone update

```text
Change a milestone

Usage:
  linear milestone update <milestone-id> [flags]

Flags:
      --description string   New description
  -h, --help[=true|false]    help for update
      --name string          New name
      --target string        New target date YYYY-MM-DD (none to clear)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear notification

```text
Read and triage your Linear inbox

Usage:
  linear notification [flags]
  linear notification [command]

Aliases:
  notification, notifications, inbox

Available Commands:
  archive     Archive notifications
  list        List your inbox notifications, newest first
  read        Mark notifications read
  unread      Mark notifications unread

Flags:
  -h, --help[=true|false]   help for notification

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear notification [command] --help" for more information about a command.
```

## linear notification archive

```text
Archive notifications

Usage:
  linear notification archive <notification-id>... [flags]

Flags:
  -h, --help[=true|false]   help for archive

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear notification list

```text
List your inbox notifications, newest first

Usage:
  linear notification list [flags]

Aliases:
  list, ls

Flags:
      --all[=true|false]                Fetch every page (ignores --limit)
  -h, --help[=true|false]               help for list
      --include-archived[=true|false]   Include archived notifications
  -n, --limit int                       Maximum number of results (default 30)
      --unread[=true|false]             Only unread notifications

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear notification read

```text
Mark notifications read

Usage:
  linear notification read <notification-id>... [flags]

Flags:
  -h, --help[=true|false]   help for read

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear notification unread

```text
Mark notifications unread

Usage:
  linear notification unread <notification-id>... [flags]

Flags:
  -h, --help[=true|false]   help for unread

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear org

```text
Show the workspace (organization)

Usage:
  linear org [flags]

Aliases:
  org, workspace

Flags:
  -h, --help[=true|false]   help for org

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear project

```text
List, view, create and change projects

Usage:
  linear project [flags]
  linear project [command]

Aliases:
  project, projects

Available Commands:
  archive     Archive a project
  create      Create a project
  delete      Move a project to the trash
  get         Show a project (name, id, slug or URL)
  issues      List a project's issues (open ones unless --include-done)
  list        List projects (filter by --team, --status, --lead)
  statuses    List the workspace's project statuses (for --status)
  unarchive   Unarchive a project
  update      Change a project's fields (only the flags you pass)

Flags:
  -h, --help[=true|false]   help for project

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear project [command] --help" for more information about a command.
```

## linear project archive

```text
Archive a project

Usage:
  linear project archive <project> [flags]

Flags:
  -h, --help[=true|false]   help for archive

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear project create

```text
Create a project

Usage:
  linear project create [flags]

Examples:
  linear project create --name "API v2" --team ENG --lead @me --target 2027-03-31
  linear project create --name "Launch" --team APP --team WEB --content-file brief.md

Flags:
      --color string          Hex color
      --content string        Overview in Markdown ("-" reads stdin)
      --content-file string   Read the overview from a file
      --description string    Short summary
  -h, --help[=true|false]     help for create
      --icon string           Icon name or emoji
      --lead string           Lead: @me, email or name (none to clear)
      --member stringArray    Member: email or name (repeatable; replaces the set)
      --name string           Name
      --priority string       Priority: urgent, high, medium, low, none
      --start string          Start date YYYY-MM-DD (none to clear)
      --status string         Status name or type (backlog, planned, started, paused, completed, canceled)
      --target string         Target date YYYY-MM-DD (none to clear)
      --teams stringArray     Team key (repeatable; replaces the set on update). Defaults to the default team on create

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear project delete

```text
Move a project to the trash

Usage:
  linear project delete <project-id> [flags]

Flags:
  -h, --help[=true|false]   help for delete
  -y, --yes[=true|false]    Skip the confirmation prompt

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear project get

```text
Show a project (name, id, slug or URL)

Usage:
  linear project get <project> [flags]

Aliases:
  get, view

Flags:
  -h, --help[=true|false]   help for get

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear project issues

```text
List a project's issues (open ones unless --include-done)

Usage:
  linear project issues <project> [flags]

Flags:
      --all[=true|false]            Fetch every page (ignores --limit)
  -a, --assignee string             Assignee: @me, email, name, or none
      --created-since string        Created since (24h, 7d, 2w, YYYY-MM-DD)
      --creator string              Creator: @me, email or name
      --cycle string                Cycle: current, next, previous, a number, or id (needs a team)
      --filter string               Raw IssueFilter JSON merged into the filter (see Linear's GraphQL schema)
  -h, --help[=true|false]           help for issues
      --include-done[=true|false]   Include completed and canceled issues (excluded by default unless --state is given)
  -l, --label stringArray           Label name; repeatable (issues must have every label)
  -n, --limit int                   Maximum number of results (default 250)
      --mine[=true|false]           Only issues assigned to you (same as --assignee @me)
      --parent string               Only sub-issues of this issue
      --priority string             Priority: urgent, high, medium, low, none
  -s, --state stringArray           State name or type (triage, backlog, unstarted, started, completed, canceled); repeatable
      --updated-since string        Updated since (24h, 7d, 2w, YYYY-MM-DD)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear project list

```text
List projects (filter by --team, --status, --lead)

Usage:
  linear project list [flags]

Aliases:
  list, ls

Flags:
      --all[=true|false]                Fetch every page (ignores --limit)
  -h, --help[=true|false]               help for list
      --include-archived[=true|false]   Include archived projects
      --lead string                     Lead: @me, email or name
  -n, --limit int                       Maximum number of results (default 50)
      --mine[=true|false]               Only projects you lead
      --status string                   Status name or type (backlog, planned, started, paused, completed, canceled)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear project statuses

```text
List the workspace's project statuses (for --status)

Usage:
  linear project statuses [flags]

Flags:
  -h, --help[=true|false]   help for statuses

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear project unarchive

```text
Unarchive a project

Usage:
  linear project unarchive <project> [flags]

Flags:
  -h, --help[=true|false]   help for unarchive

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear project update

```text
Change a project's fields (only the flags you pass)

Usage:
  linear project update <project> [flags]

Examples:
  linear project update "API v2" --status started --target 2027-04-15
  linear project update api-v2-8c1e5f0e9d1a --content-file brief.md

Flags:
      --color string          Hex color
      --content string        Overview in Markdown ("-" reads stdin)
      --content-file string   Read the overview from a file
      --description string    Short summary
  -h, --help[=true|false]     help for update
      --icon string           Icon name or emoji
      --lead string           Lead: @me, email or name (none to clear)
      --member stringArray    Member: email or name (repeatable; replaces the set)
      --name string           Name
      --priority string       Priority: urgent, high, medium, low, none
      --start string          Start date YYYY-MM-DD (none to clear)
      --status string         Status name or type (backlog, planned, started, paused, completed, canceled)
      --target string         Target date YYYY-MM-DD (none to clear)
      --teams stringArray     Team key (repeatable; replaces the set on update). Defaults to the default team on create

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear project-update

```text
Read and post project status updates

Usage:
  linear project-update [flags]
  linear project-update [command]

Aliases:
  project-update, project-updates, pu

Available Commands:
  create      Post a status update on a project
  list        List a project's status updates, newest first

Flags:
  -h, --help[=true|false]   help for project-update

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear project-update [command] --help" for more information about a command.
```

## linear project-update create

```text
Post a status update on a project

Usage:
  linear project-update create <project> [flags]

Examples:
  linear project-update create "API v2" --health atRisk -b "Blocked on auth review"

Flags:
  -b, --body string         Update text in Markdown ("-" reads stdin)
  -F, --body-file string    Read the update from a file
      --health string       onTrack, atRisk or offTrack
  -h, --help[=true|false]   help for create

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear project-update list

```text
List a project's status updates, newest first

Usage:
  linear project-update list <project> [flags]

Aliases:
  list, ls

Flags:
      --all[=true|false]    Fetch every page (ignores --limit)
  -h, --help[=true|false]   help for list
  -n, --limit int           Maximum number of results (default 10)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear report-bug

```text
Report a bug in this CLI as a GitHub issue on piyush-gambhir/linear-cli.

Use it when the CLI itself misbehaves: a crash, wrong or missing output, a
confusing error, a flag that does not work, or a missing feature you needed.
Not for login problems, typos, permission errors or Linear outages.

The last failed linear command (if it failed in the last 15 minutes) is
attached automatically. Everything is scrubbed before it leaves your machine:
the command keeps only its words and flag names, and tokens, emails, URLs,
hosts, IPs, ids, issue keys and quoted text are removed from the error and from
your title and description, as are the values you typed if the server echoes
them back. The report includes the CLI version, OS and auth method, never your
workspace or account.

Reports are public. To turn reporting off, set NO_BUG_REPORTS=1 (every CLI by
this author) or LINEAR_NO_BUG_REPORTS=1 (this one): nothing is recorded and
report-bug refuses to file.

Filed with the GitHub CLI (gh) when it is installed and signed in; an open
report with the same title gets a comment instead of a duplicate. Without gh,
a prefilled link to open the issue is printed. At most 5 reports a day.

Usage:
  linear report-bug [flags]

Aliases:
  report-bug, bug, report

Examples:
  linear report-bug -t "issue create ignores --milestone" -d "Created an issue with --milestone M1; it had no milestone"
  linear report-bug -t "crash on issue list --filter" --dry-run

Flags:
  -d, --description string     What you ran, what you expected, what happened instead
      --dry-run[=true|false]   Show the report without filing it
  -h, --help[=true|false]      help for report-bug
      --last[=true|false]      Attach the last failed command even if it is older than 15 minutes
      --no-last[=true|false]   Do not attach the last failed command
  -t, --title string           One line: what broke (required)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear state

```text
List workflow states

Usage:
  linear state [flags]
  linear state [command]

Aliases:
  state, states

Available Commands:
  list        List a team's workflow states in board order

Flags:
  -h, --help[=true|false]   help for state

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear state [command] --help" for more information about a command.
```

## linear state list

```text
List a team's workflow states in board order

Usage:
  linear state list [flags]

Aliases:
  list, ls

Flags:
  -h, --help[=true|false]   help for list

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear status

```text
Check connectivity, the login, and API rate-limit headroom

Usage:
  linear status [flags]

Flags:
  -h, --help[=true|false]   help for status

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear team

```text
List teams and their members

Usage:
  linear team [flags]
  linear team [command]

Aliases:
  team, teams

Available Commands:
  get         Show a team (default team if omitted)
  list        List teams you can see
  members     List a team's members

Flags:
  -h, --help[=true|false]   help for team

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear team [command] --help" for more information about a command.
```

## linear team get

```text
Show a team (default team if omitted)

Usage:
  linear team get [team] [flags]

Aliases:
  get, view

Flags:
  -h, --help[=true|false]   help for get

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear team list

```text
List teams you can see

Usage:
  linear team list [flags]

Aliases:
  list, ls

Flags:
  -h, --help[=true|false]               help for list
      --include-archived[=true|false]   Include archived teams

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear team members

```text
List a team's members

Usage:
  linear team members [team] [flags]

Flags:
      --all[=true|false]    Fetch every page (ignores --limit)
  -h, --help[=true|false]   help for members
  -n, --limit int           Maximum number of results (default 250)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear update

```text
Update linear to the latest GitHub release, on macOS, Linux, and Windows.

linear update downloads the release archive for this OS and architecture,
verifies its SHA-256 against the release's checksums.txt, and atomically
replaces the running binary (on Windows the old linear.exe is renamed to
linear.exe.old and deleted on a later run). If the binary's directory is not
writable, nothing changes: re-run with sudo, or reinstall with the install
script into a directory you can write to. A binary built from source into a Go
bin directory is not replaced; update the checkout instead:
  git pull && make install (in your linear-cli/cli-go checkout)

It asks "Update now? [Y/n]" when stdin is a terminal. --yes skips the prompt;
under --no-input, pass --yes. --read-only blocks installing but not --check.

--check only reports the current and latest versions (-o json for
current_version, latest_version, update_available, release_url, and
install_method) and exits 0 whether or not an update is available.

Update notice: in an interactive terminal, linear checks GitHub for a new release
at most once a day in the background and, when one exists, prints a short
notice on stderr after the command's output (once per version per day). Only
the command that starts the day's check waits for it, for at most one second.
It never runs when stderr is not a terminal, when CI is set, or with --quiet.
Turn it off with LINEAR_NO_UPDATE_NOTIFIER=1 or NO_UPDATE_NOTIFIER=1.

Examples:
  linear update --check
  linear update --check -o json
  linear update
  linear update --yes

Usage:
  linear update [flags]

Flags:
      --check[=true|false]   Only report whether an update is available; install nothing
  -h, --help[=true|false]    help for update
  -y, --yes[=true|false]     Install without the confirmation prompt

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear user

```text
List and look up workspace users

Usage:
  linear user [flags]
  linear user [command]

Aliases:
  user, users

Available Commands:
  get         Show a user (@me, email, name or id)
  list        List users (filter with --query)

Flags:
  -h, --help[=true|false]   help for user

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear user [command] --help" for more information about a command.
```

## linear user get

```text
Show a user (@me, email, name or id)

Usage:
  linear user get <user> [flags]

Flags:
  -h, --help[=true|false]   help for get

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear user list

```text
List users (filter with --query)

Usage:
  linear user list [flags]

Aliases:
  list, ls

Flags:
      --all[=true|false]                Fetch every page (ignores --limit)
  -h, --help[=true|false]               help for list
      --include-disabled[=true|false]   Include deactivated users
  -n, --limit int                       Maximum number of results (default 250)
      --query string                    Match name, display name or email

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear version

```text
Print the CLI version, commit, and build time.

When a release check from the last 24 hours is cached (see "linear update --help"),
two more lines report the latest release and whether an update is available.
linear version never contacts the network.

Usage:
  linear version [flags]

Flags:
  -h, --help[=true|false]   help for version

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear view

```text
List custom views and their issues

Usage:
  linear view [flags]
  linear view [command]

Aliases:
  view, views

Available Commands:
  issues      List the issues a custom view shows
  list        List custom views

Flags:
  -h, --help[=true|false]   help for view

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear view [command] --help" for more information about a command.
```

## linear view issues

```text
List the issues a custom view shows

Usage:
  linear view issues <view-id> [flags]

Flags:
      --all[=true|false]    Fetch every page (ignores --limit)
  -h, --help[=true|false]   help for issues
  -n, --limit int           Maximum number of results (default 100)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear view list

```text
List custom views

Usage:
  linear view list [flags]

Aliases:
  list, ls

Flags:
  -h, --help[=true|false]   help for list

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear webhook

```text
Manage webhooks. Needs a workspace admin, and Linear's admin scope: an API key,
or an OAuth login made with 'linear auth login --scopes read,write,admin'.

Linear signs each delivery with the Linear-Signature header:
a hex HMAC-SHA256 of the raw body keyed with the webhook's secret.

Resource types: Attachment, Comment, Customer, CustomerNeed, Cycle, Document,
Initiative, InitiativeUpdate, Issue, IssueLabel, IssueSLA, Project,
ProjectLabel, ProjectUpdate, Reaction, Release, ReleaseNote, User.

Usage:
  linear webhook [flags]
  linear webhook [command]

Aliases:
  webhook, webhooks

Available Commands:
  create      Create a webhook for a team (--team) or all public teams
  delete      Delete a webhook
  get         Show a webhook
  list        List webhooks
  update      Change a webhook (url, label, resources, enabled)

Flags:
  -h, --help[=true|false]   help for webhook

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr

Use "linear webhook [command] --help" for more information about a command.
```

## linear webhook create

```text
Create a webhook for a team (--team) or all public teams

Usage:
  linear webhook create [flags]

Examples:
  linear webhook create --url https://example.com/hooks/linear --resource Issue --resource Comment --team ENG
  linear webhook create --url https://example.com/hook --resource Project --all-public-teams

Flags:
      --all-public-teams[=true|false]   Receive events from all public teams
      --disabled[=true|false]           Create it paused
  -h, --help[=true|false]               help for create
      --label string                    Label
      --resource stringArray            Resource type to receive (repeatable, required)
      --secret string                   Signing secret (generated if omitted)
      --url string                      HTTPS endpoint (required)

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear webhook delete

```text
Delete a webhook

Usage:
  linear webhook delete <webhook-id> [flags]

Flags:
  -h, --help[=true|false]   help for delete
  -y, --yes[=true|false]    Skip the confirmation prompt

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear webhook get

```text
Show a webhook

Usage:
  linear webhook get <webhook-id> [flags]

Flags:
  -h, --help[=true|false]   help for get

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear webhook list

```text
List webhooks

Usage:
  linear webhook list [flags]

Aliases:
  list, ls

Flags:
  -h, --help[=true|false]   help for list

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear webhook update

```text
Change a webhook (url, label, resources, enabled)

Usage:
  linear webhook update <webhook-id> [flags]

Flags:
      --enabled[=true|false]   Enable (--enabled=false pauses delivery) (default true)
  -h, --help[=true|false]      help for update
      --label string           New label
      --resource stringArray   Replace the resource types (repeatable)
      --secret string          Replace the signing secret
      --url string             New endpoint

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

## linear whoami

```text
Show the authenticated user

Usage:
  linear whoami [flags]

Flags:
  -h, --help[=true|false]   help for whoami

Global Flags:
      --api-key string           Linear API key override (prefer the LINEAR_API_KEY env var)
      --no-color[=true|false]    Disable color output
      --no-input[=true|false]    Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT
  -o, --output string            Output format: table, json, yaml
      --profile string           Profile (workspace login) to use; env LINEAR_PROFILE
  -q, --quiet[=true|false]       Suppress informational output on stderr
      --read-only[=true|false]   Block write operations (safety mode for agents); env LINEAR_READ_ONLY
      --team string              Default team key, name or id for commands that need one; env LINEAR_TEAM
  -v, --verbose[=true|false]     Log HTTP requests and rate-limit headers to stderr
```

