#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
checker="$root_dir/scripts/check-updates.sh"
fake_bin=$(mktemp -d)
trap 'rm -rf -- "$fake_bin"' EXIT INT TERM HUP

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

[[ -x "$checker" ]] || fail "scripts/check-updates.sh is missing or not executable"

for id in opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo; do
  cat >"$fake_bin/$id" <<EOF
#!/usr/bin/env bash
set -euo pipefail
if [[ \${1:-} == --version ]]; then
  printf 'fixture-$id 1.2.3\\n'
  exit 0
fi
printf 'unexpected invocation: %s\\n' "\${1:-}" >&2
exit 64
EOF
  chmod +x "$fake_bin/$id"
done

output=$(OMYAIPC_OFFLINE=1 PATH="$fake_bin:$PATH" "$checker" --json) \
  || fail "offline check-updates returned a non-zero status"
grep -Fq '"status":"unavailable"' <<<"$output" \
  || fail "offline check-updates did not report unavailable upstream status"
for id in opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo; do
  grep -Fq "fixture-$id 1.2.3" <<<"$output" \
    || fail "check-updates did not report the installed version for $id"
done

printf 'check-updates fixture tests passed\n'
