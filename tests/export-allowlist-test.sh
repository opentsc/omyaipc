#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
exporter="$root_dir/scripts/export-public.sh"
allowlist="$root_dir/governance/public-export-allowlist.txt"
temporary_root=$(mktemp -d)
root_allowlist="$root_dir/governance/.exp-poisoned-allowlist.$$"
adapter_allowlist="$root_dir/governance/.exp-adapter-allowlist.$$"
canonical_allowlist="$root_dir/governance/.exp-canonical-allowlist.$$"
scan_rejection_fixture="$root_dir/fixtures/public-safe/.exp-scan-rejection-private-key"
linked_worktree=

cleanup() {
  local status=$?
  if [[ -n "$linked_worktree" && ( -d "$linked_worktree" || -f "$linked_worktree/.git" ) ]]; then
    GIT_MASTER=1 git -C "$root_dir" worktree remove --force "$linked_worktree" >/dev/null 2>&1 || status=1
  fi
  if [[ -n "$linked_worktree" && -d "$root_dir" ]]; then
    GIT_MASTER=1 git -C "$root_dir" worktree prune >/dev/null 2>&1 || status=1
  fi
  rm -rf -- "$temporary_root"
  rm -f -- "$root_allowlist" "$adapter_allowlist" "$canonical_allowlist" "$scan_rejection_fixture"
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
  for forbidden in inventory.md catalog.md logs backups runtime security private-state .git .omo .evidence local-state; do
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
for required in AGENTS.md CLAUDE.md .opencode/skills/omyaipc-maintenance/SKILL.md .agents/skills/omyaipc-maintenance/SKILL.md .claude/skills/omyaipc-maintenance/SKILL.md; do
  [[ "$dry_run_output" == *"$required"* ]] || fail "dry-run omitted natural-language entry surface: $required"
done
[[ "$dry_run_output" == *'docs/doctor-contract.md'* ]] || fail 'dry-run omitted docs/doctor-contract.md'
[[ "$dry_run_output" == *'docs/installer-contract.md'* ]] || fail 'dry-run omitted docs/installer-contract.md'
[[ "$dry_run_output" == *'go.mod'* ]] || fail 'dry-run omitted go.mod'
[[ "$dry_run_output" == *'go.sum'* ]] || fail 'dry-run omitted go.sum'
[[ "$dry_run_output" == *'cmd/publicscan/main.go'* ]] || fail 'dry-run omitted public scanner'
[[ "$dry_run_output" == *'cmd/installer/main.go'* ]] || fail 'dry-run omitted OpenCode-first installer'
[[ "$dry_run_output" == *'scripts/build-installer.sh'* ]] || fail 'dry-run omitted installer build script'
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
for forbidden in inventory.md catalog.md logs/ backups/ runtime/ security/ private-state/ .git/ .omo/ .evidence/ local-state/; do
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

# EXP-010: the two adapter files are regular files and are the only allowed paths under their roots.
mapfile -t canonical_adapter_entries < <(grep -E '^\.(agents|claude)/' "$allowlist")
[[ ${#canonical_adapter_entries[@]} -eq 2 ]] || fail "canonical allowlist has unexpected adapter entry count: ${#canonical_adapter_entries[@]}"
[[ "${canonical_adapter_entries[0]}" == '.agents/skills/omyaipc-maintenance/SKILL.md' ]] || fail "canonical allowlist changed the Codex adapter entry: ${canonical_adapter_entries[*]}"
[[ "${canonical_adapter_entries[1]}" == '.claude/skills/omyaipc-maintenance/SKILL.md' ]] || fail "canonical allowlist changed the Claude adapter entry: ${canonical_adapter_entries[*]}"
for adapter in \
  '.agents/skills/omyaipc-maintenance/SKILL.md' \
  '.claude/skills/omyaipc-maintenance/SKILL.md'; do
  [[ -f "$root_dir/$adapter" && ! -L "$root_dir/$adapter" ]] || fail "adapter is not a regular file: $adapter"
done
printf '%s\n' \
  '.agents/skills/omyaipc-maintenance/SKILL.md' \
  '.claude/skills/omyaipc-maintenance/SKILL.md' >"$adapter_allowlist"
adapter_output=$($exporter --dry-run --allowlist "$adapter_allowlist")
[[ "$adapter_output" == *'would export 2 file(s)'* ]] || fail "adapter allowlist did not resolve exactly two files: $adapter_output"
[[ "$adapter_output" == *'.agents/skills/omyaipc-maintenance/SKILL.md'* ]] || fail 'adapter allowlist omitted the Codex adapter'
[[ "$adapter_output" == *'.claude/skills/omyaipc-maintenance/SKILL.md'* ]] || fail 'adapter allowlist omitted the Claude adapter'
[[ "$adapter_output" != *'.agents/skills/omyaipc-maintenance/PRIVATE'* ]] || fail 'adapter allowlist exposed a private Codex sibling'
[[ "$adapter_output" != *'.claude/skills/omyaipc-maintenance/PRIVATE'* ]] || fail 'adapter allowlist exposed a private Claude sibling'
rm -f -- "$adapter_allowlist"
printf 'EXP-010 pass: exactly two regular adapter files are allowlisted\n'

# EXP-011: custom allowlists cannot opt into any private .agents/.claude sibling path.
for sibling in \
  '.agents' \
  '.agents/private.md' \
  '.agents/skills/private.md' \
  '.agents/skills/omyaipc-maintenance/PRIVATE.md' \
  '.claude' \
  '.claude/private.md' \
  '.claude/skills/private.md' \
  '.claude/skills/omyaipc-maintenance/PRIVATE.md'; do
  cp -- "$allowlist" "$root_allowlist"
  printf '%s\n' "$sibling" >>"$root_allowlist"
  set +e
  sibling_result=$($exporter --dry-run --allowlist "$root_allowlist" 2>&1)
  sibling_status=$?
  set -e
  [[ $sibling_status -ne 0 ]] || fail "private adapter sibling unexpectedly passed ($sibling): $sibling_result"
  [[ "$sibling_result" == *'forbidden boundary'* ]] || fail "private adapter sibling used the wrong rejection ($sibling): $sibling_result"
done
rm -f -- "$root_allowlist"
printf 'EXP-011 pass: .agents/.claude sibling paths fail closed\n'

# EXP-014: custom allowlists reject private canonical roots while exact public canonical surfaces remain allowed.
opencode_private_paths=(
  '.opencode'
  '.opencode/**'
  '.opencode/plugins'
  '.opencode/plugins/**'
  '.opencode/skills'
  '.opencode/skills/**'
  '.opencode/skills/other-skill'
  '.opencode/skills/other-skill/**'
  '.opencode/skills/omyaipc-maintenance'
  '.opencode/config'
  '.opencode/config/**'
  '.opencode/agents'
  '.opencode/agents/**'
  '.opencode/private-state'
  '.opencode/private-state/**'
  '.opencode/skills/aitools-maintenance'
  '.opencode/skills/aitools-maintenance/**'
)
for private_rule in "${opencode_private_paths[@]}"; do
  cp -- "$allowlist" "$canonical_allowlist"
  printf '%s\n' "$private_rule" >>"$canonical_allowlist"
  set +e
  private_result=$($exporter --dry-run --allowlist "$canonical_allowlist" 2>&1)
  private_status=$?
  set -e
  [[ $private_status -ne 0 ]] || fail "private .opencode path unexpectedly passed ($private_rule): $private_result"
  [[ "$private_result" == *'forbidden boundary'* ]] || fail "private .opencode path used the wrong rejection ($private_rule): $private_result"
done
private_canonical_roots=(
  '.opencode/skills/aitools-maintenance'
  'opencode'
  'claude'
  'codex'
  'paperclip'
  'workbuddy'
  'ulw'
  'pi'
  'ollama'
  'comfyui'
  'paseo'
)
for private_root in "${private_canonical_roots[@]}"; do
  for private_rule in "$private_root" "$private_root/**"; do
    cp -- "$allowlist" "$canonical_allowlist"
    printf '%s\n' "$private_rule" >>"$canonical_allowlist"
    set +e
    private_result=$($exporter --dry-run --allowlist "$canonical_allowlist" 2>&1)
    private_status=$?
    set -e
    [[ $private_status -ne 0 ]] || fail "private canonical path unexpectedly passed ($private_rule): $private_result"
    [[ "$private_result" == *'forbidden boundary'* ]] || fail "private canonical path used the wrong rejection ($private_rule): $private_result"
  done
done
printf '%s\n' \
  '.opencode/skills/omyaipc-maintenance/**' \
  '.agents/skills/omyaipc-maintenance/SKILL.md' \
  '.claude/skills/omyaipc-maintenance/SKILL.md' >"$canonical_allowlist"
public_canonical_output=$($exporter --dry-run --allowlist "$canonical_allowlist")
[[ "$public_canonical_output" == *'.opencode/skills/omyaipc-maintenance/SKILL.md'* ]] || fail 'public canonical skill was not allowlisted'
[[ "$public_canonical_output" == *'.agents/skills/omyaipc-maintenance/SKILL.md'* ]] || fail 'Codex adapter was not allowlisted'
[[ "$public_canonical_output" == *'.claude/skills/omyaipc-maintenance/SKILL.md'* ]] || fail 'Claude adapter was not allowlisted'
rm -f -- "$canonical_allowlist"
printf 'EXP-014 pass: private canonical roots fail closed and public canonical surfaces remain allowed\n'

# EXP-015: the public template knowledge file is allowed, while real member knowledge files fail closed.
printf '%s\n' 'members/_template/knowledge.md' >"$root_allowlist"
template_knowledge_output=$($exporter --dry-run --allowlist "$root_allowlist")
[[ "$template_knowledge_output" == *'members/_template/knowledge.md'* ]] || fail 'public template knowledge file was not allowlisted'
for member in opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo; do
  printf '%s\n' "members/$member/knowledge.md" >"$root_allowlist"
  set +e
  member_knowledge_result=$($exporter --dry-run --allowlist "$root_allowlist" 2>&1)
  member_knowledge_status=$?
  set -e
  [[ $member_knowledge_status -ne 0 ]] || fail "real member knowledge file unexpectedly passed: members/$member/knowledge.md"
  [[ "$member_knowledge_result" == *'forbidden boundary'* ]] || fail "real member knowledge file used the wrong rejection: members/$member/knowledge.md: $member_knowledge_result"
done
rm -f -- "$root_allowlist"
printf 'EXP-015 pass: template knowledge is public and real member knowledge is private\n'

# EXP-012: exporter accepts a linked worktree whose .git entry is a file.
linked_worktree="$temporary_root/linked-export-worktree"
GIT_MASTER=1 git -C "$root_dir" worktree add --detach "$linked_worktree" HEAD >/dev/null
cp -- "$root_dir/scripts/export-public.sh" "$linked_worktree/scripts/export-public.sh"
linked_allowlist="$linked_worktree/governance/.exp-linked-allowlist.$$"
printf '%s\n' README.md scripts/export-public.sh >"$linked_allowlist"
set +e
linked_export_result=$("$linked_worktree/scripts/export-public.sh" --dry-run --allowlist "$linked_allowlist" 2>&1)
linked_export_status=$?
set -e
[[ $linked_export_status -eq 0 ]] || fail "linked worktree exporter failed: $linked_export_result"
[[ "$linked_export_result" == *'dry-run'* ]] || fail 'linked worktree exporter omitted dry-run marker'
printf 'EXP-012 pass: exporter accepts linked worktree\n'

# EXP-013: adapter symlinks are rejected even when the exact adapter rule is allowlisted.
linked_adapter_allowlist="$linked_worktree/governance/.exp-linked-adapters.$$"
printf '%s\n' \
  '.agents/skills/omyaipc-maintenance/SKILL.md' \
  '.claude/skills/omyaipc-maintenance/SKILL.md' >"$linked_adapter_allowlist"
private_adapter_target="$temporary_root/private-adapter-target"
printf 'private adapter target\n' >"$private_adapter_target"
for adapter in \
  '.agents/skills/omyaipc-maintenance/SKILL.md' \
  '.claude/skills/omyaipc-maintenance/SKILL.md'; do
  adapter_path="$linked_worktree/$adapter"
  rm -- "$adapter_path"
  ln -s -- "$private_adapter_target" "$adapter_path"
  set +e
  adapter_symlink_result=$("$linked_worktree/scripts/export-public.sh" --dry-run --allowlist "$linked_adapter_allowlist" 2>&1)
  adapter_symlink_status=$?
  set -e
  [[ $adapter_symlink_status -ne 0 ]] || fail "adapter symlink unexpectedly passed ($adapter): $adapter_symlink_result"
  [[ "$adapter_symlink_result" == *'symlink in allowlisted path'* ]] || fail "adapter symlink used the wrong rejection ($adapter): $adapter_symlink_result"
  rm -- "$adapter_path"
  cp -- "$root_dir/$adapter" "$adapter_path"
done
printf 'EXP-013 pass: adapter symlinks are rejected\n'

# EXP-004: a real export is scanner-clean and contains the complete public surface.
parity_expected="$temporary_root/allowlist-files.txt"
parity_actual="$temporary_root/exported-files.txt"
: >"$parity_expected"
shopt -s nullglob globstar dotglob
while IFS= read -r raw_line || [[ -n "$raw_line" ]]; do
  line=${raw_line#"${raw_line%%[![:space:]]*}"}
  line=${line%"${line##*[![:space:]]}"}
  [[ -z "$line" || "$line" == \#* ]] && continue
  case "$line" in
    */\*\*)
      base=${line%/**}
      for source_path in "$root_dir/$base"/**; do
        [[ ! -L "$source_path" ]] || fail "allowlist parity encountered a symlink: ${source_path#"$root_dir/"}"
        [[ -f "$source_path" ]] || continue
        printf '%s\n' "${source_path#"$root_dir/"}" >>"$parity_expected"
      done
      ;;
    *)
      printf '%s\n' "$line" >>"$parity_expected"
      ;;
  esac
done <"$allowlist"
sort -u "$parity_expected" -o "$parity_expected"
exported="$temporary_root/exported"
$exporter --output-dir "$exported"
for required in README.md README.en.md AGENTS.md CLAUDE.md .opencode/skills/omyaipc-maintenance/SKILL.md .agents/skills/omyaipc-maintenance/SKILL.md .claude/skills/omyaipc-maintenance/SKILL.md docs/doctor-contract.md docs/installer-contract.md go.mod go.sum cmd/installer internal/installer cmd internal docs tests scripts/build-installer.sh scripts/doctor.sh scripts/lib/doctor-arguments.sh scripts/lib/doctor-common.sh scripts/lib/doctor-probes.sh scripts/lib/doctor-recommend.sh scripts/lib/doctor-render.sh tests/installer-build-test.sh tests/fixtures/doctor/default.json tests/fixtures/doctor/recommend.json; do
  [[ -e "$exported/$required" ]] || fail "required exported path is missing: $required"
done
assert_no_forbidden_path "$exported"
if [[ -n "$(GIT_MASTER=1 git -C "$exported" status --short 2>/dev/null || true)" ]]; then
  fail 'exported tree unexpectedly behaves as a Git worktree'
fi
set +e
scan_output=$(cd -- "$root_dir" && go run ./cmd/publicscan "$exported" 2>&1)
scan_status=$?
set -e
[[ $scan_status -eq 0 ]] || fail "exported publicscan failed: $scan_output"

shopt -s nullglob globstar dotglob
: >"$parity_actual"
exported_file_count=0
for exported_path in "$exported"/**; do
  [[ -f "$exported_path" ]] || continue
  printf '%s\n' "${exported_path#"$exported/"}" >>"$parity_actual"
  exported_file_count=$((exported_file_count + 1))
done
sort -u "$parity_actual" -o "$parity_actual"
(( exported_file_count > 0 )) || fail 'exported tree contains no files'
if ! cmp -s "$parity_expected" "$parity_actual"; then
  diff -u "$parity_expected" "$parity_actual" >&2 || true
  fail 'exported files do not exactly match allowlist expansion'
fi
printf 'EXP-004 pass: exported-file-count=%s publicscan=pass parity=pass\n' "$exported_file_count"
printf 'export-allowlist-test: complete public-export test suite passed (including SEC coverage)\n'
