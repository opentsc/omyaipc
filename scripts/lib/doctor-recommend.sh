doctor_build_recommendations() {
  recommendation_ids=()
  recommendation_severities=()
  recommendation_evidence=()
  recommendation_messages=()
  blocked_found=false
  attention_found=false
  informational_found=false

  doctor_add_recommendation() {
    recommendation_ids+=("$1")
    recommendation_severities+=("$2")
    recommendation_evidence+=("$3")
    recommendation_messages+=("$4")
    case "$2" in
      blocked) blocked_found=true ;;
      attention) attention_found=true ;;
      informational) informational_found=true ;;
    esac
  }

  if [[ "$support_status" == unsupported ]]; then
    doctor_add_recommendation \
      linux-required \
      blocked \
      support-unsupported \
      'The current support facts require Linux.'
  fi
  if [[ "${command_status[opencode]}" == absent ]]; then
    doctor_add_recommendation \
      opencode-prerequisite \
      blocked \
      commands-opencode-absent \
      'OpenCode is not visible in the current facts; it is the first workspace prerequisite.'
  fi
  if [[ "$network_status" != online && "$blocked_found" == false ]]; then
    doctor_add_recommendation \
      network-unavailable \
      attention \
      network-not-online \
      'Network reachability is not online in the current facts.'
  fi
  if [[ ${#gpu_entries[@]} -eq 0 ]]; then
    doctor_add_recommendation \
      gpu-not-detected \
      informational \
      gpus-empty \
      'No GPU facts were detected; no hardware conclusion is made.'
  fi
  if [[ "$memory_total_kib" == unavailable || "$memory_available_kib" == unavailable || \
        "$swap_total_kib" == unavailable || "$swap_free_kib" == unavailable || \
        "$storage_total_kib" == unavailable || "$storage_available_kib" == unavailable || \
        "$storage_status" == unavailable ]]; then
    doctor_add_recommendation \
      facts-incomplete \
      attention \
      memory-or-storage-unavailable \
      'Memory or storage facts are unavailable; the assessment is incomplete.'
  fi

  assessment_status=ok
  if [[ "$blocked_found" == true ]]; then
    assessment_status=blocked
  elif [[ "$attention_found" == true ]]; then
    assessment_status=attention
  elif [[ "$informational_found" == true ]]; then
    assessment_status=informational
  fi
}
