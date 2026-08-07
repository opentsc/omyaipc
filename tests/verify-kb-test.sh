#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
verifier="$root_dir/scripts/omyaipc-verify-kb.sh"
temporary_root=$(mktemp -d)
trap 'rm -rf -- "$temporary_root"' EXIT INT TERM HUP

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

[[ -x "$verifier" ]] || fail "scripts/omyaipc-verify-kb.sh is missing or not executable"

make_fixture() {
  local destination=$1
  rm -rf -- "$destination"
  "$root_dir/scripts/export-public.sh" --output-dir "$destination" >/dev/null
  GIT_MASTER=1 git -C "$destination" init --quiet --initial-branch=main
  GIT_MASTER=1 git -C "$destination" config user.name 'OMyAIPC Fixture'
  GIT_MASTER=1 git -C "$destination" config user.email 'fixture@example.invalid'
  GIT_MASTER=1 git -C "$destination" add -A
  GIT_MASTER=1 git -C "$destination" commit --quiet -m 'fixture baseline'
}

make_private_fixture() {
  local destination=$1
  make_fixture "$destination"
  printf '# private inventory marker\n' >"$destination/inventory.md"
  mkdir -p "$destination/.opencode/skills/aitools-maintenance"
  printf '# private playbook marker\n' >"$destination/.opencode/skills/aitools-maintenance/SKILL.md"
  GIT_MASTER=1 git -C "$destination" add inventory.md .opencode/skills/aitools-maintenance/SKILL.md
  GIT_MASTER=1 git -C "$destination" commit --quiet -m 'private fixture baseline'
}

clean_fixture="$temporary_root/clean"
mkdir -p "$clean_fixture"
make_fixture "$clean_fixture"
output=$("$clean_fixture/scripts/omyaipc-verify-kb.sh" --json --release) || fail "verify-kb --release rejected a clean fixture"
grep -Fq '"status":"ok"' <<<"$output" || fail "verify-kb did not report a healthy status"
grep -Fq '"failures":0' <<<"$output" || fail "verify-kb reported failures for the checked-in project"

# VER-001: canonical-root invocation validates a temporary public export; exported clones stay direct.
canonical_output=$("$root_dir/scripts/omyaipc-verify-kb.sh" --json) || fail "canonical-root verifier rejected its private root"
grep -Fq '"status":"ok"' <<<"$canonical_output" || fail "canonical-root verifier did not report a healthy status: $canonical_output"
grep -Fq '"failures":0' <<<"$canonical_output" || fail "canonical-root verifier reported failures: $canonical_output"
public_clone_output=$("$clean_fixture/scripts/omyaipc-verify-kb.sh" --json) || fail "exported/public clone verifier rejected direct validation"
grep -Fq '"status":"ok"' <<<"$public_clone_output" || fail "exported/public clone did not report a healthy status: $public_clone_output"
printf 'VER-001 pass: canonical root exported and validated a temporary public tree; public clone stayed direct\n'

run_expected_failure() {
  local fixture=$1
  local output_file=$2
  local status
  set +e
  "$fixture/scripts/omyaipc-verify-kb.sh" >"$output_file" 2>&1
  status=$?
  set -e
  [[ $status -ne 0 ]] || fail "verify-kb unexpectedly accepted malformed fixture: $fixture"
}

run_expected_status() {
  local expected_status=$1
  local fixture=$2
  local output_file=$3
  local status
  shift 3
  set +e
  "$fixture/scripts/omyaipc-verify-kb.sh" "$@" >"$output_file" 2>&1
  status=$?
  set -e
  [[ $status -eq $expected_status ]] || \
    fail "verify-kb returned $status instead of $expected_status for fixture: $fixture"
}

run_expected_release_failure() {
  local fixture=$1
  local output_file=$2
  local status
  set +e
  "$fixture/scripts/omyaipc-verify-kb.sh" --release >"$output_file" 2>&1
  status=$?
  set -e
  [[ $status -ne 0 ]] || fail "verify-kb --release unexpectedly accepted dirty fixture: $fixture"
}

unknown_fixture="$temporary_root/unknown-root"
mkdir -p "$unknown_fixture/scripts"
cp -- "$verifier" "$unknown_fixture/scripts/omyaipc-verify-kb.sh"
chmod +x "$unknown_fixture/scripts/omyaipc-verify-kb.sh"
run_expected_status 2 "$unknown_fixture" "$temporary_root/unknown-root.out"
grep -Fq 'unknown project root' "$temporary_root/unknown-root.out" || fail "unknown root was not rejected fail-closed"

