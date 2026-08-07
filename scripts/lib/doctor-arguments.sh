doctor_usage() {
  printf 'usage: %s [--json] [--recommend]\n' "$doctor_script_path"
}

doctor_parse_arguments() {
  json_mode=false
  recommend_mode=false
  seen_json=false
  seen_recommend=false
  while (($# > 0)); do
    case "$1" in
      --json)
        if [[ "$seen_json" == true ]]; then
          doctor_usage >&2
          exit 2
        fi
        seen_json=true
        json_mode=true
        ;;
      --recommend)
        if [[ "$seen_recommend" == true ]]; then
          doctor_usage >&2
          exit 2
        fi
        seen_recommend=true
        recommend_mode=true
        ;;
      -h|--help)
        if [[ "$seen_json" == true || "$seen_recommend" == true ]]; then
          doctor_usage >&2
          exit 2
        fi
        doctor_usage
        exit 0
        ;;
      *)
        doctor_usage >&2
        exit 2
        ;;
    esac
    shift
  done
}
