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

# Must be a git repository.
[[ -d "$root_dir/.git" ]] || fail "not a git repository: $root_dir"

# Stash nothing; just inspect HEAD.
head_tree=$(git -C "$root_dir" rev-parse --verify HEAD^{tree} 2>/dev/null) || fail "no HEAD commit"
working_tree=$(git -C "$root_dir" rev-parse --verify HEAD:) || fail "no HEAD commit"

temporary_root=$(mktemp -d)
trap 'rm -rf -- "$temporary_root"' EXIT INT TERM

# Export HEAD tree to a temporary directory.
git -C "$root_dir" archive --format=tar "$head_tree" | tar -x -C "$temporary_root"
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
worktree_status=$(git -C "$root_dir" status --porcelain -- members/)
if [[ -n "$worktree_status" ]]; then
  printf 'unexpected working-tree changes under members/:\n%s\n' "$worktree_status" >&2
  fail "members/ is not clean; commit or revert before running history_scan"
fi

printf 'ok: HEAD=%s tree=%s files match committed snapshot\n' "$working_tree" "$head_tree"
exit 0
