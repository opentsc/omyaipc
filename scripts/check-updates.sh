#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
json_mode=false

usage() {
  printf 'usage: %s [--json]\n' "${BASH_SOURCE[0]}"
}

for argument in "$@"; do
  case "$argument" in
    --json) json_mode=true ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; exit 2 ;;
  esac
done

if [[ ! -d "$root_dir" || ! -d "$root_dir/members" ]]; then
  printf 'check-updates: malformed project root\n' >&2
  exit 2
fi

json_escape() {
  local value=$1
  value=${value//\\/\\\\}
  value=${value//\"/\\\"}
  value=${value//$'\n'/ }
  value=${value//$'\r'/ }
  printf '%s' "$value"
}

known_commands=(opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo)
declare -A installed_status=()
declare -A installed_version=()
declare -A references=()

for command_name in "${known_commands[@]}"; do
  if [[ ! -f "$root_dir/members/$command_name/README.md" ]]; then
    printf 'check-updates: malformed project, missing member page: %s\n' "$command_name" >&2
    exit 2
  fi
done

probe_version() {
  local command_name=$1
  local version_output status
  if ! command -v "$command_name" >/dev/null 2>&1; then
    installed_status["$command_name"]=absent
    installed_version["$command_name"]=unavailable
    return
  fi
  set +e
  if command -v timeout >/dev/null 2>&1; then
    version_output=$(timeout 5 "$command_name" --version 2>&1)
    status=$?
  else
    version_output=$("$command_name" --version 2>&1)
    status=$?
  fi
  set -e
  version_output=${version_output%%$'\n'*}
  if [[ $status -eq 0 && -n "$version_output" ]]; then
    installed_status["$command_name"]=present
    installed_version["$command_name"]=$version_output
  else
    installed_status["$command_name"]=present
    installed_version["$command_name"]=unavailable
  fi
}

for command_name in "${known_commands[@]}"; do
  probe_version "$command_name"
  page="$root_dir/members/$command_name/README.md"
  reference=$(grep -oE 'https://[^)>[:space:]]+' "$page" 2>/dev/null | head -n 1 || true)
  reference=${reference%%\>}
  references["$command_name"]=${reference:-unavailable}
done

proxy_status=unconfigured
for proxy_variable in HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy; do
  if [[ -n ${!proxy_variable:-} ]]; then
    proxy_status=configured
    break
  fi
done

network_status=unavailable
network_reason=unavailable
checked_reference=unavailable
if [[ -n ${OMYAIPC_OFFLINE:-} ]]; then
  network_reason=offline
elif command -v curl >/dev/null 2>&1; then
  for command_name in "${known_commands[@]}"; do
    reference=${references[$command_name]}
    [[ "$reference" == unavailable ]] && continue
    checked_reference=$reference
    if curl -q --head --silent --show-error --location --fail \
        --connect-timeout 2 --max-time 4 "$reference" >/dev/null 2>&1; then
      network_status=online
      network_reason=reachable
      break
    fi
  done
  [[ "$network_status" == online ]] || network_reason=unreachable
elif command -v wget >/dev/null 2>&1; then
  for command_name in "${known_commands[@]}"; do
    reference=${references[$command_name]}
    [[ "$reference" == unavailable ]] && continue
    checked_reference=$reference
    if wget --spider --quiet --timeout=4 "$reference" >/dev/null 2>&1; then
      network_status=online
      network_reason=reachable
      break
    fi
  done
  [[ "$network_status" == online ]] || network_reason=unreachable
else
  network_reason=no-client
fi

overall_status=ok
[[ "$network_status" == online ]] || overall_status=warning

if [[ "$json_mode" == true ]]; then
  printf '{"status":"%s","network":{"status":"%s","reason":"%s","proxy":"%s","checked_reference":"' \
    "$overall_status" "$network_status" "$network_reason" "$proxy_status"
  json_escape "$checked_reference"
  printf '"},"members":['
  first=true
  for command_name in "${known_commands[@]}"; do
    [[ "$first" == false ]] && printf ','
    first=false
    printf '{"id":"%s","status":"%s","version":"' \
      "$command_name" "${installed_status[$command_name]}"
    json_escape "${installed_version[$command_name]}"
    printf '","reference":"'
    json_escape "${references[$command_name]}"
    printf '"}'
  done
  printf ']}\n'
else
  printf 'status: %s\n' "$overall_status"
  printf 'network: %s (%s), proxy: %s\n' "$network_status" "$network_reason" "$proxy_status"
  for command_name in "${known_commands[@]}"; do
    printf '%s: %s version=%s reference=%s\n' "$command_name" \
      "${installed_status[$command_name]}" "${installed_version[$command_name]}" "${references[$command_name]}"
  done
fi

exit 0