agents_only_fixture="$temporary_root/agents-only-root"
mkdir -p "$agents_only_fixture/scripts"
cp -- "$verifier" "$agents_only_fixture/scripts/omyaipc-verify-kb.sh"
chmod +x "$agents_only_fixture/scripts/omyaipc-verify-kb.sh"
printf '# public summary marker only\n' >"$agents_only_fixture/AGENTS.md"
run_expected_status 2 "$agents_only_fixture" "$temporary_root/agents-only-root.out"
grep -Fq 'unknown project root' "$temporary_root/agents-only-root.out" || fail "AGENTS-only root was not rejected fail-closed"
incomplete_fixture="$temporary_root/incomplete-private-root"
mkdir -p "$incomplete_fixture/scripts"
cp -- "$verifier" "$incomplete_fixture/scripts/omyaipc-verify-kb.sh"
chmod +x "$incomplete_fixture/scripts/omyaipc-verify-kb.sh"
printf '# private inventory marker\n' >"$incomplete_fixture/inventory.md"
run_expected_status 2 "$incomplete_fixture" "$temporary_root/incomplete-private-root.out"
grep -Fq 'incomplete private root' "$temporary_root/incomplete-private-root.out" || fail "partial private markers were not rejected as incomplete"
printf 'VER-002 pass: unknown and incomplete roots fail closed\n'

stray_logs_fixture="$temporary_root/public-with-stray-logs"
mkdir -p "$stray_logs_fixture"
make_fixture "$stray_logs_fixture"
mkdir -p "$stray_logs_fixture/logs"
printf '# stray private log\n' >"$stray_logs_fixture/logs/stray.md"
run_expected_status 2 "$stray_logs_fixture" "$temporary_root/public-with-stray-logs.out"
grep -Fq 'private-boundary' "$temporary_root/public-with-stray-logs.out" || fail "public clone with stray logs was not rejected as Mode C"
printf 'VER-003 pass: public clones reject stray private-boundary markers\n'

member_knowledge_fixture="$temporary_root/public-with-member-knowledge"
mkdir -p "$member_knowledge_fixture"
make_fixture "$member_knowledge_fixture"
mkdir -p "$member_knowledge_fixture/members/opencode/knowledge"
printf '# stray private member knowledge\n' >"$member_knowledge_fixture/members/opencode/knowledge/stray.md"
run_expected_status 2 "$member_knowledge_fixture" "$temporary_root/public-with-member-knowledge.out"
grep -Fq 'private-boundary' "$temporary_root/public-with-member-knowledge.out" || fail "public clone with member knowledge was not rejected as Mode C"
printf 'VER-004 pass: public clones reject member knowledge boundaries\n'

member_knowledge_file_fixture="$temporary_root/public-with-member-knowledge-file"
mkdir -p "$member_knowledge_file_fixture"
make_fixture "$member_knowledge_file_fixture"
printf '# stray private member knowledge index\n' >"$member_knowledge_file_fixture/members/opencode/knowledge.md"
run_expected_status 2 "$member_knowledge_file_fixture" "$temporary_root/public-with-member-knowledge-file.out"
grep -Fq 'private-boundary' "$temporary_root/public-with-member-knowledge-file.out" || fail "public clone with member knowledge.md was not rejected as Mode C"
printf 'VER-005 pass: public clones reject member knowledge index boundaries\n'

private_state_fixture="$temporary_root/public-with-private-state"
mkdir -p "$private_state_fixture"
make_fixture "$private_state_fixture"
mkdir -p "$private_state_fixture/private-state"
printf '# stray private state\n' >"$private_state_fixture/private-state/state.md"
run_expected_status 2 "$private_state_fixture" "$temporary_root/public-with-private-state.out"
grep -Fq 'private-boundary' "$temporary_root/public-with-private-state.out" || fail "public clone with private-state was not rejected as Mode C"
printf 'VER-006 pass: public clones reject private-state boundaries\n'

opencode_sibling_fixture="$temporary_root/public-with-opencode-sibling"
mkdir -p "$opencode_sibling_fixture"
make_fixture "$opencode_sibling_fixture"
mkdir -p "$opencode_sibling_fixture/.opencode/plugins"
printf '# stray private OpenCode sibling\n' >"$opencode_sibling_fixture/.opencode/plugins/plugin.md"
run_expected_status 2 "$opencode_sibling_fixture" "$temporary_root/public-with-opencode-sibling.out"
grep -Fq 'private-boundary' "$temporary_root/public-with-opencode-sibling.out" || fail "public clone with .opencode sibling was not rejected as Mode C"
printf 'VER-007 pass: public clones preserve only the canonical skill subtree\n'

fixture="$temporary_root/missing-public-surface-file"
mkdir -p "$fixture"
make_fixture "$fixture"
rm -f -- "$fixture/README.en.md"
run_expected_failure "$fixture" "$temporary_root/missing-public-surface-file.out"
grep -Fq 'required file is missing: README.en.md' "$temporary_root/missing-public-surface-file.out" || fail "missing README.en.md was not reported"

