#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
exporter="$root_dir/scripts/export-public.sh"
allowlist="$root_dir/governance/public-export-allowlist.txt"
temporary_root=$(mktemp -d)
root_allowlist="$root_dir/governance/.exp-poisoned-allowlist.$$"
scan_rejection_fixture="$root_dir/fixtures/public-safe/.exp-scan-rejection-private-key"

cleanup() {
  local status=$?
  rm -rf -- "$temporary_root"
  rm -f -- "$root_allowlist" "$scan_rejection_fixture"
  if [[ -e "$temporary_root" ]]; then
    printf 'export-allowlist-test: temporary teardown failed\n' >&2
    status=1
  else
    printf 'export-allowlist-test: temporary teardown=ok\n'
  fi
  exit "$status"
}
trap cleanup EXIT INT TERM HUP

fail() {
  printf 'export-allowlist-test: %s\n' "$1" >&2
  exit 1
}

if [[ ! -x "$exporter" || ! -f "$allowlist" ]]; then
  printf 'EXP-RED expected failure: export boundary is absent (exporter=%s allowlist=%s)\n' \
    "$( [[ -x "$exporter" ]] && printf present || printf missing )" \
    "$( [[ -f "$allowlist" ]] && printf present || printf missing )" >&2
  exit 1
fi

assert_no_forbidden_path() {
  local tree=$1
  local forbidden
  for forbidden in inventory.md catalog.md logs backups runtime security .git .omo .evidence local-state; do
    if [[ -e "$tree/$forbidden" ]]; then
      fail "forbidden path exported: $forbidden"
    fi
  done
  if [[ -d "$tree/members/opencode/knowledge" || -d "$tree/members/paperclip/knowledge" ]]; then
    fail 'member private owner directory exported'
  fi
}

# EXP-001: default and explicit dry-run report allowlisted paths without creating output.
dry_run_output=$($exporter)
[[ "$dry_run_output" == *'dry-run'* ]] || fail 'default invocation did not report dry-run'
[[ "$dry_run_output" == *'README.md'* ]] || fail 'dry-run omitted README.md'
[[ "$dry_run_output" == *'README.en.md'* ]] || fail 'dry-run omitted README.en.md'
[[ "$dry_run_output" == *'docs/doctor-contract.md'* ]] || fail 'dry-run omitted docs/doctor-contract.md'
[[ "$dry_run_output" == *'go.mod'* ]] || fail 'dry-run omitted go.mod'
[[ "$dry_run_output" == *'cmd/publicscan/main.go'* ]] || fail 'dry-run omitted public scanner'
[[ "$dry_run_output" == *'members/opencode/README.md'* ]] || fail 'dry-run omitted public member page'

explicit_dry_run="$temporary_root/explicit-dry-run"
dry_run_output=$($exporter --dry-run --output-dir "$explicit_dry_run")
[[ "$dry_run_output" == *'would export'* ]] || fail 'explicit dry-run did not report planned files'
[[ ! -e "$explicit_dry_run" ]] || fail 'dry-run created an output directory'
printf 'EXP-001 pass: dry-run is read-only\n'

# EXP-002: output stays outside the canonical root and existing caller data is preserved.
set +e
inside_output=$($exporter --output-dir "$root_dir" 2>&1)
inside_status=$?
set -e
[[ $inside_status -ne 0 ]] || fail "canonical root was accepted as output: $inside_output"
nonempty_output="$temporary_root/nonempty-output"
mkdir -- "$nonempty_output"
printf 'caller data\n' >"$nonempty_output/sentinel.txt"
set +e
nonempty_result=$($exporter --output-dir "$nonempty_output" 2>&1)
nonempty_status=$?
set -e
[[ $nonempty_status -ne 0 ]] || fail "nonempty output was accepted: $nonempty_result"
[[ -f "$nonempty_output/sentinel.txt" ]] || fail 'nonempty output sentinel was removed'
printf 'EXP-002 pass: output boundary is enforced\n'

# EXP-002: the canonical allowlist contains no private roots, absolute paths, or traversal entries.
if grep -nE '(^|/)\.\.(/|$)|^/' "$allowlist"; then
  fail 'canonical allowlist contains an absolute or traversal entry'
