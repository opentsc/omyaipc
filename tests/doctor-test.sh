#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
doctor="$root_dir/scripts/doctor.sh"

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

[[ -x "$doctor" ]] || fail "scripts/doctor.sh is missing or not executable"

output=$("$doctor" --json) || fail "doctor --json returned a non-zero status"
for field in os arch opencode commands git go disk network proxy; do
  grep -Fq "\"$field\"" <<<"$output" || fail "doctor JSON is missing field: $field"
done
for id in opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo; do
  grep -Fq "\"$id\"" <<<"$output" || fail "doctor JSON is missing command status: $id"
done

offline_output=$(OMYAIPC_OFFLINE=1 "$doctor" --json) || fail "offline doctor returned a non-zero status"
grep -Fq '"status":"unavailable"' <<<"$offline_output" || fail "offline doctor did not report unavailable network status"

printf 'doctor fixture tests passed\n'
