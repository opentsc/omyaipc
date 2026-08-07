#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
checker="$root_dir/scripts/omyaipc-check-updates.sh"
fake_bin=$(mktemp -d)
temporary_root=$(mktemp -d)
trap 'rm -rf -- "$fake_bin" "$temporary_root"' EXIT INT TERM HUP

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

[[ -x "$checker" ]] || fail "scripts/omyaipc-check-updates.sh is missing or not executable"

for id in opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo; do
  cat >"$fake_bin/$id" <<EOF
#!/usr/bin/env bash
set -euo pipefail
if [[ \${1:-} == --version ]]; then
  printf 'fixture-$id 1.2.3\\n'
  exit 0
fi
printf 'unexpected invocation: %s\\n' "\${1:-}" >&2
exit 64
EOF
  chmod +x "$fake_bin/$id"
done

output=$(OMYAIPC_OFFLINE=1 PATH="$fake_bin:$PATH" "$checker" --json) \
  || fail "offline check-updates returned a non-zero status"
grep -Fq '"status":"warning"' <<<"$output" \
  || fail "offline check-updates did not report warning upstream status"
grep -Fq '"reason":"offline"' <<<"$output" \
  || fail "offline check-updates did not report the offline reason"
for id in opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo; do
  grep -Fq "fixture-$id 1.2.3" <<<"$output" \
    || fail "check-updates did not report the installed version for $id"
done

make_fixture() {
  local destination=$1
  mkdir -p "$destination/members" "$destination/scripts"
  cp -a "$root_dir/members/." "$destination/members/"
  cp "$checker" "$destination/scripts/omyaipc-check-updates.sh"
  chmod +x "$destination/scripts/omyaipc-check-updates.sh"
}

cat >"$fake_bin/curl" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
reference=${@: -1}
printf '%s\n' "$reference" >>"$OMYAIPC_CURL_LOG"
if [[ ${OMYAIPC_CURL_FAIL:-} == "$reference" ]]; then
  exit 7
fi
if [[ ${OMYAIPC_CURL_HTTP_REFERENCE:-} == "$reference" ]]; then
  printf '%s' "${OMYAIPC_CURL_HTTP_STATUS:-200}"
  if [[ ${OMYAIPC_CURL_HTTP_STATUS:-200} -ge 400 ]]; then
    exit 22
  fi
  exit 0
fi
printf '200'
exit 0
EOF
chmod +x "$fake_bin/curl"

fixture="$temporary_root/valid"
make_fixture "$fixture"
curl_log="$temporary_root/valid-curl.log"
output=$(OMYAIPC_CURL_LOG="$curl_log" PATH="$fake_bin:$PATH" "$fixture/scripts/omyaipc-check-updates.sh" --json) \
  || fail "reachable upstream fixture returned a non-zero status"
grep -Fq '"status":"ok"' <<<"$output" \
  || fail "reachable upstream fixture did not report ok status"
mapfile -t references < <(
  for id in opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo; do
    grep -hoE 'https://[^)>[:space:]]+' "$fixture/members/$id/README.md"
  done | sed 's/>$//' | sort -u
)
for reference in "${references[@]}"; do
  grep -Fqx "$reference" "$curl_log" || fail "check-updates did not independently probe $reference"
done

for http_status in 401 403; do
  fixture="$temporary_root/gated-$http_status"
  make_fixture "$fixture"
  cp "$root_dir/fixtures/check-updates/unreachable-member.md" "$fixture/members/pi/README.md"
  curl_log="$temporary_root/gated-$http_status-curl.log"
  output=$(OMYAIPC_CURL_HTTP_REFERENCE=https://www.pi.dev/docs/latest OMYAIPC_CURL_HTTP_STATUS=$http_status \
    OMYAIPC_CURL_LOG="$curl_log" PATH="$fake_bin:$PATH" "$fixture/scripts/omyaipc-check-updates.sh" --json) \
    || fail "gated $http_status upstream fixture returned a non-zero status"
  grep -Fq '"status":"ok"' <<<"$output" \
    || fail "gated $http_status upstream fixture did not report ok status"
  grep -Fq '"status":"gated"' <<<"$output" \
    || fail "gated $http_status upstream fixture did not identify HTTP $http_status as gated"
  grep -Fq '"network":{"status":"online","reason":"reachable"' <<<"$output" \
    || fail "gated $http_status upstream fixture did not keep the network reachable"
done

fixture="$temporary_root/not-found"
make_fixture "$fixture"
cp "$root_dir/fixtures/check-updates/unreachable-member.md" "$fixture/members/pi/README.md"
curl_log="$temporary_root/not-found-curl.log"
set +e
output=$(OMYAIPC_CURL_HTTP_REFERENCE=https://www.pi.dev/docs/latest OMYAIPC_CURL_HTTP_STATUS=404 \
  OMYAIPC_CURL_LOG="$curl_log" PATH="$fake_bin:$PATH" "$fixture/scripts/omyaipc-check-updates.sh" --json 2>&1)
status=$?
set -e
[[ $status -ne 0 ]] || fail "404 upstream fixture unexpectedly passed"
grep -Fq '"status":"degraded"' <<<"$output" \
  || fail "404 upstream fixture did not report degraded status"
grep -Fq 'unreachable' <<<"$output" || fail "404 upstream was not identified as unreachable"

fixture="$temporary_root/placeholder"
make_fixture "$fixture"
cp "$root_dir/fixtures/check-updates/placeholder-member.md" "$fixture/members/pi/README.md"
set +e
output=$(PATH="$fake_bin:$PATH" "$fixture/scripts/omyaipc-check-updates.sh" --json 2>&1)
status=$?
set -e
[[ $status -ne 0 ]] || fail "placeholder upstream fixture unexpectedly passed"
grep -Fq '"status":"degraded"' <<<"$output" \
  || fail "placeholder upstream fixture did not report degraded status"
grep -Fq 'placeholder' <<<"$output" || fail "placeholder upstream was not identified"

fixture="$temporary_root/unreachable"
make_fixture "$fixture"
cp "$root_dir/fixtures/check-updates/unreachable-member.md" "$fixture/members/pi/README.md"
curl_log="$temporary_root/unreachable-curl.log"
set +e
output=$(OMYAIPC_CURL_FAIL=https://www.pi.dev/docs/latest OMYAIPC_CURL_LOG="$curl_log" \
  PATH="$fake_bin:$PATH" "$fixture/scripts/omyaipc-check-updates.sh" --json 2>&1)
status=$?
set -e
[[ $status -ne 0 ]] || fail "unreachable upstream fixture unexpectedly passed"
grep -Fq '"status":"degraded"' <<<"$output" \
  || fail "unreachable upstream fixture did not report degraded status"
grep -Fq 'unreachable' <<<"$output" || fail "unreachable upstream was not identified"

printf 'check-updates fixture tests passed\n'
