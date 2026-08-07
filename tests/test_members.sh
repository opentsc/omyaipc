#!/usr/bin/env bash
# test_members.sh
# Structural validation for the public members catalog.
# Exits non-zero on the first failure; prints a clear message for each check.
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
members_dir="$root_dir/members"
expected_ids=(opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo)
expected_count=${#expected_ids[@]}

# Exact frozen {id, status, distribution} tuples. The matrix in members/README.md
# must reproduce this list line for line, in order, with no substitutions.
expected_tuples=(
  "opencode recommended official"
  "claude guided official"
  "codex guided official"
  "paperclip guided official"
  "workbuddy cataloged official"
  "ulw cataloged experimental"
  "pi cataloged official"
  "ollama detectable local"
  "comfyui cataloged local"
  "paseo cataloged experimental"
)

# OpenCode is the only member allowed to reference the narrow cmd/omyaipc
# lifecycle commands. These four strings are the exact form the public pages
# must use.
opencode_install_cmd='go run ./cmd/omyaipc install [--version x.y.z]'
opencode_upgrade_cmd='go run ./cmd/omyaipc upgrade [--version x.y.z]'
opencode_rollback_cmd='go run ./cmd/omyaipc rollback'
opencode_uninstall_cmd='go run ./cmd/omyaipc uninstall'

# Finite set of forbidden install markers. Only exact substrings are checked.
# The catalog, root README, and OpenCode member page are exempt from the
# cmd/omyaipc four (allowed as documented exceptions) but every member page
# must be free of all of these.
forbidden_command_markers=(
  'cmd/omyaipc install'
  'cmd/omyaipc upgrade'
  'cmd/omyaipc rollback'
  'cmd/omyaipc uninstall'
  'apt install'
  'apt-get install'
  'brew install'
  'dnf install'
  'yum install'
  'pacman -S '
  'zypper install'
  'npm install -g'
  'pip install '
  'pip3 install '
  'cargo install '
)

# Positive structured-receipt evidence fields. Template and every non-opencode
# member page must reference each of these (they describe the future shared Go
# engine). OpenCode must NOT carry any of these as positive evidence.
positive_evidence_fields=(
  'status=applied|skipped|failed'
  'action='
  'plan_digest'
  'member_id'
  'version='
  'installed='
  'capabilities='
  'members'
  'id='
  'digest=sha256:'
)

# Reference fields. Template and every non-opencode member page reference
# install-receipt.json / install-lock.json by name; OpenCode must cite the
# same names in its explicit absence wording. `journal` is an opencode-only
# absence citation.
referenced_fields=(
  'install-receipt.json'
  'install-lock.json'
)

# Phrases that must never appear in any members page (drift / fabricated fields).
fictional_fields=(
  'state=upgraded'
  'state=present'
  'state=absent'
  'superseded_by'
  'previous_digest'
  'timestamp'
  'timestamps'
  '时间戳'
  'exit code'
  '退出码'
  '响应码'
)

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
grep -qF "$opencode_install_cmd" "$catalog" \
  || fail "members/README.md missing the opencode install command"
grep -qF "$opencode_upgrade_cmd" "$catalog" \
  || fail "members/README.md missing the opencode upgrade command"
grep -qF "$opencode_rollback_cmd" "$catalog" \
  || fail "members/README.md missing the opencode rollback command"
grep -qF "$opencode_uninstall_cmd" "$catalog" \
  || fail "members/README.md missing the opencode uninstall command"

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

# 6. Exactly the frozen ten member directories, each with README.md.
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

# 8. The matrix in members/README.md lists every frozen id exactly once and in
# the exact order of FrozenMemberIDs.
mapfile -t matrix_rows < <(awk '/^\|[[:space:]]*[A-Za-z0-9_-]+[[:space:]]*\|[[:space:]]*(cataloged|detectable|guided|managed|recommended)[[:space:]]*\|/ {print}' "$catalog")
if [[ ${#matrix_rows[@]} -ne $expected_count ]]; then
  fail "catalog matrix has ${#matrix_rows[@]} data rows, expected $expected_count"
fi

declare -A seen_in_catalog=()
for id in "${expected_ids[@]}"; do
  grep -qE "\b$id\b" "$catalog" || fail "catalog missing member id: $id"
  count=$(printf '%s\n' "${matrix_rows[@]}" | grep -cE "\|[[:space:]]*$id[[:space:]]*\|" || true)
  [[ "$count" == 1 ]] || fail "catalog matrix id $id appears $count times; must be exactly 1"
  seen_in_catalog["$id"]=1
done

for index in "${!expected_ids[@]}"; do
  expected_id="${expected_ids[$index]}"
  row="${matrix_rows[$index]}"
  if [[ "$row" != *"| $expected_id |"* ]]; then
    fail "matrix row $((index + 1)) does not match frozen order: expected '$expected_id', got '$row'"
  fi
done

# 8b. Each row's {id, status, distribution} tuple must match the frozen
# expected_tuples list line-for-line. This is asserted independently of the
# Status/Distribution value-set check below.
for index in "${!expected_tuples[@]}"; do
  expected_tuple="${expected_tuples[$index]}"
  read -r expected_id expected_status expected_distribution <<<"$expected_tuple"
  row="${matrix_rows[$index]}"
  row_id=$(printf '%s\n' "$row" | awk -F'|' 'NR==1 {gsub(/^ +| +$/, "", $2); print $2}')
  row_status=$(printf '%s\n' "$row" | awk -F'|' 'NR==1 {gsub(/^ +| +$/, "", $3); print $3}')
  row_distribution=$(printf '%s\n' "$row" | awk -F'|' 'NR==1 {gsub(/^ +| +$/, "", $4); print $4}')
  if [[ "$row_id" != "$expected_id" || "$row_status" != "$expected_status" || "$row_distribution" != "$expected_distribution" ]]; then
    fail "matrix row $((index + 1)) tuple mismatch: expected '$expected_id $expected_status $expected_distribution', got '$row_id $row_status $row_distribution'"
  fi
done

# Valid Status and Distribution values.
valid_statuses="cataloged|detectable|guided|managed|recommended"
valid_distributions="official|local|experimental"
declare -A row_statuses=()
for row in "${matrix_rows[@]}"; do
  status=$(printf '%s\n' "$row" | awk -F'|' 'NR==1 {gsub(/^ +| +$/, "", $3); print $3}')
  distribution=$(printf '%s\n' "$row" | awk -F'|' 'NR==1 {gsub(/^ +| +$/, "", $4); print $4}')
  [[ -n "$status" ]] || fail "matrix row missing status: $row"
  [[ -n "$distribution" ]] || fail "matrix row missing distribution: $row"
  if ! [[ "$status" =~ ^($valid_statuses)$ ]]; then
    fail "matrix row has invalid status '$status': $row"
  fi
  if ! [[ "$distribution" =~ ^($valid_distributions)$ ]]; then
    fail "matrix row has invalid distribution '$distribution': $row"
  fi
  prior=${row_statuses["$status"]:-0}
  row_statuses["$status"]=$(( prior + 1 ))
done

recommended_count=${row_statuses["recommended"]:-0}
[[ "$recommended_count" -eq 1 ]] \
  || fail "exactly one matrix row must have status 'recommended', found $recommended_count"

recommended_id=$(printf '%s\n' "${matrix_rows[@]}" \
  | awk -F'|' '$3 ~ /^[[:space:]]*recommended[[:space:]]*$/ {gsub(/^[[:space:]]+|[[:space:]]+$/, "", $2); print $2; exit}')
[[ "$recommended_id" == "opencode" ]] \
  || fail "the single recommended row must be opencode, found '$recommended_id'"

opencode_page="$members_dir/opencode/README.md"
grep -qE "\|[[:space:]]+narrow[[:space:]]+\|" "$opencode_page" \
  || fail "opencode page must declare at least one narrow capability row"

# 9. Lifecycle evidence assertions. Each positive-evidence and referenced
# field is asserted independently per page: a single missing field produces a
# single failure with the field name attached. Template and every non-opencode
# member page carry the structured future receipt fields; OpenCode is asserted
# separately against the narrow slice contract.
declare -a future_receipt_pages=("$template_dir/README.md")
for id in "${expected_ids[@]}"; do
  if [[ "$id" != "opencode" ]]; then
    future_receipt_pages+=("$members_dir/$id/README.md")
  fi
done

for page in "${future_receipt_pages[@]}"; do
  for phrase in "${positive_evidence_fields[@]}" "${referenced_fields[@]}"; do
    grep -Fq "$phrase" "$page" || fail "$page missing structured lifecycle field: $phrase"
  done
  for fictional in "${fictional_fields[@]}"; do
    if grep -Fq "$fictional" "$page"; then
      fail "$page contains fictional lifecycle evidence field: $fictional"
    fi
  done
done

# 10. OpenCode narrow slice contract. Each rule is checked independently so a
# single failing rule yields a single precise error message.
opencode_page="$members_dir/opencode/README.md"
for cmd in "$opencode_install_cmd" "$opencode_upgrade_cmd" \
           "$opencode_rollback_cmd" "$opencode_uninstall_cmd"; do
  grep -qF "$cmd" "$opencode_page" \
    || fail "opencode page missing exact narrow command: $cmd"
done

grep -qE "installed[[:space:]]+<v>[[:space:]]+sha256:<64hex>" "$opencode_page" \
  || fail "opencode install evidence must use 'installed <v> sha256:<64hex>' digest stdout format"
grep -qE "upgraded[[:space:]]+<v>[[:space:]]+sha256:<64hex>" "$opencode_page" \
  || fail "opencode upgrade evidence must use 'upgraded <v> sha256:<64hex>' digest stdout format"
grep -qE "rolled back to[[:space:]]+<v>" "$opencode_page" \
  || fail "opencode rollback evidence must use 'rolled back to <v>' stdout format"
grep -qF "uninstalled" "$opencode_page" \
  || fail "opencode uninstall evidence must reference the 'uninstalled' stdout line"
grep -qF "<new-path> --version" "$opencode_page" \
  || fail "opencode upgrade step must use the '<new-path> --version' verification form"

# Referenced fields must appear in the explicit absence wording on the opencode
# page. Each field is checked independently.
for phrase in 'install-receipt.json' 'install-lock.json' 'journal'; do
  grep -qF "$phrase" "$opencode_page" \
    || fail "opencode page must explicitly cite $phrase as absent in the narrow slice"
done

for phrase in 'install-receipt.json' 'install-lock.json' 'journal'; do
  if ! grep -qE "不写.*${phrase//./\\.}" "$opencode_page"; then
    fail "opencode page must explicitly pair '$phrase' with a '不写' denial on the same line"
  fi
done

assert_opencode_positive_fields_in_denial() {
  local source=$1
  local positive_field line
  for positive_field in "${positive_evidence_fields[@]}"; do
    while IFS= read -r line || [[ -n "$line" ]]; do
      if [[ "$line" == *"$positive_field"* ]] \
         && ! [[ "$line" =~ (不写|不附|不创建|不提供) ]]; then
        fail "$source: line contains positive-evidence field '$positive_field' without denial marker: $line"
      fi
    done < "$source"
  done
}

assert_opencode_positive_fields_in_denial "$opencode_page"

trailing_fixture=$(mktemp)
no_newline_fixture=$(mktemp)
trap 'rm -f -- "$trailing_fixture" "$no_newline_fixture"' EXIT

cp "$opencode_page" "$trailing_fixture"
printf '%s\n' 'regression trailing newline: plan_digest=sha256:deadbeefcafebabe1234567890abcdef' >> "$trailing_fixture"
if ( assert_opencode_positive_fields_in_denial "$trailing_fixture" ) 2>/dev/null; then
  fail "regression (trailing newline): positive plan_digest must be rejected by the helper"
fi

cp "$opencode_page" "$no_newline_fixture"
sed -i -e '$d' "$no_newline_fixture"
printf '%s' 'regression no trailing newline: plan_digest=sha256:deadbeefcafebabe1234567890abcdef' >> "$no_newline_fixture"
if ( assert_opencode_positive_fields_in_denial "$no_newline_fixture" ) 2>/dev/null; then
  fail "regression (no trailing newline): positive plan_digest as unterminated final line must be rejected by the helper"
fi

rm -f -- "$trailing_fixture" "$no_newline_fixture"
trap - EXIT

# 11. No member page other than opencode may reference a cmd/omyaipc command
# or any other install/upgrade/rollback/uninstall marker from the documented
# finite list. Each marker is checked independently per page.
for id in "${expected_ids[@]}"; do
  if [[ "$id" == "opencode" ]]; then continue; fi
  page="$members_dir/$id/README.md"
  for marker in "${forbidden_command_markers[@]}"; do
    if grep -qF "$marker" "$page"; then
      fail "$page contains forbidden install/upgrade/rollback/uninstall marker: $marker"
    fi
  done
done

# 12. members/README.md itself must not embed any install/upgrade/rollback/
# uninstall marker from the documented finite list. The four opencode narrow
# commands are tolerated because they are the documented exception and are
# asserted above.
catalog_forbidden_markers=()
for marker in "${forbidden_command_markers[@]}"; do
  case "$marker" in
    'cmd/omyaipc install'|'cmd/omyaipc upgrade'|'cmd/omyaipc rollback'|'cmd/omyaipc uninstall')
      ;;
    *)
      catalog_forbidden_markers+=("$marker")
      ;;
  esac
done
for marker in "${catalog_forbidden_markers[@]}"; do
  if grep -qF "$marker" "$catalog"; then
    fail "members/README.md contains forbidden install/upgrade/rollback/uninstall marker: $marker"
  fi
done

pass "structural tests: $expected_count members, exact frozen {id,status,distribution} tuples, opencode narrow slice contract, non-opencode pages free of documented install markers"
exit 0
