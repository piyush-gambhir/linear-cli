# Contributing

## Build and test

The Go CLI lives in `cli-go/`; run the toolchain from there:

```bash
cd cli-go
make build      # -> bin/linear (add LINEAR_OAUTH_CLIENT_ID=<id> to enable browser login)
make test       # go test -race ./...
make vet
make fmt        # gofmt -s -w .
make docs       # regenerate linear/references/commands.md
```

Keep `go vet ./...` and `gofmt -l .` clean before committing.

## Conventions

- One `newXxxCmd() *cobra.Command` per command; group parents add their children.
- Wrap write commands in `mutating(...)` so `--read-only` blocks them; `safety_test.go` enforces it.
- Global shorthands `-o -v -q` are reserved; don't redefine them on subcommands.
- Data to stdout via `render(...)`, messages to stderr via `info(...)`; every list/get supports `-o json|yaml`.
- New API calls: add a typed method in `internal/client/` and exercise it in `schema_test.go`, which
  validates every GraphQL document against the vendored Linear schema.

## Documentation

When you change commands, flags, auth or output, update `CLAUDE.md`, `README.md`, `linear/SKILL.md`,
`docs/llms.txt`, and run `make docs`. CI fails if a top-level command is missing from `docs/llms.txt`.

## Commits

Conventional, imperative subjects (e.g. `feat(issue): add bulk create`). Signed commits are required.
