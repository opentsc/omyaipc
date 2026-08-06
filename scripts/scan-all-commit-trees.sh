#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
repo=${1:-$root_dir}
if [[ $repo != /* ]]; then
  repo="$root_dir/$repo"
fi
if [[ ! -d "$repo/.git" ]]; then
  printf 'repository has no .git directory: %s\n' "$repo" >&2
  exit 2
fi

temporary_root=$(mktemp -d)
commits=()
cleanup() {
  local status=$?
  rm -rf -- "$temporary_root"
  local cleanup_status=ok
  if [[ -d $temporary_root ]]; then
    cleanup_status=failed
    status=2
  fi
  if [[ -n ${OMYAIPC_EVIDENCE_DIR:-} ]]; then
    mkdir -p -- "$OMYAIPC_EVIDENCE_DIR"
    local commit_json
    commit_json=$(printf '"%s",' "${commits[@]}" | sed 's/,$//')
    printf '{"repository":"%s","commits":[%s],"exit":%s,"temporary_tree_cleanup":"%s"}\n' \
      "$repo" "$commit_json" "$status" "$cleanup_status" > "$OMYAIPC_EVIDENCE_DIR/scan-all-commit-trees.json"
  fi
  if [[ $cleanup_status != ok ]]; then
    printf 'temporary tree cleanup failed: %s\n' "$temporary_root" >&2
  fi
  exit "$status"
}
trap cleanup EXIT INT TERM HUP

mapfile -t commits < <(git -C "$repo" rev-list --all --topo-order)
for commit in "${commits[@]}"; do
  tree="$temporary_root/$commit"
  mkdir -p "$tree"
  git -C "$repo" archive --format=tar "$commit" | tar -x -C "$tree"
  printf 'scanned-commit=%s\n' "$commit"
  (cd -- "$root_dir" && go run ./cmd/publicscan "$tree")
done
printf 'scanned-commit-count=%s\n' "${#commits[@]}"
printf 'temporary-tree-cleanup=ok\n'
