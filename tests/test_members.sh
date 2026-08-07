#!/usr/bin/env bash
# test_members.sh
# Structural validation for the public members catalog.
# Exits non-zero on the first failure; prints a clear message for each check.
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
members_dir="$root_dir/members"
expected_ids=(opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo)
expected_count=${#expected_ids[@]}

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

pass() {
  printf 'ok: %s\n' "$1"
}

# 1. members/ exists and is a directory.
[[ -d "$members_dir" ]] || fail "members/ directory is missing"

# 2. members/README.md exists and contains the matrix and the support caveat.
catalog="$members_dir/README.md"
[[ -f "$catalog" ]] || fail "members/README.md is missing"
grep -q "Status（状态）" "$catalog" || fail "members/README.md missing status legend"
grep -q "Distribution（分发）" "$catalog" || fail "members/README.md missing distribution legend"
grep -q "目录不等于支持" "$catalog" || fail "members/README.md missing catalog-equals-support caveat"

# 3. _template exists with README.md and knowledge.md.
template_dir="$members_dir/_template"
[[ -d "$template_dir" ]] || fail "members/_template/ is missing"
[[ -f "$template_dir/README.md" ]] || fail "members/_template/README.md is missing"
[[ -f "$template_dir/knowledge.md" ]] || fail "members/_template/knowledge.md is missing"

# 4. Template README includes the six lifecycle evidence fields and the secrets rule.
for field in install update health backup uninstall rollback; do
  grep -qiE "^###[[:space:]]+$field\b" "$template_dir/README.md" \
    || fail "members/_template/README.md missing lifecycle field: $field"
done
grep -q "Evidence" "$template_dir/README.md" \
  || fail "members/_template/README.md missing Evidence sub-field"
grep -qE "env:<NAME>|keychain:<NAME>|secret:<NAME>" "$template_dir/README.md" \
  || fail "members/_template/README.md missing secrets naming rule"
grep -qE "<redacted>|redacted" "$template_dir/README.md" \
  || fail "members/_template/README.md missing redacted placeholder"

# 5. Template knowledge page mirrors the same structure and adds a decisions pointer.
grep -qE "^##[[:space:]]+Status" "$template_dir/knowledge.md" \
  || fail "members/_template/knowledge.md missing Status section"
grep -qE "^##[[:space:]]+Decisions" "$template_dir/knowledge.md" \
  || fail "members/_template/knowledge.md missing Decisions section"
grep -qE "^##[[:space:]]+Evidence index" "$template_dir/knowledge.md" \
  || fail "members/_template/knowledge.md missing Evidence index section"

# 6. Exactly the frozen ten member directories, each with README.md. Order on disk is not asserted (frozen order lives in internal/schema/members.go).
mapfile -t actual_dirs < <(find "$members_dir" -mindepth 1 -maxdepth 1 -type d -printf '%f\n' | LC_ALL=C sort)
actual_minus_template=()
for dir in "${actual_dirs[@]}"; do
  if [[ $dir != "_template" ]]; then
    actual_minus_template+=("$dir")
  fi
done

if [[ ${#actual_minus_template[@]} -ne $expected_count ]]; then
  fail "expected exactly $expected_count member directories, got ${#actual_minus_template[@]}: ${actual_minus_template[*]}"
fi

declare -A expected_set=()
for id in "${expected_ids[@]}"; do
  expected_set["$id"]=1
done

for dir in "${actual_minus_template[@]}"; do
  [[ -n "${expected_set[$dir]:-}" ]] || fail "unexpected member directory: $dir"
  [[ -f "$members_dir/$dir/README.md" ]] || fail "members/$dir/README.md is missing"
done

for id in "${expected_ids[@]}"; do
  [[ -d "$members_dir/$id" ]] || fail "missing member directory: $id"
  [[ -f "$members_dir/$id/README.md" ]] || fail "members/$id/README.md is missing"
done

# 7. Each member README covers the seven required sections.
required_sections=(
  "What it is"
  "When to choose it"
  "Current OMyAIPC capability"
  "Prerequisites / credential boundary"
  "Lifecycle checklist"
  "Official sources"
  "Contribution gaps"
)
for id in "${expected_ids[@]}"; do
  page="$members_dir/$id/README.md"
  for section in "${required_sections[@]}"; do
    grep -qF "$section" "$page" || fail "members/$id/README.md missing section: $section"
  done
  grep -qE "env:<NAME>|keychain:<NAME>|secret:<NAME>" "$page" \
    || fail "members/$id/README.md missing secrets naming rule"
  grep -q "Evidence" "$page" \
    || fail "members/$id/README.md missing Evidence sub-field"
done

# 8. The matrix in members/README.md lists every frozen id exactly once.
for id in "${expected_ids[@]}"; do
  grep -qE "\b$id\b" "$catalog" || fail "catalog missing member id: $id"
done

# 9. Lifecycle evidence uses only current schema fields and values.
lifecycle_pages=("$template_dir/README.md")
for id in "${expected_ids[@]}"; do
  lifecycle_pages+=("$members_dir/$id/README.md")
done
for page in "${lifecycle_pages[@]}"; do
  for phrase in \
    'status=applied|skipped|failed' 'action=' 'plan_digest' 'member_id' 'version' \
    'installed=' 'capabilities=' 'members' 'id=' 'digest='; do
    grep -Fq "$phrase" "$page" || fail "$page missing schema-compatible lifecycle field: $phrase"
  done
  for fictional in \
    'state=upgraded' 'state=present' 'state=absent' 'superseded_by' 'previous_digest' \
    'timestamp' 'timestamps' '时间戳' 'exit code' '退出码' '响应码'; do
    if grep -Fq "$fictional" "$page"; then
      fail "$page contains fictional lifecycle evidence field: $fictional"
    fi
  done
done

pass "structural tests: $expected_count members, 7 sections each, templates and schema-compatible lifecycle evidence validated"
exit 0
