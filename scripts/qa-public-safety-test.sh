#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
scanner="$root_dir/scripts/qa-public-safety.sh"

safe_output=$("$scanner" "$root_dir/fixtures/public-safe")
if [[ -n "$safe_output" ]]; then
  printf 'safe fixture unexpectedly produced findings:\n%s\n' "$safe_output" >&2
  exit 1
fi

assert_unsafe_classes() {
  local output=$1
  local class
  for class in credential identity absolute-path raw-log forbidden-root; do
    if ! grep -Fq "class=$class" <<<"$output"; then
      printf 'missing unsafe class %s in output:\n%s\n' "$class" "$output" >&2
      exit 1
    fi
  done
}

set +e
unsafe_output=$("$scanner" "$root_dir/fixtures/public-unsafe" 2>&1)
unsafe_status=$?
history_output=$("$scanner" "$root_dir/fixtures/repo-unsafe-history" 2>&1)
history_status=$?
set -e
if [[ $unsafe_status -eq 0 ]]; then
  printf 'unsafe current-tree fixture unexpectedly passed:\n%s\n' "$unsafe_output" >&2
  exit 1
fi
if [[ $history_status -eq 0 ]]; then
  printf 'unsafe history fixture unexpectedly passed:\n%s\n' "$history_output" >&2
  exit 1
fi
assert_unsafe_classes "$unsafe_output"
assert_unsafe_classes "$history_output"
printf 'public-safety integration tests passed\n'
