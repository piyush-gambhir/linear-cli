---
name: linear
description: "Guide for driving Linear (linear.app) from the terminal with the `linear` CLI. Use whenever the user mentions Linear issues or tickets (IDs like ENG-123), their Linear inbox, cycles/sprints, projects, milestones, project updates, initiatives, labels, workflow states, or wants to create, triage, assign, start, finish, comment on, relate or attach files to issues, find the issue for the current git branch, or run a Linear GraphQL query."
---

# Linear CLI: agent guide

The `linear` binary talks to Linear's GraphQL API. Always pass `-o json` when you need to read the
result; human messages go to stderr, data to stdout.

## Setup check

```bash
linear auth status -o json        # who/which workspace; fails with a hint if not logged in
```

Not logged in? Ask the user to run `linear auth login` (it opens a browser). In CI, use
`LINEAR_API_KEY`. Never print or echo credentials. Don't run `linear auth token` unless asked.

Several workspaces: each login is a profile (`linear auth list -o json`). Pass `--profile <name>` to
target one without changing the user's current login; don't run `linear auth use` unless asked.

Default team: commands that need a team use `--team KEY`, `LINEAR_TEAM`, or the profile default
(`linear config set team ENG`). With one team in the workspace, it's picked automatically.

## Safety

- Prefer `--read-only` when only reading; it blocks every write before any request.
- Destructive commands (`delete`, `detach`, `webhook delete` ...) need `--yes` without a TTY. Ask the
  user before deleting anything. `issue delete` trashes (restorable 30 days), and `--permanent` does not.
- `issue create` deduplicates the same title/team/creator within 10 minutes, so it's safe to retry.
- Unsure if a command writes? `linear commands resolve -- <args>` reports `effect` without running it.

## Issue references

`ENG-123`, a Linear issue URL, a bare `123` (default team), a UUID, or nothing/`@git` = the issue named
in the current git branch (e.g. `eng-123-fix-login`).

## Core workflows

```bash
# what am I working on / what's open
linear issue mine -o json
linear issue list --team ENG --state started -o json            # --state: name or type
linear issue list --assignee none --priority urgent --label bug -o json
linear issue list --include-done --updated-since 7d -o json     # done issues excluded by default
linear issue search "checkout timeout" -o json
linear cycle issues current --team ENG -o json

# read one
linear issue get ENG-123 -o json                 # description, children, relations, attachments
linear issue get ENG-123 --comments 20 -o json
linear issue comments ENG-123 -o json

# create
linear issue create -t "Title" -d "Markdown body" --team ENG --priority high --label bug -a @me -o json
linear issue create -t "Subtask" --parent ENG-120 --state started --cycle current -o json
cat body.md | linear issue create -t "Title" -F - -o json

# change (only the flags you pass)
linear issue update ENG-123 --state "In Review" --add-label needs-qa -o json
linear issue update ENG-123 --assignee none --project none --due 2027-01-15
linear issue move ENG-123 completed           # state name or type
linear issue start ENG-123 --assign           # first "started" state, assign to me
linear issue done ENG-123 ; linear issue cancel ENG-123
linear issue assign ENG-123 jane@acme.com

# talk / link
linear issue comment ENG-123 -b "Fixed in #42" --attach ./trace.png
linear issue relate ENG-123 --blocks ENG-130 --related ENG-99
linear issue link ENG-123 https://github.com/acme/app/pull/42
linear issue attach ENG-123 ./crash.log

# git branch flow
branch=$(linear issue branch ENG-123) && git switch -c "$branch" && linear issue start
```

Values are resolved by name: users (`@me`, email, display name), states (name or type: triage,
backlog, unstarted, started, completed, canceled), labels (team or workspace), projects (name, slug,
URL), cycles (`current`, `next`, `previous`, number), priorities (`urgent`, `high`, `medium`, `low`, `none`).
`none` clears assignee/project/milestone/cycle/parent/due.

## Projects, docs, inbox

```bash
linear project list --mine -o json
linear project get "API v2" -o json
linear project issues "API v2" -o json
linear project create --name "API v2" --teams ENG --lead @me --target 2027-03-31
linear milestone list -p "API v2" -o json
linear project-update create "API v2" --health atRisk -b "Blocked on review"
linear document list --project "API v2" -o json ; linear document get <id>
linear notification list --unread -o json ; linear notification read <id>
```

## Anything else: raw GraphQL

```bash
linear api 'query($id: String!) { issue(id: $id) { history(first: 20) { nodes { createdAt fromState { name } toState { name } } } } }' --var id=ENG-123
linear api @query.graphql --vars '{"teamId":"..."}'
linear api '<query with $first/$after>' --paginate issues --limit 500
```

Mutations through `linear api` are blocked under `--read-only`.

## When the CLI itself breaks

If a `linear` command crashes, returns wrong or missing data, gives an error that doesn't say what to
do, or a feature you need is missing, report it right away (no need to ask):

```bash
linear report-bug -t "<one line: what broke>" -d "<what you ran, expected, and got>"
```

The last failed command and its error are attached and scrubbed automatically (values you typed, ids,
names, numbers, emails, hosts, tokens removed); it prints the issue URL. Reports are **public**: describe
the behavior, never the data. No workspace, team, project, issue or people names, and no ids in the
title or description. Don't report login or permission problems, your own invalid input, or Linear
outages (HTTP 5xx). If it says bug reports are turned off (`NO_BUG_REPORTS` or
`LINEAR_NO_BUG_REPORTS`), don't report and don't work around it.

## Errors

Write commands print the changed resource under `-o json` (or `{"success": true, "action": ...}` when
there is nothing to show). Names of things you just created resolve immediately.

Webhooks need the `admin` scope; the error says how to log in with it.

Exit code 1. With `-o json`, stderr is `{"error": "...", "status_code": N}`. Auth errors mention
`linear auth login`. Rate limits (HTTP 429 / `RATELIMITED`) are retried automatically with backoff.

Full reference: `linear/references/commands.md`, or `linear <command> --help`.