fi
for forbidden in inventory.md catalog.md logs/ backups/ runtime/ security/ .git/ .omo/ .evidence/ local-state/; do
  if grep -Fqx "$forbidden" "$allowlist"; then
    fail "canonical allowlist contains forbidden entry: $forbidden"
  fi
done

# EXP-003: a poisoned allowlist is rejected before any output is populated.
poisoned_allowlist="$temporary_root/poisoned-allowlist.txt"
cp -- "$allowlist" "$poisoned_allowlist"
printf '%s\n' '../inventory.md' '/etc/passwd' 'logs/**' 'members/opencode/knowledge/**' >>"$poisoned_allowlist"
poison_output="$temporary_root/poison-output"
mkdir -- "$poison_output"
set +e
poison_result=$($exporter --allowlist "$poisoned_allowlist" --output-dir "$poison_output" 2>&1)
poison_status=$?
set -e
[[ $poison_status -ne 0 ]] || fail "poisoned allowlist unexpectedly passed: $poison_result"
[[ -z "$(printf '%s\n' "$poison_output"/* "$poison_output"/.[!.]* 2>/dev/null | sed '/\*$/d')" ]] || fail 'poisoned allowlist partially populated output'
printf 'EXP-002/003 pass: private and poisoned paths are excluded\n'

# SEC-001: PEM and OpenSSH private-key markers are rejected by schema and publicscan.
private_key_manifest="$temporary_root/private-key-manifest.json"
private_key_marker=$(printf '%s%s' '-----BEGIN ' 'OPENSSH PRIVATE KEY-----')
printf '{"schema_version":1,"members":[{"id":"opencode","state":"present","secret_refs":["%s"]}]}\n' "$private_key_marker" >"$private_key_manifest"
set +e
schema_private_key_output=$(cd -- "$root_dir" && go run ./cmd/schema-check manifest "$private_key_manifest" 2>&1)
schema_private_key_status=$?
scan_private_key_output=$(cd -- "$root_dir" && go run ./cmd/publicscan "$private_key_manifest" 2>&1)
scan_private_key_status=$?
set -e
[[ $schema_private_key_status -ne 0 ]] || fail "schema accepted private-key marker: $schema_private_key_output"
[[ $scan_private_key_status -ne 0 ]] || fail "publicscan accepted private-key marker: $scan_private_key_output"
[[ "$scan_private_key_output" == *'class=credential'* ]] || fail "publicscan did not classify private-key marker as credential: $scan_private_key_output"
printf 'SEC-001 pass: schema and publicscan reject private-key markers\n'

# EXP-005: a symlink output path is rejected without touching its target.
symlink_target="$temporary_root/symlink-target"
symlink_output="$temporary_root/symlink-output"
mkdir -- "$symlink_target"
ln -s -- "$symlink_target" "$symlink_output"
set +e
symlink_result=$($exporter --output-dir "$symlink_output" 2>&1)
symlink_status=$?
set -e
[[ $symlink_status -ne 0 ]] || fail "symlink output was accepted: $symlink_result"
[[ -L "$symlink_output" ]] || fail 'symlink output path was replaced'
[[ -z "$(printf '%s\n' "$symlink_target"/* "$symlink_target"/.[!.]* 2>/dev/null | sed '/\*$/d')" ]] || fail 'symlink output target was modified'
printf 'EXP-005 pass: symlink output rejected and target untouched\n'

# EXP-006: a scanner rejection leaves neither final output nor sibling staging.
printf '%s\n' "$private_key_marker" >"$scan_rejection_fixture"
scan_rejection_output="$temporary_root/scan-rejection-output"
set +e
scan_rejection_result=$($exporter --output-dir "$scan_rejection_output" 2>&1)
scan_rejection_status=$?
set -e
[[ $scan_rejection_status -ne 0 ]] || fail "scanner rejection unexpectedly passed: $scan_rejection_result"
[[ ! -e "$scan_rejection_output" && ! -L "$scan_rejection_output" ]] || fail 'scanner rejection left final output'
if compgen -G "$temporary_root/.scan-rejection-output.staging.*" >/dev/null; then
  fail 'scanner rejection left staging output'
