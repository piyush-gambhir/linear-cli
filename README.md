# linear-cli

A fast, scriptable command-line interface for [Linear](https://linear.app), built for humans and coding agents.
Issues, comments, attachments, relations, projects, milestones, cycles, teams, labels, documents,
initiatives, views, notifications, webhooks, and a raw GraphQL escape hatch, all with `-o json`.

> Independent project. Not affiliated with or endorsed by Linear.

```bash
linear auth login                     # browser login (OAuth), or paste an API key
linear issue mine                     # your open issues
linear issue create -t "Fix login" --priority high --label bug -a @me
git switch -c eng-123-fix-login
linear issue start                    # the branch's issue -> In Progress
linear issue comment -b "PR is up: #42"
linear issue done
```

## Install

```bash
curl -sSfL https://raw.githubusercontent.com/piyush-gambhir/linear-cli/main/install.sh | sh
# or from source (Go 1.27.5+)
git clone https://github.com/piyush-gambhir/linear-cli && cd linear-cli/cli-go && make install
```

Prebuilt archives for macOS, Linux and Windows (amd64/arm64) are on the
[releases page](https://github.com/piyush-gambhir/linear-cli/releases). `linear update` upgrades in place
(SHA-256 verified).

## Log in

```bash
linear auth login                  # OAuth in your browser (default), API key as fallback
linear auth login --type api_key   # paste a personal API key
linear auth login --no-browser     # SSH/remote: open the link anywhere, paste the redirect URL back
export LINEAR_API_KEY=lin_api_...  # CI/agents: no login needed
```

- **OAuth** (recommended): approve in the browser; nothing to copy. The CLI is a public OAuth client
  using PKCE, so no client secret exists. Tokens renew automatically (rotating refresh tokens, shared
  safely between parallel processes); `linear auth logout` revokes them.
- **API key**: create one at [linear.app/settings/account/security](https://linear.app/settings/account/security).
- **Several workspaces:** each login is a profile named after its workspace. Log in once per workspace,
  then `linear auth list`, `linear auth use <name>`, `linear --profile <name> ...`, `linear auth rename`,
  and `linear auth status --all` to check them all. Details: [docs/CREDENTIALS.md](docs/CREDENTIALS.md).

## Everyday use

```bash
# find
linear issue list --team ENG --state started --assignee @me
linear issue list --label bug --priority urgent --updated-since 7d
linear issue search "oauth timeout" --include-comments
linear cycle issues current --team ENG

# view (no argument = the issue in your git branch name)
linear issue get ENG-123 --comments 5
linear issue branch ENG-123        # Linear's suggested branch name
linear issue relations ENG-123

# change
linear issue update ENG-123 --state "In Review" --add-label needs-qa --cycle next
linear issue move ENG-123 done
linear issue assign ENG-123 jane@acme.com
linear issue relate ENG-123 --blocks ENG-130
linear issue attach ENG-123 ./screenshot.png
linear issue link ENG-123 https://github.com/acme/app/pull/42

# projects
linear project list --mine
linear project create --name "API v2" --teams ENG --lead @me --target 2027-03-31
linear milestone create -p "API v2" --name Beta --target 2027-02-01
linear project-update create "API v2" --health atRisk -b "Auth review is blocking"

# anything else: raw GraphQL
linear api 'query { viewer { assignedIssues(first: 5) { nodes { identifier title } } } }'
```

Names are resolved for you: teams by key or name, users by `@me`/email/name, states by name or type
(`started`, `completed`...), labels, projects (name, slug or URL), cycles (`current`, `next`, a number).

Set a default team once: `linear config set team ENG` (or `LINEAR_TEAM=ENG`, or `--team`).

## For agents and scripts

- `-o json` / `-o yaml` on every command; data on stdout, messages on stderr; errors as
  `{"error": ...}` JSON under `-o json`, exit code 1.
- `--read-only` (or `linear config set read_only true`, or `LINEAR_READ_ONLY=1`) blocks every write
  before a request is sent, including mutations through `linear api`.
- `--no-input` never prompts; destructive commands need `--yes`.
- `issue create` is idempotent for 10 minutes (same title, team, creator), so retries don't duplicate.
- `linear commands resolve -- <args>` says whether a command line would read or write, without running it.
- `linear report-bug -t "what broke"` files a scrubbed, public GitHub issue (with the last failed
  command attached) so agents can report CLI bugs as they hit them. Preview with `--dry-run`; turn it
  off with `NO_BUG_REPORTS=1` (all CLIs) or `LINEAR_NO_BUG_REPORTS=1`.
- Agent skill: [linear/SKILL.md](linear/SKILL.md). LLM manual: [docs/llms.txt](docs/llms.txt).

## Reference

- Commands: [linear/references/commands.md](linear/references/commands.md) (generated from `--help`)
- Auth and configuration: [docs/CREDENTIALS.md](docs/CREDENTIALS.md)
- Environment: `LINEAR_API_KEY`, `LINEAR_ACCESS_TOKEN`, `LINEAR_PROFILE`, `LINEAR_TEAM`,
  `LINEAR_READ_ONLY`, `LINEAR_NO_INPUT`, `LINEAR_QUIET`, `LINEAR_OAUTH_CLIENT_ID`,
  `LINEAR_NO_UPDATE_NOTIFIER`, `LINEAR_NO_BUG_REPORTS`, `LINEAR_API_URL`
- Config file: `~/.config/linear-cli/config.yaml` (XDG-aware, mode 0600)

## License

MIT

## Website workspace

The product site lives in [`web`](web). From the repository root, run
`make web-dev` for a local preview on port 3000 (Python 3 and npm), or
`make web-check` to check the scripts and links and build the static site in
`web/.output` with Node.js. The website has no runtime dependencies.
