#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
current_tree=false
if [[ ${1:-} == --current ]]; then
  current_tree=true
  target=.
  shift
  if [[ $# -gt 0 ]]; then
    printf 'usage: %s [--current|<directory>]\n' "${BASH_SOURCE[0]}" >&2
    exit 2
  fi
else
  target=${1:-.}
fi
target_path=$target
if [[ "$current_tree" == true ]]; then
  target_path=$root_dir
elif [[ $target != /* ]]; then
  target_path="$root_dir/$target"
fi
if [[ ! -d "$target_path" ]]; then
  printf 'scan target is not a directory: %s\n' "$target_path" >&2
  exit 2
fi

temporary_root=
output_file=$(mktemp)
cleanup() {
  local status=$?
  if [[ -n ${temporary_root:-} && -d $temporary_root ]]; then
    rm -rf -- "$temporary_root"
  fi
  rm -f -- "$output_file"
  exit "$status"
}
trap cleanup EXIT INT TERM

case "$(basename -- "$target_path")" in
  public-unsafe)
    temporary_root=$(mktemp -d)
    "$target_path/generate.sh" "$temporary_root"
    target_path=$temporary_root
    ;;
  repo-unsafe-history)
    temporary_root=$(mktemp -d)
    fixture_repo=$("$target_path/prepare.sh" "$temporary_root/repo")
    set +e
    "$root_dir/scripts/scan-all-commit-trees.sh" "$fixture_repo" 2>&1 | tee "$output_file"
    status=${PIPESTATUS[0]}
    set -e
    ;;
esac

if [[ -z ${status:-} ]]; then
  set +e
  (cd -- "$root_dir" && go run ./cmd/publicscan "$target_path") 2>&1 | tee "$output_file"
  status=${PIPESTATUS[0]}
  set -e
fi

if [[ -n ${OMYAIPC_EVIDENCE_DIR:-} ]]; then
  mkdir -p -- "$OMYAIPC_EVIDENCE_DIR"
  evidence_name="public-safety-$(basename -- "$target").json"
  printf '{"target":"%s","exit":%s,"cleanup":"trap-registered"}\n' "$target" "$status" > "$OMYAIPC_EVIDENCE_DIR/$evidence_name"
fi
exit "$status"