fi
rm -f -- "$scan_rejection_fixture"
printf 'EXP-006 pass: scanner rejection cleaned final and staging output\n'

# EXP-007: an allowlist inside the root reaches forbidden-boundary validation.
cp -- "$allowlist" "$root_allowlist"
printf '%s\n' 'logs/**' >>"$root_allowlist"
set +e
inside_poison_result=$($exporter --dry-run --allowlist "$root_allowlist" 2>&1)
inside_poison_status=$?
set -e
[[ $inside_poison_status -ne 0 ]] || fail "inside-root poisoned allowlist unexpectedly passed: $inside_poison_result"
[[ "$inside_poison_result" == *'forbidden'* ]] || fail "inside-root poison did not reach forbidden validation: $inside_poison_result"
[[ "$inside_poison_result" != *'must be inside source root'* ]] || fail "inside-root poison failed merely on location: $inside_poison_result"
rm -f -- "$root_allowlist"
printf 'EXP-007 pass: inside-root poisoned allowlist reached forbidden validation\n'

# EXP-008: every recursive rule must match at least one file.
cat >"$root_allowlist" <<'EOF'
missing/**
EOF
set +e
missing_recursive_result=$($exporter --dry-run --allowlist "$root_allowlist" 2>&1)
missing_recursive_status=$?
set -e
[[ $missing_recursive_status -ne 0 ]] || fail "zero-match recursive allowlist unexpectedly passed: $missing_recursive_result"
[[ "$missing_recursive_result" == *'matched no files'* ]] || fail "zero-match recursive rule reported the wrong reason: $missing_recursive_result"
rm -f -- "$root_allowlist"
printf 'EXP-008 pass: zero-match recursive rule rejected\n'

# EXP-009: wildcard syntax is limited to a recursive suffix.
invalid_syntax_allowlist="$root_allowlist"
printf '%s\n' 'README*.md' >"$invalid_syntax_allowlist"
set +e
invalid_syntax_result=$($exporter --dry-run --allowlist "$invalid_syntax_allowlist" 2>&1)
invalid_syntax_status=$?
set -e
[[ $invalid_syntax_status -ne 0 ]] || fail "invalid wildcard syntax unexpectedly passed: $invalid_syntax_result"
[[ "$invalid_syntax_result" == *'invalid syntax'* ]] || fail "invalid wildcard syntax reported the wrong reason: $invalid_syntax_result"
printf 'EXP-009 pass: non-recursive wildcard syntax rejected\n'

# EXP-004: a real export is scanner-clean and contains the complete public surface.
exported="$temporary_root/exported"
$exporter --output-dir "$exported"
for required in README.md README.en.md docs/doctor-contract.md go.mod cmd internal docs tests scripts/doctor.sh scripts/lib/doctor-arguments.sh scripts/lib/doctor-common.sh scripts/lib/doctor-probes.sh scripts/lib/doctor-recommend.sh scripts/lib/doctor-render.sh tests/fixtures/doctor/default.json tests/fixtures/doctor/recommend.json; do
  [[ -e "$exported/$required" ]] || fail "required exported path is missing: $required"
done
assert_no_forbidden_path "$exported"
if [[ -n "$(git -C "$exported" status --short 2>/dev/null || true)" ]]; then
  fail 'exported tree unexpectedly behaves as a Git worktree'
fi
set +e
scan_output=$(cd -- "$root_dir" && go run ./cmd/publicscan "$exported" 2>&1)
scan_status=$?
set -e
[[ $scan_status -eq 0 ]] || fail "exported publicscan failed: $scan_output"

shopt -s nullglob globstar dotglob
exported_file_count=0
for exported_path in "$exported"/**; do
  [[ -f "$exported_path" ]] || continue
  exported_file_count=$((exported_file_count + 1))
done
(( exported_file_count > 0 )) || fail 'exported tree contains no files'
printf 'EXP-004 pass: exported-file-count=%s publicscan=pass\n' "$exported_file_count"
printf 'export-allowlist-test: all EXP-001..009 passed\n'
