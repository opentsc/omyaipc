#!/usr/bin/env bash
set -euo pipefail

root_dir=${OMYAIPC_CHECK_UPDATES_ROOT:-$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)}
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
declare -A first_reference=()
declare -A reference_count=()
declare -A reference_url=()
declare -A reference_status=()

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

proxy_status=unconfigured
for proxy_variable in HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy; do
  if [[ -n ${!proxy_variable:-} ]]; then
    proxy_status=configured
    break
  fi
done

offline_mode=false
if [[ -n ${OMYAIPC_OFFLINE:-} ]]; then
  offline_mode=true
fi
curl_client=false
if command -v curl >/dev/null 2>&1; then
  curl_client=true
elif command -v wget >/dev/null 2>&1; then
  curl_client=true
fi

reference_problem=false
unreachable_reference=false
offline_reference=false
for command_name in "${known_commands[@]}"; do
  probe_version "$command_name"
  page="$root_dir/members/$command_name/README.md"
  mapfile -t page_references < <(grep -oE 'https://[^)>[:space:]]+' "$page" 2>/dev/null | sed 's/>$//' || true)
  if [[ ${#page_references[@]} -eq 0 ]]; then
    page_references=(unavailable)
  fi
  reference_count["$command_name"]=${#page_references[@]}
  first_reference["$command_name"]=${page_references[0]}
  for index in "${!page_references[@]}"; do
    reference=${page_references[$index]}
    key="$command_name:$index"
    reference_url["$key"]=$reference
    result=reachable
    if [[ "$reference" == unavailable ]]; then
      result=invalid
    elif [[ "$reference" == *example.invalid* || "$reference" == *example.com* || "$reference" == */example/* ]]; then
      result=placeholder
    else
      host=${reference#https://}
      host=${host%%/*}
      if [[ "$reference" != https://* || -z "$host" || ! "$host" =~ ^[A-Za-z0-9.-]+$ ]]; then
        result=invalid
      elif [[ "$offline_mode" == true || "$curl_client" == false ]]; then
        result=offline
        offline_reference=true
      elif command -v curl >/dev/null 2>&1; then
        http_status=
        set +e
        http_status=$(curl -q --head --silent --show-error --location \
          --output /dev/null --write-out '%{http_code}' \
          --connect-timeout 2 --max-time 4 "$reference" 2>/dev/null)
        status=$?
        set -e
        if [[ "$http_status" == 401 || "$http_status" == 403 ]]; then
          result=gated
        elif [[ $status -ne 0 || ! "$http_status" =~ ^[0-9][0-9][0-9]$ || "$http_status" == 000 || "$http_status" -ge 400 ]]; then
          result=unreachable
        fi
      else
        set +e
        wget --spider --quiet --timeout=4 "$reference" >/dev/null 2>&1
        status=$?
        set -e
        [[ $status -eq 0 ]] || result=unreachable
      fi
    fi
    reference_status["$key"]=$result
    case "$result" in
      placeholder|invalid) reference_problem=true ;;
      unreachable) reference_problem=true; unreachable_reference=true ;;
      offline) offline_reference=true ;;
      gated) ;;
    esac
  done
done

network_status=online
network_reason=reachable
if [[ "$offline_mode" == true || "$curl_client" == false ]]; then
  network_status=offline
  network_reason=offline
elif [[ "$unreachable_reference" == true ]]; then
  network_status=degraded
  network_reason=unreachable
fi

overall_status=ok
if [[ "$reference_problem" == true ]]; then
  overall_status=degraded
elif [[ "$offline_reference" == true ]]; then
  overall_status=warning
fi

if [[ "$json_mode" == true ]]; then
  printf '{"status":"%s","network":{"status":"%s","reason":"%s","proxy":"%s"},"members":[' \
    "$overall_status" "$network_status" "$network_reason" "$proxy_status"
  first=true
  for command_name in "${known_commands[@]}"; do
    [[ "$first" == false ]] && printf ','
    first=false
    printf '{"id":"%s","status":"%s","version":"' "$command_name" "${installed_status[$command_name]}"
    json_escape "${installed_version[$command_name]}"
    printf '","reference":"'
    json_escape "${first_reference[$command_name]}"
    printf '","references":['
    for ((index = 0; index < reference_count[$command_name]; index++)); do
      [[ $index -gt 0 ]] && printf ','
      key="$command_name:$index"
      printf '{"url":"'
      json_escape "${reference_url[$key]}"
      printf '","status":"%s"}' "${reference_status[$key]}"
    done
    printf ']}'
  done
  printf ']}\n'
else
  printf 'status: %s\n' "$overall_status"
  printf 'network: %s (%s), proxy: %s\n' "$network_status" "$network_reason" "$proxy_status"
  for command_name in "${known_commands[@]}"; do
    printf '%s: %s version=%s reference=%s\n' "$command_name" \
      "${installed_status[$command_name]}" "${installed_version[$command_name]}" "${first_reference[$command_name]}"
    for ((index = 0; index < reference_count[$command_name]; index++)); do
      key="$command_name:$index"
      printf '  upstream[%d]: %s (%s)\n' "$index" "${reference_url[$key]}" "${reference_status[$key]}"
    done
  done
fi

if [[ "$overall_status" == degraded ]]; then
  exit 1
fi
exit 0
