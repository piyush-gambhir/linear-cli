#!/usr/bin/env bash
# Regenerates linear/references/commands.md from the CLI's own --help output.
set -euo pipefail
cd "$(dirname "$0")/.."
bin="$(mktemp)"; trap 'rm -f "$bin"' EXIT
go build -o "$bin" .
out="../linear/references/commands.md"
subs() { "$bin" help "$@" 2>/dev/null | awk '/Available Commands:/{f=1;next} /^$/{f=0} f && /^  [a-z]/{print $1}' | grep -vE '^(help|completion)$' || true; }
emit() {
  echo "## linear $*"; echo; echo '```text'; "$bin" help "$@" | sed -e 's/[[:space:]]*$//'; echo '```'; echo
  for s in $(subs "$@"); do emit "$@" "$s"; done
}
{
  echo "# linear command reference"; echo
  echo "Generated from \`linear --help\` by \`cli-go/scripts/gen-commands.sh\`; do not edit by hand."; echo
  echo '## linear'; echo; echo '```text'; "$bin" --help | sed -e 's/[[:space:]]*$//'; echo '```'; echo
  for c in $(subs); do emit "$c"; done
} > "$out"
echo "wrote $out ($(wc -l < "$out") lines)"
