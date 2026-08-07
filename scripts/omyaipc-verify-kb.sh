#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
json_mode=false
release_mode=false
failures=0
warnings=0
messages=()

usage() {
  printf 'usage: %s [--json] [--release]\n' "${BASH_SOURCE[0]}"
}

for argument in "$@"; do
  case "$argument" in
    --json) json_mode=true ;;
    --release) release_mode=true ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; exit 2 ;;
    esac
done

private_marker_count=0
for marker in inventory.md .opencode/skills/aitools-maintenance; do
  [[ -e "$root_dir/$marker" ]] && private_marker_count=$((private_marker_count + 1))
done

private_boundary_marker=
private_boundary_markers=(
  catalog.md logs backups runtime security paseo .omo .evidence local-state private-state
  opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo
)
for marker in "${private_boundary_markers[@]}"; do
  if [[ -e "$root_dir/$marker" ]]; then
    private_boundary_marker=$marker
    break
  fi
done
if [[ -z "$private_boundary_marker" ]]; then
  mapfile -t member_knowledge_markers < <(compgen -G "$root_dir/members/*/knowledge" || true)
  for marker_path in "${member_knowledge_markers[@]}"; do
    if [[ -e "$marker_path" ]]; then
      private_boundary_marker=${marker_path#"$root_dir/"}
      break
    fi
  done
fi
if [[ -z "$private_boundary_marker" ]]; then
  mapfile -t member_knowledge_index_markers < <(compgen -G "$root_dir/members/*/knowledge.md" || true)
  for marker_path in "${member_knowledge_index_markers[@]}"; do
    relative_marker=${marker_path#"$root_dir/"}
    [[ "$relative_marker" == 'members/_template/knowledge.md' ]] && continue
    if [[ -e "$marker_path" ]]; then
      private_boundary_marker=$relative_marker
      break
    fi
  done
fi
if [[ -z "$private_boundary_marker" && -d "$root_dir/.opencode" ]]; then
  while IFS= read -r marker_path; do
    relative_marker=${marker_path#"$root_dir/"}
    case "$relative_marker" in
      .opencode/skills|.opencode/skills/omyaipc-maintenance|.opencode/skills/omyaipc-maintenance/*)
        ;;
      *)
        private_boundary_marker=$relative_marker
        break
        ;;
    esac
  done < <(find "$root_dir/.opencode" -mindepth 1 -print)
fi

root_failure() {
  local message=$1
  if [[ "$json_mode" == true ]]; then
    printf '{"status":"error","failures":1,"warnings":0}\n'
  else
    printf 'FAIL: %s\nverify-kb: status=error failures=1 warnings=0\n' "$message"
  fi
  exit 2
}

public_marker_count=0
for marker in AGENTS.md governance/public-export-allowlist.txt .opencode/skills/omyaipc-maintenance/SKILL.md; do
  [[ -f "$root_dir/$marker" ]] && public_marker_count=$((public_marker_count + 1))
done

if [[ $private_marker_count -eq 1 ]]; then
  root_failure 'incomplete private root: exactly one canonical private marker is present'
elif [[ $private_marker_count -eq 0 && $public_marker_count -ne 3 ]]; then
  root_failure 'unknown project root: expected all public markers or both private canonical markers'
elif [[ $private_marker_count -eq 0 && -n "$private_boundary_marker" ]]; then
  root_failure "public root contains private-boundary marker: $private_boundary_marker"
fi

release_git_root() {
  local release_root=$1
  local expected_root
  local resolved_root
  if ! command -v git >/dev/null 2>&1; then
    printf 'FAIL: release tree is not a Git repository\n'
    return 1
  fi
  expected_root=$(realpath -e -- "$release_root") || {
    printf 'FAIL: release tree root cannot be resolved: %s\n' "$release_root"
    return 1
  }
  resolved_root=$(git -C "$release_root" rev-parse --show-toplevel 2>/dev/null) || {
    printf 'FAIL: release tree is not a Git repository\n'
    return 1
  }
  resolved_root=$(realpath -e -- "$resolved_root") || {
    printf 'FAIL: resolved Git root cannot be resolved\n'
    return 1
  }
  if [[ "$resolved_root" != "$expected_root" ]]; then
    printf 'FAIL: release tree Git root mismatch: expected %s, resolved %s\n' "$expected_root" "$resolved_root"
    return 1
  fi
  printf '%s\n' "$resolved_root"
}

release_git_check() {
  local release_root=$1
  local git_root
  local dirty_entry
  local status_output
  if ! git_root=$(release_git_root "$release_root"); then
    printf '%s\n' "$git_root"
    return 1
  fi
  if status_output=$(git -C "$git_root" status --porcelain --untracked-files=all 2>&1); then
    :
  else
    printf 'FAIL: Git status failed: %s\n' "$status_output"
    return 1
  fi
  dirty_entries=()
  if [[ -n "$status_output" ]]; then
    mapfile -t dirty_entries <<< "$status_output"
  fi
  for dirty_entry in "${dirty_entries[@]}"; do
    [[ -z "$dirty_entry" ]] && continue
    if [[ ${dirty_entry:0:2} == '??' ]]; then
      printf 'FAIL: release tree contains untracked file: %s\n' "${dirty_entry:3}"
    else
      printf 'FAIL: release tree contains dirty tracked files: %s\n' "$dirty_entry"
    fi
  done
  ((${#dirty_entries[@]} == 0))
}

private_root=false
[[ $private_marker_count -eq 2 ]] && private_root=true
if [[ "$private_root" == true && "${OMYAIPC_VERIFY_KB_RECURSION_GUARD:-}" != 1 ]]; then
  if [[ "$release_mode" == true ]]; then
    set +e
    private_release_output=$(release_git_check "$root_dir" 2>&1)
    private_release_status=$?
    set -e
    if [[ $private_release_status -ne 0 ]]; then
      if [[ "$json_mode" == true ]]; then
        printf '{"status":"error","failures":1,"warnings":0}\n'
      else
        printf '%s\nverify-kb: status=error failures=1 warnings=0\n' "$private_release_output"
      fi
      exit 1
    fi
  fi
  temporary_export_root=$(mktemp -d)
  cleanup_export() { local status=$?; rm -rf -- "$temporary_export_root"; exit "$status"; }
  trap cleanup_export EXIT INT TERM HUP
  exported_root="$temporary_export_root/public"
  set +e
  export_output=$(OMYAIPC_VERIFY_KB_RECURSION_GUARD=1 "$root_dir/scripts/export-public.sh" --output-dir "$exported_root" 2>&1)
  export_status=$?
  set -e
  if [[ $export_status -ne 0 ]]; then
    if [[ "$json_mode" == true ]]; then
      printf '{"status":"error","failures":1,"warnings":0}\n'
    else
      printf 'FAIL: public export failed\n%s\nverify-kb: status=error failures=1 warnings=0\n' "$export_output"
    fi
    exit 1
  fi
  if [[ "$release_mode" == true ]]; then
    if ! command -v go >/dev/null 2>&1; then
      if [[ "$json_mode" == true ]]; then
        printf '{"status":"error","failures":1,"warnings":0}\n'
      else
        printf 'FAIL: Go is required for current-tree public-safety validation\nverify-kb: status=error failures=1 warnings=0\n'
      fi
      exit 1
    fi
    set +e
    current_scan_output=$(cd -- "$root_dir" && go run ./cmd/publicscan "$exported_root" 2>&1)
    current_scan_status=$?
    set -e
    if [[ $current_scan_status -ne 0 ]]; then
      if [[ "$json_mode" == true ]]; then
        printf '{"status":"error","failures":1,"warnings":0}\n'
      else
        printf 'FAIL: current-tree publicscan failed: %s\nverify-kb: status=error failures=1 warnings=0\n' "$current_scan_output"
      fi
      exit 1
    fi
  fi
  delegated_arguments=()
  for argument in "$@"; do
    [[ "$argument" == '--release' ]] || delegated_arguments+=("$argument")
  done
  set +e
  delegated_output=$(OMYAIPC_VERIFY_KB_RECURSION_GUARD=1 "$exported_root/scripts/omyaipc-verify-kb.sh" "${delegated_arguments[@]}" 2>&1)
  delegated_status=$?
  set -e
  [[ -z "$delegated_output" ]] || printf '%s\n' "$delegated_output"
  exit "$delegated_status"
fi

if [[ ! -d "$root_dir" || ! -d "$root_dir/scripts" ]]; then
  printf 'verify-kb: malformed project root\n' >&2
  exit 2
fi

record_failure() {
  failures=$((failures + 1))
  messages+=("FAIL: $1")
}

record_warning() {
  warnings=$((warnings + 1))
  messages+=("WARN: $1")
}

require_file() {
  local relative_path=$1
  if [[ ! -f "$root_dir/$relative_path" ]]; then
    record_failure "required file is missing: $relative_path"
  fi
}

required_files=(
  README.md README.en.md CLAUDE.md PROJECT.md CONTRIBUTING.md SECURITY.md DATA-CLASSIFICATION.md
  CODE_OF_CONDUCT.md CHANGELOG.md docs/architecture.md docs/roadmap.md
  members/README.md members/_template/README.md members/_template/knowledge.md
  fixtures/schema/README.md
  docs/decisions/0001-lightweight-incubator.md docs/decisions/0002-linux-only-platform-scope.md
  scripts/inject-discussion-hash.sh
  .opencode/skills/omyaipc-maintenance/SKILL.md
  .opencode/skills/omyaipc-maintenance/references/onboarding.md
  .opencode/skills/omyaipc-maintenance/references/member-lifecycle.md
  .opencode/skills/omyaipc-maintenance/references/safety.md
  .opencode/skills/omyaipc-maintenance/references/troubleshooting.md
  .opencode/skills/omyaipc-maintenance/references/sedimentation.md
  .agents/skills/omyaipc-maintenance/SKILL.md .claude/skills/omyaipc-maintenance/SKILL.md
)
for relative_path in "${required_files[@]}"; do
  require_file "$relative_path"
done

expected_ids=(opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo)
members_dir="$root_dir/members"
if [[ ! -d "$members_dir" ]]; then
  record_failure 'members directory is missing'
else
  declare -A expected_set=()
  for id in "${expected_ids[@]}"; do
    expected_set["$id"]=1
    page="$members_dir/$id/README.md"
    [[ -d "$members_dir/$id" ]] || record_failure "member directory is missing: $id"
    [[ -f "$page" ]] || record_failure "member page is missing: members/$id/README.md"
  done
  for member_path in "$members_dir"/*; do
    [[ -d "$member_path" ]] || continue
    member_id=$(basename -- "$member_path")
    [[ "$member_id" == _template ]] && continue
    [[ -n ${expected_set[$member_id]:-} ]] || record_failure "unexpected member directory: $member_id"
  done
  member_count=0
  for member_path in "$members_dir"/*; do
    [[ -d "$member_path" ]] || continue
    [[ "$(basename -- "$member_path")" == _template ]] && continue
    member_count=$((member_count + 1))
  done
  [[ $member_count -eq ${#expected_ids[@]} ]] || \
    record_failure "expected exactly ${#expected_ids[@]} member directories, found $member_count"
fi

required_sections=(
  'What it is' 'When to choose it' 'Current OMyAIPC capability'
  'Prerequisites / credential boundary' 'Lifecycle checklist'
  'Official sources' 'Contribution gaps'
)
for id in "${expected_ids[@]}"; do
  page="$members_dir/$id/README.md"
  [[ -f "$page" ]] || continue
  for section in "${required_sections[@]}"; do
    grep -Fq "$section" "$page" || record_failure "members/$id/README.md missing section: $section"
  done
  grep -Fq 'Evidence' "$page" || record_failure "members/$id/README.md missing Evidence"
  for lifecycle_step in install update health backup uninstall rollback; do
    grep -qE "^###[[:space:]]+$lifecycle_step\b" "$page" || \
      record_failure "members/$id/README.md missing lifecycle step: $lifecycle_step"
  done
done

skill_dir="$root_dir/.opencode/skills/omyaipc-maintenance"
skill_file="$skill_dir/SKILL.md"
if [[ -f "$skill_file" ]]; then
  grep -q '^---$' "$skill_file" || record_failure 'skill frontmatter is missing'
  grep -q '^name:[[:space:]]*omyaipc-maintenance[[:space:]]*$' "$skill_file" || \
    record_failure 'skill frontmatter name does not match its directory'
  if ! grep -qE '^description:[[:space:]]*[^[:space:]]' "$skill_file"; then
    record_failure 'skill frontmatter description is empty'
  fi
else
  record_failure 'skill file is missing'
fi
references_dir="$skill_dir/references"
if [[ ! -d "$references_dir" ]]; then
  record_failure 'skill references directory is missing'
else
  reference_count=0
  for reference_path in "$references_dir"/*; do
    [[ -f "$reference_path" ]] || continue
    reference_count=$((reference_count + 1))
  done
  [[ $reference_count -gt 0 ]] || record_failure 'skill references directory is empty'
  for reference in onboarding.md member-lifecycle.md safety.md troubleshooting.md; do
    [[ -s "$references_dir/$reference" ]] || record_failure "skill reference is missing or empty: $reference"
  done
fi

check_markdown_links() {
  local file=$1
  local base_dir
  local match target resolved
  base_dir=$(dirname -- "$file")
  while IFS= read -r match; do
    target=${match#](}
    target=${target%)}
    target=${target%%[[:space:]]*}
    target=${target#<}
    target=${target%>}
    target=${target%%\#*}
    target=${target%%\?*}
    [[ -z "$target" ]] && continue
    case "$target" in
      '#'*|http://*|https://*|mailto:*|//*) continue ;;
      /*) record_failure "absolute Markdown link: ${file#$root_dir/} -> $target"; continue ;;
    esac
    resolved="$base_dir/$target"
    [[ -e "$resolved" ]] || record_failure "missing Markdown link: ${file#$root_dir/} -> $target"
  done < <(grep -oE '\]\([^)]*\)' "$file" || true)
}

markdown_roots=(README.md README.en.md CLAUDE.md PROJECT.md CONTRIBUTING.md SECURITY.md DATA-CLASSIFICATION.md CODE_OF_CONDUCT.md CHANGELOG.md docs members fixtures/schema .opencode .agents .claude)
for markdown_root in "${markdown_roots[@]}"; do
  if [[ -f "$root_dir/$markdown_root" ]]; then
    check_markdown_links "$root_dir/$markdown_root"
  elif [[ -d "$root_dir/$markdown_root" ]]; then
    while IFS= read -r markdown_file; do
      check_markdown_links "$markdown_file"
    done < <(find "$root_dir/$markdown_root" -type f -name '*.md' -print)
  fi
done

schema_kinds=(manifest observed plan receipt lock catalog)
schema_files=(
  fixtures/schema/desired-manifest.json fixtures/schema/observed-report.json
  fixtures/schema/canonical-plan.json fixtures/schema/install-receipt.json
  fixtures/schema/install-lock.json fixtures/schema/catalog.json
)
if ! command -v go >/dev/null 2>&1; then
  record_failure 'Go is required for schema validation but is not available'
else
  for index in "${!schema_kinds[@]}"; do
    kind=${schema_kinds[$index]}
    schema_file="$root_dir/${schema_files[$index]}"
    if [[ ! -f "$schema_file" ]]; then
      record_failure "schema fixture is missing: ${schema_files[$index]}"
    elif ! (cd -- "$root_dir" && go run ./cmd/schema-check "$kind" "${schema_files[$index]}" >/dev/null 2>&1); then
      record_failure "schema validation failed: $kind"
    fi
  done
fi

if [[ "$release_mode" == true ]]; then
  set +e
  release_output=$(release_git_check "$root_dir" 2>&1)
  release_status=$?
  set -e
  if [[ $release_status -ne 0 ]]; then
    while IFS= read -r release_message; do
      [[ -n "$release_message" ]] || continue
      record_failure "${release_message#FAIL: }"
    done <<< "$release_output"
  fi
  if command -v go >/dev/null 2>&1; then
    current_scan_output=$(cd -- "$root_dir" && go run ./cmd/publicscan "$root_dir" 2>&1) || {
      record_failure "current-tree publicscan failed: $current_scan_output"
    }
  else
    record_failure 'Go is required for current-tree public-safety validation'
  fi
fi

public_targets=(README.md README.en.md CLAUDE.md PROJECT.md CONTRIBUTING.md SECURITY.md DATA-CLASSIFICATION.md CODE_OF_CONDUCT.md CHANGELOG.md docs members .opencode .agents .claude scripts tests fixtures/public-safe)
if ! command -v go >/dev/null 2>&1; then
  record_failure 'Go is required for public-safety validation but is not available'
else
  for public_target in "${public_targets[@]}"; do
    if [[ ! -e "$root_dir/$public_target" ]]; then
      record_failure "public-safety target is missing: $public_target"
    elif ! (cd -- "$root_dir" && go run ./cmd/publicscan "$public_target" >/dev/null 2>&1); then
      record_failure "publicscan safety check failed: $public_target"
    fi
  done
fi

if [[ -x "$root_dir/scripts/qa-public-safety.sh" ]] && \
   ! (cd -- "$root_dir" && "$root_dir/scripts/qa-public-safety.sh" fixtures/public-safe >/dev/null 2>&1); then
  record_failure 'public-safety safe fixture check failed'
fi

status=ok
if [[ $failures -gt 0 ]]; then
  status=error
elif [[ $warnings -gt 0 ]]; then
  status=warning
fi

if [[ "$json_mode" == true ]]; then
  printf '{"status":"%s","failures":%d,"warnings":%d}\n' "$status" "$failures" "$warnings"
else
  for message in "${messages[@]}"; do
    printf '%s\n' "$message"
  done
  printf 'verify-kb: status=%s failures=%d warnings=%d\n' "$status" "$failures" "$warnings"
fi

if [[ $failures -gt 0 ]]; then
  exit 1
fi
exit 0
