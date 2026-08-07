#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
default_allowlist="$root_dir/governance/public-export-allowlist.txt"
allowlist=${OMYAIPC_PUBLIC_EXPORT_ALLOWLIST:-$default_allowlist}
output_dir=
output_requested=false
dry_run=true
dry_run_requested=false

usage() {
  printf 'usage: %s [--dry-run] [--allowlist FILE] [--output-dir DIRECTORY]\n' "${BASH_SOURCE[0]}"
  printf '       %s [--dry-run] [--allowlist FILE] [--output DIRECTORY]\n' "${BASH_SOURCE[0]}"
}

fail() {
  printf 'export-public: %s\n' "$1" >&2
  exit 1
}

require_argument() {
  local option=$1
  if [[ $# -lt 2 || -z ${2:-} ]]; then
    usage >&2
    printf 'export-public: missing argument for %s\n' "$option" >&2
    exit 2
  fi
}

while (($# > 0)); do
  case "$1" in
    --dry-run)
      dry_run=true
      dry_run_requested=true
      shift
      ;;
    --allowlist)
      require_argument "$1" "${2:-}"
      allowlist=$2
      shift 2
      ;;
    --allowlist=*)
      allowlist=${1#*=}
      [[ -n "$allowlist" ]] || { usage >&2; exit 2; }
      shift
      ;;
    --output|--output-dir)
      require_argument "$1" "${2:-}"
      output_dir=$2
      output_requested=true
      if [[ "$dry_run_requested" == false ]]; then
        dry_run=false
      fi
      shift 2
      ;;
    --output=*|--output-dir=*)
      output_dir=${1#*=}
      [[ -n "$output_dir" ]] || { usage >&2; exit 2; }
      output_requested=true
      if [[ "$dry_run_requested" == false ]]; then
        dry_run=false
      fi
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      usage >&2
      exit 2
      ;;
  esac
done

if [[ ! -f "$allowlist" || -L "$allowlist" ]]; then
  fail "allowlist is not a regular file: $allowlist"
fi

root_real=$(realpath -e -- "$root_dir") || fail "cannot resolve source root: $root_dir"
allowlist_real=$(realpath -e -- "$allowlist") || fail "cannot resolve allowlist: $allowlist"
case "$allowlist_real" in
  "$root_real"/*) ;;
  *) fail "allowlist must be inside source root: $allowlist" ;;
esac

if [[ ! -d "$root_dir/.git" ]]; then
  fail "source root has no .git directory: $root_dir"
fi

is_forbidden_rule() {
  local rule=$1
  case "$rule" in
    inventory.md|*/inventory.md|catalog.md|*/catalog.md|AGENTS.md|*/AGENTS.md|\
    .git|.git/**|.omo|.omo/**|.evidence|.evidence/**|logs|logs/**|backups|backups/**|\
    runtime|runtime/**|security|security/**|local-state|local-state/**|private-state|private-state/**|\
    paseo|paseo/**|members/*/knowledge|members/*/knowledge/**)
      return 0
      ;;
  esac
  return 1
}

if [[ ! "$root_real" =~ ^/ ]]; then
  fail "source root did not resolve to an absolute path"
fi

rules=()
line_number=0
declare -A seen_rules=()
while IFS= read -r raw_line || [[ -n "$raw_line" ]]; do
  line_number=$((line_number + 1))
  line=${raw_line#"${raw_line%%[![:space:]]*}"}
  line=${line%"${line##*[![:space:]]}"}
  [[ -z "$line" || "$line" == \#* ]] && continue
  [[ "$line" != *[[:space:]]* ]] || fail "allowlist line $line_number contains whitespace"
  [[ "$line" != /* ]] || fail "allowlist line $line_number is absolute: $line"
  [[ "$line" != *'\\'* ]] || fail "allowlist line $line_number contains a backslash: $line"
  if [[ "$line" == *'//'* ]]; then
    fail "allowlist line $line_number contains an empty path segment: $line"
  fi
  if [[ "$line" =~ (^|/)\.\.(/|$) || "$line" =~ (^|/)\.(/|$) ]]; then
    fail "allowlist line $line_number contains traversal: $line"
  fi
  [[ "$line" =~ ^[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)*(\/\*\*)?$ ]] || fail "allowlist line $line_number has invalid syntax: $line"
  if is_forbidden_rule "$line"; then
    fail "allowlist line $line_number targets forbidden boundary: $line"
  fi
  [[ -z ${seen_rules[$line]:-} ]] || fail "allowlist line $line_number is duplicated: $line"
  seen_rules[$line]=1
  rules+=("$line")
done < "$allowlist"

((${#rules[@]} > 0)) || fail 'allowlist has no entries'

files=()
declare -A seen_files=()
shopt -s nullglob globstar dotglob

collect_file() {
  local relative_path=$1
  if is_forbidden_rule "$relative_path"; then
    fail "allowlisted path targets forbidden boundary: $relative_path"
  fi
  local source_path="$root_dir/$relative_path"
  local current="$root_dir"
  local component
  local components=()
  IFS='/' read -r -a components <<< "$relative_path"
  for component in "${components[@]}"; do
    [[ -n "$component" ]] || fail "empty source path component: $relative_path"
    current="$current/$component"
    [[ ! -L "$current" ]] || fail "symlink in allowlisted path: $relative_path"
  done
  [[ -f "$source_path" ]] || fail "allowlisted public file is missing: $relative_path"
  local resolved
  resolved=$(realpath -e -- "$source_path") || fail "cannot resolve allowlisted file: $relative_path"
  case "$resolved" in
    "$root_real"/*) ;;
    *) fail "allowlisted file escapes source root: $relative_path" ;;
  esac
  [[ -z ${seen_files[$relative_path]:-} ]] || fail "allowlist rules overlap at: $relative_path"
  seen_files[$relative_path]=1
  files+=("$relative_path")
}

collect_recursive_rule() {
  local rule=$1
  local base=${rule%/**}
  local source_path
  local relative_path
  local matched=0
  for source_path in "$root_dir/$base"/**; do
    [[ ! -L "$source_path" ]] || fail "symlink in public subtree: ${source_path#"$root_dir/"}"
    [[ -f "$source_path" ]] || continue
    relative_path=${source_path#"$root_dir/"}
    collect_file "$relative_path"
    matched=$((matched + 1))
  done
  if ((matched == 0)); then
    fail "recursive allowlist rule matched no files: $rule"
  fi
}

for rule in "${rules[@]}"; do
  case "$rule" in
    */\*\*)
      collect_recursive_rule "$rule"
      ;;
    *)
      collect_file "$rule"
      ;;
  esac
