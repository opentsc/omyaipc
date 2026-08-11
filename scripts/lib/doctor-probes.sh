doctor_collect_facts() {
  os_name=unknown
  architecture=unknown
  critical=false
  if os_name=$(uname -s 2>/dev/null) && architecture=$(uname -m 2>/dev/null); then
    :
  else
    critical=true
  fi

  support_status=unsupported
  support_reason=linux-only
  if [[ "$os_name" == Linux && "$critical" == false ]]; then
    support_status=supported
  else
    critical=true
    if [[ "$os_name" == unknown ]]; then
      support_reason=unavailable
    fi
  fi

  known_commands=(opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo)
  declare -gA command_status=()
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
    go_version=$(GOTOOLCHAIN=local go version 2>/dev/null | head -n 1 || true)
    [[ -n "$go_version" ]] || go_version=unavailable
  fi

  disk_status=unavailable
  disk_available_kib=unavailable
  storage_total_kib=unavailable
  if command -v df >/dev/null 2>&1; then
    local disk_report
    disk_report=$(df -Pk "$root_dir" 2>/dev/null || true)
    disk_available_kib=$(awk 'NR > 1 {print $4; exit}' <<<"$disk_report" || true)
    storage_total_kib=$(awk 'NR > 1 {print $2; exit}' <<<"$disk_report" || true)
    if [[ "$disk_available_kib" =~ ^[0-9]+$ ]]; then
      disk_status=ok
    else
      disk_available_kib=unavailable
    fi
    [[ "$storage_total_kib" =~ ^[0-9]+$ ]] || storage_total_kib=unavailable
  fi

  system_name=unavailable
  system_version=unavailable
  system_kernel=unavailable
  cpu_model=unavailable
  cpu_cores=unavailable
  memory_total_kib=unavailable
  memory_available_kib=unavailable
  swap_total_kib=unavailable
  swap_free_kib=unavailable
  storage_status=$disk_status
  storage_available_kib=$disk_available_kib
  gpu_entries=()
  if [[ "$support_status" == supported ]]; then
    system_name=$(doctor_read_os_release_value PRETTY_NAME)
    if [[ "$system_name" == unavailable ]]; then
      system_name=$(doctor_read_os_release_value NAME)
    fi
    system_version=$(doctor_read_os_release_value VERSION_ID)
    if [[ "$system_version" == unavailable ]]; then
      system_version=$(doctor_read_os_release_value VERSION)
    fi
    if [[ -r "$proc_root/sys/kernel/osrelease" ]]; then
      system_kernel=$(<"$proc_root/sys/kernel/osrelease")
    elif system_kernel=$(uname -r 2>/dev/null); then
      :
    else
      system_kernel=unavailable
    fi
    [[ -n "$system_kernel" ]] || system_kernel=unavailable
    cpu_model=$(doctor_read_cpu_model)
    cpu_cores=$(doctor_read_cpu_cores)
    memory_total_kib=$(doctor_read_proc_value MemTotal)
    memory_available_kib=$(doctor_read_proc_value MemAvailable)
    if [[ "$memory_available_kib" == unavailable ]]; then
      memory_available_kib=$(doctor_read_proc_value MemFree)
    fi
    swap_total_kib=$(doctor_read_proc_value SwapTotal)
    swap_free_kib=$(doctor_read_proc_value SwapFree)

    if command -v nvidia-smi >/dev/null 2>&1; then
      local nvidia_output gpu_name gpu_memory
      nvidia_output=$(nvidia-smi --query-gpu=name,memory.total --format=csv,noheader,nounits 2>/dev/null || true)
      while IFS=, read -r gpu_name gpu_memory; do
        gpu_name=$(doctor_trim_whitespace "${gpu_name:-}")
        gpu_memory=$(doctor_trim_whitespace "${gpu_memory:-}")
        [[ -n "$gpu_name" ]] || continue
        [[ "$gpu_name" == name ]] && continue
        gpu_memory=${gpu_memory%% *}
        if [[ ! "$gpu_memory" =~ ^[0-9]+([.][0-9]+)?$ ]]; then
          gpu_memory=unavailable
        fi
        doctor_append_gpu nvidia "$gpu_name" "$gpu_memory" dedicated
      done <<< "$nvidia_output"
    fi

    shopt -s nullglob
    local drm_devices device_path gpu_vendor gpu_name name_file gpu_memory vram_bytes
    drm_devices=("$sys_root"/class/drm/card*/device)
    for device_path in "${drm_devices[@]}"; do
      [[ -r "$device_path/vendor" ]] || continue
      gpu_vendor=$(<"$device_path/vendor")
      gpu_vendor=${gpu_vendor,,}
      gpu_name=
      for name_file in product_name name label; do
        if [[ -r "$device_path/$name_file" ]]; then
          gpu_name=$(<"$device_path/$name_file")
          [[ -n "$gpu_name" ]] && break
        fi
      done
      case "$gpu_vendor" in
        0x1002|1002)
          [[ -n "$gpu_name" ]] || gpu_name='AMD GPU'
          gpu_memory=unavailable
          if [[ -r "$device_path/mem_info_vram_total" ]]; then
            vram_bytes=$(<"$device_path/mem_info_vram_total")
            if [[ "$vram_bytes" =~ ^[0-9]+$ ]]; then
              gpu_memory=$((vram_bytes / 1024 / 1024))
            fi
          fi
          doctor_append_gpu amd "$gpu_name" "$gpu_memory" dedicated
          ;;
        0x8086|8086)
          [[ -n "$gpu_name" ]] || gpu_name=Intel GPU
          doctor_append_gpu intel "$gpu_name" unavailable shared
          ;;
      esac
    done
    shopt -u nullglob
  fi

  proxy_status=unconfigured
  local proxy_variable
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
        --connect-timeout 4 --max-time 10 "$network_url" >/dev/null 2>&1; then
      network_status=online
      network_reason=reachable
    else
      network_reason=unreachable
    fi
  elif command -v wget >/dev/null 2>&1; then
    if wget --spider --quiet --timeout=10 "$network_url" >/dev/null 2>&1; then
      network_status=online
      network_reason=reachable
    else
      network_reason=unreachable
    fi
  else
    network_reason=no-client
  fi

  collection_complete=true
  [[ "$system_name" != unavailable ]] || collection_complete=false
  [[ "$system_version" != unavailable ]] || collection_complete=false
  [[ "$system_kernel" != unavailable ]] || collection_complete=false
  [[ "$cpu_model" != unavailable ]] || collection_complete=false
  [[ "$cpu_cores" != unavailable ]] || collection_complete=false
  [[ "$memory_total_kib" != unavailable ]] || collection_complete=false
  [[ "$memory_available_kib" != unavailable ]] || collection_complete=false
  [[ "$swap_total_kib" != unavailable ]] || collection_complete=false
  [[ "$swap_free_kib" != unavailable ]] || collection_complete=false
  [[ "$storage_status" != unavailable ]] || collection_complete=false
  [[ "$storage_total_kib" != unavailable ]] || collection_complete=false
  [[ "$storage_available_kib" != unavailable ]] || collection_complete=false

  overall_status=ok
  if [[ "$critical" == true || "$collection_complete" == false || "$network_status" != online ]]; then
    overall_status=warning
  fi
}
