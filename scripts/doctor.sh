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

if [[ ! -d "$root_dir" || ! -d "$root_dir/scripts" ]]; then
  printf 'doctor: malformed project root\n' >&2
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

os_name=unknown
architecture=unknown
critical=false
if os_name=$(uname -s 2>/dev/null) && architecture=$(uname -m 2>/dev/null); then
  :
else
  critical=true
fi

known_commands=(opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo)
declare -A command_status=()
for command_name in "${known_commands[@]}"; do
  if command -v "$command_name" >/dev/null 2>&1; then
    command_status["$command_name"]=present
  else
    command_status["$command_name"]=absent
  fi
done

git_status=absent
git_version=unavailable
if command -v git >/dev/null 2>&1; then
  git_status=present
  git_version=$(git --version 2>/dev/null | head -n 1 || true)
  [[ -n "$git_version" ]] || git_version=unavailable
fi

go_status=absent
go_version=unavailable
if command -v go >/dev/null 2>&1; then
  go_status=present
  go_version=$(go version 2>/dev/null | head -n 1 || true)
  [[ -n "$go_version" ]] || go_version=unavailable
fi

disk_status=unavailable
if command -v df >/dev/null 2>&1; then
  disk_available_kib=$(df -Pk "$root_dir" 2>/dev/null | awk 'NR > 1 {print $4; exit}' || true)
  if [[ "$disk_available_kib" =~ ^[0-9]+$ ]]; then
    disk_status=ok
  else
    disk_available_kib=unavailable
  fi
fi

proxy_status=unconfigured
for proxy_variable in HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy; do
  if [[ -n ${!proxy_variable:-} ]]; then
    proxy_status=configured
    break
  fi
done

network_status=unavailable
network_reason=unavailable
network_url=${OMYAIPC_NETWORK_URL:-https://github.com}
if [[ -n ${OMYAIPC_OFFLINE:-} ]]; then
  network_reason=offline
elif command -v curl >/dev/null 2>&1; then
  if curl -q --head --silent --show-error --location --fail \
      --connect-timeout 2 --max-time 4 "$network_url" >/dev/null 2>&1; then
    network_status=online
    network_reason=reachable
  else
    network_reason=unreachable
  fi
elif command -v wget >/dev/null 2>&1; then
  if wget --spider --quiet --timeout=4 "$network_url" >/dev/null 2>&1; then
    network_status=online
    network_reason=reachable
  else
    network_reason=unreachable
  fi
else
  network_reason=no-client
fi

overall_status=ok
if [[ "$critical" == true || "$network_status" != online ]]; then
  overall_status=warning
fi

if [[ "$json_mode" == true ]]; then
  printf '{"status":"%s","os":"' "$overall_status"
  json_escape "$os_name"
  printf '","arch":"'
  json_escape "$architecture"
  printf '","opencode":"%s","commands":{' "${command_status[opencode]}"
  first=true
  for command_name in "${known_commands[@]}"; do
    if [[ "$first" == false ]]; then
      printf ','
    fi
    first=false
    printf '"%s":"%s"' "$command_name" "${command_status[$command_name]}"
  done
  printf '},"git":{"status":"%s","version":"' "$git_status"
  json_escape "$git_version"
  printf '"},"go":{"status":"%s","version":"' "$go_status"
  json_escape "$go_version"
  printf '"},"disk":{"status":"%s","available_kib":"%s"},' \
    "$disk_status" "$disk_available_kib"
  printf '"network":{"status":"%s","reason":"%s"},"proxy":{"status":"%s"}}\n' \
    "$network_status" "$network_reason" "$proxy_status"
else
  printf 'status: %s\n' "$overall_status"
  printf 'os: %s\n' "$os_name"
  printf 'arch: %s\n' "$architecture"
  for command_name in "${known_commands[@]}"; do
    printf '%s: %s\n' "$command_name" "${command_status[$command_name]}"
  done
  printf 'git: %s (%s)\n' "$git_status" "$git_version"
  printf 'go: %s (%s)\n' "$go_status" "$go_version"
  printf 'disk: %s (%s KiB available)\n' "$disk_status" "$disk_available_kib"
  printf 'network: %s (%s)\n' "$network_status" "$network_reason"
  printf 'proxy: %s\n' "$proxy_status"
fi

if [[ "$critical" == true ]]; then
  exit 1
fi
exit 0