done

((${#files[@]} > 0)) || fail 'allowlist resolved to no files'
mapfile -t files < <(printf '%s\n' "${files[@]}" | sort)

if [[ "$dry_run" == true ]]; then
  printf 'export-public: dry-run; would export %s file(s)\n' "${#files[@]}"
  printf 'would export: %s\n' "${files[@]}"
  exit 0
fi

[[ "$output_requested" == true && -n "$output_dir" ]] || fail 'output directory is required for a real export'

validate_raw_output_path() {
  local raw_path=$1
  local current=/
  local component
  local components=()
  if [[ "$raw_path" != /* ]]; then
    raw_path="$PWD/$raw_path"
  fi
  IFS='/' read -r -a components <<< "${raw_path#/}"
  for component in "${components[@]}"; do
    case "$component" in
      ''|.) continue ;;
      ..)
        current=$(dirname -- "$current")
        ;;
      *)
        current="$current/$component"
        [[ ! -L "$current" ]] || fail "output path contains a symlink component: $current"
        ;;
    esac
  done
}

validate_raw_output_path "$output_dir"
output_path=$(realpath -m -- "$output_dir") || fail "cannot resolve output directory: $output_dir"
case "$output_path" in
  "$root_real"|"$root_real"/*) fail 'output directory must be outside the source root' ;;
esac

[[ ! -e "$output_path" && ! -L "$output_path" ]] || fail "output path must be absent: $output_dir"
parent_dir=$(dirname -- "$output_path")
[[ -d "$parent_dir" ]] || fail "output parent directory does not exist: $parent_dir"

staging_path=
cleanup_staging() {
  local status=$?
  if [[ -n "$staging_path" && -e "$staging_path" ]]; then
    rm -rf -- "$staging_path"
  fi
  exit "$status"
}
trap cleanup_staging EXIT INT TERM HUP

umask 077
staging_path=$(mktemp -d -- "$parent_dir/.$(basename -- "$output_path").staging.XXXXXX") || fail 'cannot create private staging directory'
chmod 700 -- "$staging_path" || fail 'cannot secure private staging directory'

for relative_path in "${files[@]}"; do
  destination="$staging_path/$relative_path"
  mkdir -p -- "$(dirname -- "$destination")"
  cp -p -- "$root_dir/$relative_path" "$destination"
done

printf 'export-public: running publicscan\n'
if ! (cd -- "$root_dir" && go run ./cmd/publicscan "$staging_path"); then
  fail 'publicscan rejected staged export'
fi

if ! mv -T --no-clobber -- "$staging_path" "$output_path"; then
  fail "cannot publish export without replacing existing output: $output_dir"
fi
staging_path=

printf 'export-public: exported %s file(s) to %s\n' "${#files[@]}" "$output_path"
printf 'export-public: publicscan=pass\n'
