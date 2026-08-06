#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
verifier="$root_dir/scripts/verify-kb.sh"
temporary_root=$(mktemp -d)
trap 'rm -rf -- "$temporary_root"' EXIT INT TERM HUP

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

[[ -x "$verifier" ]] || fail "scripts/verify-kb.sh is missing or not executable"

output=$("$verifier" --json) || fail "verify-kb --json rejected the checked-in project"
grep -Fq '"status":"ok"' <<<"$output" || fail "verify-kb did not report a healthy status"
grep -Fq '"failures":0' <<<"$output" || fail "verify-kb reported failures for the checked-in project"

make_fixture() {
  local destination=$1
  cp -a "$root_dir/." "$destination/"
}

run_expected_failure() {
  local fixture=$1
  local output_file=$2
  local status
  set +e
  "$fixture/scripts/verify-kb.sh" >"$output_file" 2>&1
  status=$?
  set -e
  [[ $status -ne 0 ]] || fail "verify-kb unexpectedly accepted malformed fixture: $fixture"
}

fixture="$temporary_root/broken-link"
mkdir -p "$fixture"
make_fixture "$fixture"
printf '\n[broken](missing-page.md)\n' >>"$fixture/README.md"
run_expected_failure "$fixture" "$temporary_root/broken-link.out"
grep -Fq 'missing-page.md' "$temporary_root/broken-link.out" || fail "broken-link failure did not identify the missing target"

fixture="$temporary_root/missing-reference"
mkdir -p "$fixture"
make_fixture "$fixture"
rm -f -- "$fixture/.opencode/skills/omyaipc-maintenance/references/safety.md"
run_expected_failure "$fixture" "$temporary_root/missing-reference.out"
grep -Fq 'skill' "$temporary_root/missing-reference.out" || fail "missing skill reference failure was not reported"

fixture="$temporary_root/unsafe-content"
mkdir -p "$fixture"
make_fixture "$fixture"
credential_name=$(printf 'api%skey' '_')
credential_value=$(printf 'sk-%s' 'UNSAFEVALUE123456789')
printf '\n%s=%s\n' "$credential_name" "$credential_value" >>"$fixture/README.md"
run_expected_failure "$fixture" "$temporary_root/unsafe-content.out"
grep -Fq 'publicscan' "$temporary_root/unsafe-content.out" || fail "public-safety failure was not reported"

printf 'verify-kb fixture tests passed\n'
