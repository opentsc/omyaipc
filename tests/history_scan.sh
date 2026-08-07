#!/usr/bin/env bash
# history_scan.sh
# Confirm the committed (HEAD) tree contains the catalog and the public scanner
# accepts it. This guards against the worktree drifting away from what was committed.
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
expected_ids=(opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo)

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

# Must be the top level of a Git worktree, including linked worktrees.
git_root=$(GIT_MASTER=1 git -C "$root_dir" rev-parse --show-toplevel 2>/dev/null) || fail "not a git worktree: $root_dir"
git_root=$(cd -- "$git_root" && pwd -P) || fail "cannot resolve git worktree root: $root_dir"
[[ "$git_root" == "$root_dir" ]] || fail "script root is not the git worktree root: $root_dir"

# Stash nothing; just inspect HEAD.
head_tree=$(GIT_MASTER=1 git -C "$root_dir" rev-parse --verify HEAD^{tree} 2>/dev/null) || fail "no HEAD commit"
working_tree=$(GIT_MASTER=1 git -C "$root_dir" rev-parse --verify HEAD:) || fail "no HEAD commit"

temporary_root=$(mktemp -d)
linked_worktree=
scan_source=
linked_scan_worktree=
cleanup() {
  local status=$?
  if [[ -n "$linked_worktree" && ( -d "$linked_worktree" || -f "$linked_worktree/.git" ) ]]; then
    GIT_MASTER=1 git -C "$root_dir" worktree remove --force "$linked_worktree" >/dev/null 2>&1 || status=1
  fi
  if [[ -n "$linked_worktree" && -d "$root_dir" ]]; then
    GIT_MASTER=1 git -C "$root_dir" worktree prune >/dev/null 2>&1 || status=1
  fi
  if [[ -n "$linked_scan_worktree" && ( -d "$linked_scan_worktree" || -f "$linked_scan_worktree/.git" ) ]]; then
    GIT_MASTER=1 git -C "$scan_source" worktree remove --force "$linked_scan_worktree" >/dev/null 2>&1 || status=1
  fi
  if [[ -n "$scan_source" && -d "$scan_source" ]]; then
    GIT_MASTER=1 git -C "$scan_source" worktree prune >/dev/null 2>&1 || status=1
  fi
  rm -rf -- "$temporary_root"
  if [[ -e "$temporary_root" ]]; then
    status=1
  fi
  exit "$status"
}
trap cleanup EXIT INT TERM

# Export HEAD tree to a temporary directory.
GIT_MASTER=1 git -C "$root_dir" archive --format=tar "$head_tree" | tar -x -C "$temporary_root"
committed="$temporary_root/members"
[[ -d "$committed" ]] || fail "HEAD tree does not contain members/"

# Same structural checks against the committed snapshot.
for path in "$committed/README.md" "$committed/_template/README.md" "$committed/_template/knowledge.md"; do
  [[ -f "$path" ]] || fail "committed tree missing: ${path#$temporary_root/}"
done

for index in "${!expected_ids[@]}"; do
  id="${expected_ids[$index]}"
  page="$committed/$id/README.md"
  [[ -f "$page" ]] || fail "committed tree missing page: members/$id/README.md"
  for section in "What it is" "When to choose it" "Current OMyAIPC capability" \
                 "Prerequisites / credential boundary" "Lifecycle checklist" \
                 "Official sources" "Contribution gaps"; do
    grep -qF "$section" "$page" || fail "committed $id missing section: $section"
  done
done

# Run the public safety scanner against the committed members tree.
output=$(go -C "$root_dir" run ./cmd/publicscan "$committed" 2>&1) || {
  printf 'publicscan output for committed members/:\n%s\n' "$output" >&2
  fail "publicscan reported findings in committed tree"
}
if [[ -n "$output" ]]; then
  printf 'publicscan output for committed members/:\n%s\n' "$output" >&2
  fail "publicscan reported findings in committed tree"
fi

# Worktree and HEAD must agree on the members/ files.
worktree_status=$(GIT_MASTER=1 git -C "$root_dir" status --porcelain -- members/)
if [[ -n "$worktree_status" ]]; then
  printf 'unexpected working-tree changes under members/:\n%s\n' "$worktree_status" >&2
  fail "members/ is not clean; commit or revert before running history_scan"
fi

# Linked worktrees expose .git as a file; the same committed-tree checks must still pass there.
if [[ ${OMYAIPC_SKIP_LINKED_HISTORY_CHECK:-false} != true ]]; then
  linked_worktree="$temporary_root/linked-history-worktree"
  GIT_MASTER=1 git -C "$root_dir" worktree add --detach "$linked_worktree" HEAD >/dev/null
  cp -- "$root_dir/tests/history_scan.sh" "$linked_worktree/tests/history_scan.sh"
  cp -- "$root_dir/scripts/scan-all-commit-trees.sh" "$linked_worktree/scripts/scan-all-commit-trees.sh"
  linked_output=$(OMYAIPC_SKIP_LINKED_HISTORY_CHECK=true "$linked_worktree/tests/history_scan.sh" 2>&1) || {
    printf 'linked history_scan output:\n%s\n' "$linked_output" >&2
    fail 'history_scan failed inside a linked worktree'
  }
  [[ "$linked_output" == *'files match committed snapshot'* ]] || fail 'linked history_scan omitted its success marker'
  printf 'ok: linked worktree history_scan accepted\n'
fi

# scan-all-commit-trees must also accept a linked worktree as its repository argument.
scan_source="$temporary_root/scan-source"
mkdir -- "$scan_source"
GIT_MASTER=1 git -C "$scan_source" init --quiet
mkdir -- "$scan_source/public"
printf 'safe fixture\n' >"$scan_source/public/safe.txt"
GIT_MASTER=1 git -C "$scan_source" add public/safe.txt
GIT_AUTHOR_NAME=OMyAIPC GIT_AUTHOR_EMAIL=omyaipc@example.invalid \
GIT_COMMITTER_NAME=OMyAIPC GIT_COMMITTER_EMAIL=omyaipc@example.invalid \
GIT_MASTER=1 git -C "$scan_source" commit --quiet -m 'safe fixture'
linked_scan_worktree="$temporary_root/linked-scan-worktree"
GIT_MASTER=1 git -C "$scan_source" worktree add --detach "$linked_scan_worktree" HEAD >/dev/null
scan_output=$("$root_dir/scripts/scan-all-commit-trees.sh" "$linked_scan_worktree" 2>&1) || {
  printf 'linked scan-all-commit-trees output:\n%s\n' "$scan_output" >&2
  fail 'scan-all-commit-trees failed for a linked worktree'
}
[[ "$scan_output" == *'scanned-commit-count=1'* ]] || fail 'linked scan-all-commit-trees omitted commit count'
printf 'ok: linked worktree scan-all-commit-trees accepted\n'

printf 'ok: HEAD=%s tree=%s files match committed snapshot\n' "$working_tree" "$head_tree"
exit 0
