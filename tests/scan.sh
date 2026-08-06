#!/usr/bin/env bash
# scan.sh
# Run the public safety scanner over every public member page and the catalog.
# Each file must produce zero findings; the script exits non-zero on the first failure.
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
expected_ids=(opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo)

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

# Build the list of files to scan.
targets=(
  "$root_dir/members/README.md"
  "$root_dir/members/_template/README.md"
  "$root_dir/members/_template/knowledge.md"
)
for id in "${expected_ids[@]}"; do
  targets+=( "$root_dir/members/$id/README.md" )
done

for path in "${targets[@]}"; do
  [[ -f "$path" ]] || fail "missing file: $path"
  output=$(go run ./cmd/publicscan "$path" 2>&1)
  status=$?
  if [[ $status -ne 0 || -n "$output" ]]; then
    printf 'publicscan output for %s:\n%s\n' "$path" "$output" >&2
    fail "publicscan reported findings in $path"
  fi
  printf 'ok: %s\n' "${path#$root_dir/}"
done

exit 0