fixture="$temporary_root/unscanned-adapter-link"
mkdir -p "$fixture"
make_fixture "$fixture"
printf '\n[broken adapter link](missing-adapter-page.md)\n' >>"$fixture/.agents/skills/omyaipc-maintenance/SKILL.md"
run_expected_failure "$fixture" "$temporary_root/unscanned-adapter-link.out"
grep -Fq 'missing-adapter-page.md' "$temporary_root/unscanned-adapter-link.out" || fail "Markdown under .agents was not scanned"
printf 'VER-008 pass: project-skill files and adapter Markdown roots are checked\n'

private_clean_fixture="$temporary_root/private-clean"
mkdir -p "$private_clean_fixture"
make_private_fixture "$private_clean_fixture"
private_output=$("$private_clean_fixture/scripts/omyaipc-verify-kb.sh" --json --release) || fail "verify-kb --release rejected a clean private fixture"
grep -Fq '"status":"ok"' <<<"$private_output" || fail "clean private release did not report a healthy status: $private_output"
grep -Fq '"failures":0' <<<"$private_output" || fail "clean private release reported failures: $private_output"
printf 'VER-009 pass: clean private release checks its owner and delegates public validation without --release\n'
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

private_dirty_fixture="$temporary_root/private-dirty"
mkdir -p "$private_dirty_fixture"
make_private_fixture "$private_dirty_fixture"
printf '\nprivate dirty tracked fixture\n' >>"$private_dirty_fixture/README.md"
run_expected_release_failure "$private_dirty_fixture" "$temporary_root/private-dirty.out"
grep -Fq 'tracked files' "$temporary_root/private-dirty.out" || fail "dirty private tracked file was not reported from the owning root"
grep -Fq $'\nverify-kb: status=error' "$temporary_root/private-dirty.out" || fail "private release status summary was not separated by a newline"
printf 'VER-010 pass: dirty private release is rejected before export delegation\n'

fixture="$temporary_root/dirty-untracked"
mkdir -p "$fixture"
make_fixture "$fixture"
credential_name=$(printf 'api%skey' '_')
credential_value=$(printf 'sk-%s' 'UNSAFEVALUE123456789')
printf '%s=%s\n' "$credential_name" "$credential_value" >"$fixture/secret-fixture.txt"
run_expected_release_failure "$fixture" "$temporary_root/dirty-untracked.out"
grep -Fq 'secret-fixture.txt' "$temporary_root/dirty-untracked.out" || fail "untracked secret fixture was not scanned"

fake_git_fixture="$temporary_root/fake-git-status-failure"
mkdir -p "$fake_git_fixture"
make_fixture "$fake_git_fixture"
fake_git_bin="$temporary_root/fake-git-bin"
mkdir -p "$fake_git_bin"
real_git=$(command -v git)
cat >"$fake_git_bin/git" <<EOF
#!/usr/bin/env bash
if [[ "\$*" == *" status --porcelain --untracked-files=all"* ]]; then
  printf 'synthetic git status failure\n' >&2
  exit 42
fi
exec "$real_git" "\$@"
EOF
chmod +x "$fake_git_bin/git"
set +e
PATH="$fake_git_bin:$PATH" "$fake_git_fixture/scripts/omyaipc-verify-kb.sh" --release >"$temporary_root/fake-git-status-failure.out" 2>&1
fake_git_status=$?
set -e
[[ $fake_git_status -ne 0 ]] || fail 'failing git status was unexpectedly accepted'
grep -Fq 'Git status failed' "$temporary_root/fake-git-status-failure.out" || fail 'failing git status was not reported explicitly'
printf 'VER-011 pass: release rejects Git status command failures\n'

public_without_git="$temporary_root/public-without-git"
mkdir -p "$public_without_git"
make_fixture "$public_without_git"
rm -rf -- "$public_without_git/.git"
run_expected_release_failure "$public_without_git" "$temporary_root/public-without-git.out"
grep -Fq 'release tree is not a Git repository' "$temporary_root/public-without-git.out" || fail "direct public --release did not retain functional Git detection"
printf 'VER-012 pass: direct public release still requires a Git worktree\n'

nested_parent="$temporary_root/nested-parent"
nested_project="$nested_parent/ignored-project"
mkdir -p "$nested_project"
make_fixture "$nested_project"
rm -rf -- "$nested_project/.git"
printf 'ignored-project/\n' >"$nested_parent/.gitignore"
GIT_MASTER=1 git -C "$nested_parent" init --quiet --initial-branch=main
GIT_MASTER=1 git -C "$nested_parent" config user.name 'OMyAIPC Fixture'
GIT_MASTER=1 git -C "$nested_parent" config user.email 'fixture@example.invalid'
GIT_MASTER=1 git -C "$nested_parent" add .gitignore
GIT_MASTER=1 git -C "$nested_parent" commit --quiet -m 'nested parent baseline'
run_expected_release_failure "$nested_project" "$temporary_root/nested-project.out"
grep -Fq 'Git root mismatch' "$temporary_root/nested-project.out" || fail "nested ignored project was not rejected by exact Git-root validation"
printf 'VER-013 pass: release checks reject nested ignored projects\n'

printf 'verify-kb fixture tests passed\n'
