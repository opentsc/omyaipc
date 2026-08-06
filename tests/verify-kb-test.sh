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

make_fixture() {
  local destination=$1
  cp -a "$root_dir/." "$destination/"
  rm -rf -- "$destination/.git"
  GIT_MASTER=1 git -C "$destination" init --quiet --initial-branch=main
  GIT_MASTER=1 git -C "$destination" config user.name 'OMyAIPC Fixture'
  GIT_MASTER=1 git -C "$destination" config user.email 'fixture@example.invalid'
  GIT_MASTER=1 git -C "$destination" add -A
  GIT_MASTER=1 git -C "$destination" commit --quiet -m 'fixture baseline'
}

clean_fixture="$temporary_root/clean"
mkdir -p "$clean_fixture"
make_fixture "$clean_fixture"
output=$("$clean_fixture/scripts/verify-kb.sh" --json --release) || fail "verify-kb --release rejected a clean fixture"
grep -Fq '"status":"ok"' <<<"$output" || fail "verify-kb did not report a healthy status"
grep -Fq '"failures":0' <<<"$output" || fail "verify-kb reported failures for the checked-in project"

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

run_expected_release_failure() {
  local fixture=$1
  local output_file=$2
  local status
  set +e
  "$fixture/scripts/verify-kb.sh" --release >"$output_file" 2>&1
  status=$?
  set -e
  [[ $status -ne 0 ]] || fail "verify-kb --release unexpectedly accepted dirty fixture: $fixture"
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

fixture="$temporary_root/dirty-tracked"
mkdir -p "$fixture"
make_fixture "$fixture"
printf '\ndirty tracked fixture\n' >>"$fixture/README.md"
run_expected_release_failure "$fixture" "$temporary_root/dirty-tracked.out"
grep -Fq 'tracked files' "$temporary_root/dirty-tracked.out" || fail "dirty tracked file was not reported"

fixture="$temporary_root/dirty-untracked"
mkdir -p "$fixture"
make_fixture "$fixture"
credential_name=$(printf 'api%skey' '_')
credential_value=$(printf 'sk-%s' 'UNSAFEVALUE123456789')
printf '%s=%s\n' "$credential_name" "$credential_value" >"$fixture/secret-fixture.txt"
run_expected_release_failure "$fixture" "$temporary_root/dirty-untracked.out"
grep -Fq 'secret-fixture.txt' "$temporary_root/dirty-untracked.out" || fail "untracked secret fixture was not scanned"

printf 'verify-kb fixture tests passed\n'
