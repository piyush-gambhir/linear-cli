# Linear CLI: agent and maintainer guide

A Go command-line interface for Linear's GraphQL API, built like the sibling CLIs in this folder
(Cobra, profiles in `~/.config/linear-cli/config.yaml`, `-o table|json|yaml`, `--read-only`,
`--no-input`, self-update).

## Quick reference

- **Binary:** `linear` (source in `cli-go/`, module `github.com/piyush-gambhir/linear-cli/cli-go`)
- **Auth:** OAuth 2.0 with PKCE (public client, no secret) or a personal API key; `LINEAR_API_KEY` overrides
- **Precedence:** `--api-key` > `LINEAR_ACCESS_TOKEN` > `LINEAR_API_KEY` > `--profile`/`LINEAR_PROFILE` > current profile
- **Agents:** `-o json`, `--read-only`, `--no-input`, `--yes` for destructive commands
- How to use it: `linear/SKILL.md`. All commands: `linear/references/commands.md`. Auth: `docs/CREDENTIALS.md`.

## Layout

```
cli-go/main.go
cli-go/cmd/                 Cobra commands
  root.go                   global flags, profile resolution, read-only gate, client setup
  lookup.go                 name resolution: team/user/state/label/project/cycle/milestone, issue refs + git branch
  issue.go, issue_extra.go  issue commands
  resources.go              comment, team, user, state, label, cycle, project, milestone, project-update, document, initiative, view
  notify_webhook_api.go     notification, webhook, api (raw GraphQL)
  auth.go, status.go        auth, whoami, status, org, config
  update.go, version.go, resolve.go   ported from jira-cli (self-update, version, commands resolve)
cli-go/internal/auth        API key + OAuth (PKCE login, loopback callback, paste fallback, locked refresh, revoke)
cli-go/internal/client      GraphQL client (retries 429/5xx, errors), Paginate[T], typed resources
cli-go/internal/client/testdata/linear-schema.graphql   vendored schema; schema_test validates every document
cli-go/internal/config      profiles, env resolution, atomic+locked writes
cli-go/internal/recent      name -> id of resources created in the last 10 minutes (read-after-write)
cli-go/internal/{output,update,version}   shared with the sibling CLIs
```

## Conventions

- Every GraphQL document lives in `internal/client` and must be exercised in `schema_test.go`, which
  validates it against the vendored schema. Refresh the schema from
  `https://raw.githubusercontent.com/linear/linear/master/packages/sdk/src/schema.graphql`.
- Commands that write are wrapped in `mutating(...)` (annotation `mutates=true`); `safety_test.go` fails
  if a write verb is not. Local-only writes use `writes-local=true`.
- Data to stdout via `render`; a single resource via `renderOne` (an object under -o json, a one-row
  table otherwise); writes with nothing to show via `printResult` (`{"success": true, ...}`). Messages to
  stderr via `info`.
- Name lookups (projects, labels, milestones) go through `retryLookup` and the `internal/recent` cache of
  this CLI's own creates, because Linear's filtered lists lag writes by several seconds. JSON output mirrors Linear's field names;
  connections are flattened to arrays (`client.Nodes[T]`).
- Linear mutations accept issue identifiers (`ENG-123`) wherever an issue id is expected; no UUID lookup needed.
- Tests: `make test` (unit, OAuth flows against fake servers, end-to-end binary runs against a mock API).

## Bug reports from agents

`linear report-bug` (`cmd/report.go`, `internal/report`) files scrubbed GitHub issues labeled
`agent-report`. `Execute` records every failed command (masked, with its typed values removed from the
error via `MaskArgsValues` and `Config.Values`) and panic for it. `NO_BUG_REPORTS` or
`LINEAR_NO_BUG_REPORTS` turns all of it off (`report.Disabled`). Reports are public, so scrubbing errs
toward removing too much. `internal/report` is the reference copy: it is dependency-free and copied
verbatim to the sibling CLIs; change it here first and keep the copies in sync. Triage with
`gh issue list -R piyush-gambhir/linear-cli --label agent-report`.

## Maintainer note

When you change commands, flags or auth, update this file, `README.md`, `linear/SKILL.md`,
`docs/llms.txt`, and run `make docs` to regenerate `linear/references/commands.md`. CI runs
`scripts/check-llms.sh`, which fails if a top-level command is missing from `docs/llms.txt`.

Release builds embed the public OAuth client id from the `LINEAR_OAUTH_CLIENT_ID` repository variable
(see `.github/workflows/release.yml`); without it, `linear auth login` falls back to API keys.
