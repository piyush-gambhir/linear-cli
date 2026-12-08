# Security policy

Report vulnerabilities privately through GitHub's "Report a vulnerability" (Security tab) rather
than a public issue. You'll get a reply within a week.

## How the CLI handles credentials

- Credentials live in `~/.config/linear-cli/config.yaml`, mode `0600` (directory `0700`), written
  atomically under a file lock.
- OAuth uses PKCE (S256) with a public client: there is no client secret to leak. The callback
  listens only on `127.0.0.1`, and the `state` parameter is checked.
- Refresh tokens rotate; `linear auth logout` revokes them at Linear.
- Credentials are never logged, including under `--verbose`.
- `linear update` verifies the SHA-256 checksum of the downloaded release.
