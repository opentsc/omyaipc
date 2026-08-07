#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
doctor_script_path=${BASH_SOURCE[0]}
proc_root=${OMYAIPC_PROC_ROOT:-/proc}
sys_root=${OMYAIPC_SYS_ROOT:-/sys}
os_release_file=${OMYAIPC_OS_RELEASE:-/etc/os-release}

source "$root_dir/scripts/lib/doctor-arguments.sh"
source "$root_dir/scripts/lib/doctor-common.sh"
source "$root_dir/scripts/lib/doctor-probes.sh"
source "$root_dir/scripts/lib/doctor-recommend.sh"
source "$root_dir/scripts/lib/doctor-render.sh"

doctor_parse_arguments "$@"

if [[ ! -d "$root_dir" || ! -d "$root_dir/scripts" ]]; then
  printf 'doctor: malformed project root\n' >&2
  exit 2
fi

doctor_collect_facts
doctor_build_recommendations
if [[ "$json_mode" == true ]]; then
  doctor_render_json
else
  doctor_render_text
fi

if [[ "$support_status" == unsupported ]]; then
  exit 2
fi
if [[ "$critical" == true ]]; then
  exit 1
fi
exit 0
