doctor_json_escape() {
  local value=$1
  local result=
  local char code hex index
  for ((index = 0; index < ${#value}; index++)); do
    char=${value:index:1}
    case "$char" in
      \\)
        result+='\\'
        ;;
      '"')
        result+='\"'
        ;;
      *)
        printf -v code '%d' "'$char"
        if ((code < 32)); then
          printf -v hex '%02x' "$code"
          result+="\\u00${hex}"
        else
          result+="$char"
        fi
        ;;
    esac
  done
  printf '%s' "$result"
}

doctor_trim_whitespace() {
  local value=$1
  value=${value#"${value%%[![:space:]]*}"}
  value=${value%"${value##*[![:space:]]}"}
  printf '%s' "$value"
}

doctor_read_os_release_value() {
  local key=$1
  local value=
  if [[ -r "$os_release_file" ]] && command -v awk >/dev/null 2>&1; then
    value=$(awk -F= -v wanted="$key" '
      $1 == wanted {
        value = substr($0, index($0, "=") + 1)
        if (value ~ /^".*"$/) {
          value = substr(value, 2, length(value) - 2)
        }
        print value
        exit
      }
    ' "$os_release_file" 2>/dev/null || true)
  fi
  if [[ -n "$value" ]]; then
    printf '%s' "$value"
  else
    printf 'unavailable'
  fi
}

doctor_read_proc_value() {
  local key=$1
  local value=
  if [[ -r "$proc_root/meminfo" ]] && command -v awk >/dev/null 2>&1; then
    value=$(awk -v wanted="$key" \
      '$1 == wanted ":" && $2 ~ /^[0-9]+$/ {print $2; exit}' \
      "$proc_root/meminfo" 2>/dev/null || true)
  fi
  if [[ -n "$value" ]]; then
    printf '%s' "$value"
  else
    printf 'unavailable'
  fi
}

doctor_read_cpu_model() {
  local value=
  if [[ -r "$proc_root/cpuinfo" ]] && command -v awk >/dev/null 2>&1; then
    value=$(awk -F: '
      {
        key = $1
        gsub(/[[:space:]]/, "", key)
        if (key == "modelname" || key == "Hardware" || key == "Processor") {
          value = $2
          sub(/^[[:space:]]*/, "", value)
          if (value != "") {
            print value
            exit
          }
        }
      }
    ' "$proc_root/cpuinfo" 2>/dev/null || true)
  fi
  if [[ -n "$value" ]]; then
    printf '%s' "$value"
  else
    printf 'unavailable'
  fi
}

doctor_read_cpu_cores() {
  local value=
  if [[ -r "$proc_root/cpuinfo" ]] && command -v awk >/dev/null 2>&1; then
    value=$(awk \
      '/^[[:space:]]*processor[[:space:]]*:/ {count++} END {if (count > 0) print count}' \
      "$proc_root/cpuinfo" 2>/dev/null || true)
  fi
  if [[ ! "$value" =~ ^[0-9]+$ ]] && command -v nproc >/dev/null 2>&1; then
    value=$(nproc --all 2>/dev/null || true)
  fi
  if [[ "$value" =~ ^[0-9]+$ && "$value" -gt 0 ]]; then
    printf '%s' "$value"
  else
    printf 'unavailable'
  fi
}

doctor_append_gpu() {
  local vendor=$1
  local name=$2
  local memory_mib=$3
  local memory_type=$4
  local escaped_vendor escaped_name escaped_memory escaped_type
  escaped_vendor=$(doctor_json_escape "$vendor")
  escaped_name=$(doctor_json_escape "$name")
  escaped_memory=$(doctor_json_escape "$memory_mib")
  escaped_type=$(doctor_json_escape "$memory_type")
  gpu_entries+=("{\"vendor\":\"$escaped_vendor\",\"name\":\"$escaped_name\",\"memory_mib\":\"$escaped_memory\",\"memory_type\":\"$escaped_type\"}")
}
