doctor_render_json() {
  printf '{"status":"%s","os":"' "$(doctor_json_escape "$overall_status")"
  doctor_json_escape "$os_name"
  printf '","arch":"'
  doctor_json_escape "$architecture"
  printf '","opencode":"%s","commands":{' "$(doctor_json_escape "${command_status[opencode]}")"
  local first=true command_name gpu_entry recommendation_index
  for command_name in "${known_commands[@]}"; do
    if [[ "$first" == false ]]; then
      printf ','
    fi
    first=false
    printf '"%s":"%s"' \
      "$(doctor_json_escape "$command_name")" \
      "$(doctor_json_escape "${command_status[$command_name]}")"
  done
  printf '},"git":{"status":"%s","version":"' "$(doctor_json_escape "$git_status")"
  doctor_json_escape "$git_version"
  printf '"},"go":{"status":"%s","version":"' "$(doctor_json_escape "$go_status")"
  doctor_json_escape "$go_version"
  printf '"},"disk":{"status":"%s","available_kib":"%s"},' \
    "$(doctor_json_escape "$disk_status")" "$(doctor_json_escape "$disk_available_kib")"
  printf '"network":{"status":"%s","reason":"%s"},' \
    "$(doctor_json_escape "$network_status")" "$(doctor_json_escape "$network_reason")"
  printf '"proxy":{"status":"%s"},' "$(doctor_json_escape "$proxy_status")"
  printf '"support":{"status":"%s","reason":"' "$(doctor_json_escape "$support_status")"
  doctor_json_escape "$support_reason"
  printf '"},"system":{"name":"'
  doctor_json_escape "$system_name"
  printf '","version":"'
  doctor_json_escape "$system_version"
  printf '","kernel":"'
  doctor_json_escape "$system_kernel"
  printf '"},"cpu":{"model":"'
  doctor_json_escape "$cpu_model"
  printf '","cores":"'
  doctor_json_escape "$cpu_cores"
  printf '"},"memory":{"total_kib":"'
  doctor_json_escape "$memory_total_kib"
  printf '","available_kib":"'
  doctor_json_escape "$memory_available_kib"
  printf '","swap_total_kib":"'
  doctor_json_escape "$swap_total_kib"
  printf '","swap_free_kib":"'
  doctor_json_escape "$swap_free_kib"
  printf '"},"storage":{"status":"%s","total_kib":"%s","available_kib":"%s"},"gpus":[' \
    "$(doctor_json_escape "$storage_status")" \
    "$(doctor_json_escape "$storage_total_kib")" \
    "$(doctor_json_escape "$storage_available_kib")"
  first=true
  for gpu_entry in "${gpu_entries[@]}"; do
    [[ "$first" == false ]] && printf ','
    first=false
    printf '%s' "$gpu_entry"
  done
  printf ']'
  if [[ "$recommend_mode" == true ]]; then
    printf ',"assessment":{"rule_id":"builtin-v1","status":"%s"},"recommendations":[' \
      "$(doctor_json_escape "$assessment_status")"
    first=true
    for recommendation_index in "${!recommendation_ids[@]}"; do
      [[ "$first" == false ]] && printf ','
      first=false
      printf '{"id":"%s","severity":"%s","evidence":"%s","message":"' \
        "$(doctor_json_escape "${recommendation_ids[$recommendation_index]}")" \
        "$(doctor_json_escape "${recommendation_severities[$recommendation_index]}")" \
        "$(doctor_json_escape "${recommendation_evidence[$recommendation_index]}")"
      doctor_json_escape "${recommendation_messages[$recommendation_index]}"
      printf '"}'
    done
    printf ']'
  fi
  printf '}\n'
}

doctor_render_text() {
  printf 'status: %s\n' "$overall_status"
  printf 'os: %s\n' "$os_name"
  printf 'arch: %s\n' "$architecture"
  printf 'support: %s (%s)\n' "$support_status" "$support_reason"
  local command_name gpu_entry recommendation_index
  for command_name in "${known_commands[@]}"; do
    printf '%s: %s\n' "$command_name" "${command_status[$command_name]}"
  done
  printf 'git: %s (%s)\n' "$git_status" "$git_version"
  printf 'go: %s (%s)\n' "$go_status" "$go_version"
  printf 'disk: %s (%s KiB available)\n' "$disk_status" "$disk_available_kib"
  printf 'system: %s %s (kernel %s)\n' "$system_name" "$system_version" "$system_kernel"
  printf 'cpu: %s (%s cores)\n' "$cpu_model" "$cpu_cores"
  printf 'memory: %s KiB total, %s KiB available, swap %s/%s KiB free/total\n' \
    "$memory_total_kib" "$memory_available_kib" "$swap_free_kib" "$swap_total_kib"
  printf 'storage: %s (%s KiB total, %s KiB available)\n' \
    "$storage_status" "$storage_total_kib" "$storage_available_kib"
  for gpu_entry in "${gpu_entries[@]}"; do
    printf 'gpu: %s\n' "$gpu_entry"
  done
  printf 'network: %s (%s)\n' "$network_status" "$network_reason"
  printf 'proxy: %s\n' "$proxy_status"
  if [[ "$recommend_mode" == true ]]; then
    printf 'assessment: %s (rule builtin-v1)\n' "$assessment_status"
    for recommendation_index in "${!recommendation_ids[@]}"; do
      printf 'recommendation: [%s] %s - %s (evidence: %s)\n' \
        "${recommendation_severities[$recommendation_index]}" \
        "${recommendation_ids[$recommendation_index]}" \
        "${recommendation_messages[$recommendation_index]}" \
        "${recommendation_evidence[$recommendation_index]}"
    done
  fi
}
