#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
doctor="$root_dir/scripts/doctor.sh"
fixture_root=$(mktemp -d)
base_bin="$fixture_root/bin"
trap 'rm -rf -- "$fixture_root"' EXIT INT TERM HUP

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

[[ -x "$doctor" ]] || fail "scripts/doctor.sh is missing or not executable"
mkdir -p "$base_bin"
cat >"$base_bin/uname" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
case "${1:-}" in
  -s) printf '%s\n' "${FAKE_UNAME_OS:-Linux}" ;;
  -m) printf 'fixture-arch\n' ;;
  -r) printf 'fixture-kernel\n' ;;
  *) exit 64 ;;
esac
EOF
chmod +x "$base_bin/uname"
cat >"$base_bin/df" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
printf 'Filesystem 1024-blocks Used Available Capacity Mounted on\n'
printf 'fixture 999999 100000 899999 10%% /fixture\n'
EOF
chmod +x "$base_bin/df"

make_fixture() {
  local destination=$1
  mkdir -p "$destination/bin" "$destination/proc/sys/kernel" "$destination/sys/class/drm"
  cp "$base_bin/df" "$destination/bin/df"
  cat >"$destination/bin/nvidia-smi" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
exit 1
EOF
  chmod +x "$destination/bin/nvidia-smi"
  printf 'PRETTY_NAME="Fixture Linux 42"\nNAME="Fixture Linux"\nVERSION_ID="42"\n' \
    >"$destination/os-release"
  printf 'fixture-kernel\n' >"$destination/proc/sys/kernel/osrelease"
  printf 'processor : 0\nmodel name : Fixture CPU\nprocessor : 1\nmodel name : Fixture CPU\n' \
    >"$destination/proc/cpuinfo"
  printf 'MemTotal:       16384 kB\nMemAvailable:    8192 kB\nSwapTotal:       4096 kB\nSwapFree:        2048 kB\n' \
    >"$destination/proc/meminfo"
}

run_fixture() {
  local fixture=$1
  PATH="$fixture/bin:/usr/bin:/bin" \
    OMYAIPC_OFFLINE=1 \
    OMYAIPC_PROC_ROOT="$fixture/proc" \
    OMYAIPC_SYS_ROOT="$fixture/sys" \
    OMYAIPC_OS_RELEASE="$fixture/os-release" \
    "$doctor" --json
}

run_fixture_with_args() {
  local fixture=$1
  shift
  PATH="$fixture/bin:/usr/bin:/bin" \
    OMYAIPC_PROC_ROOT="$fixture/proc" \
    OMYAIPC_SYS_ROOT="$fixture/sys" \
    OMYAIPC_OS_RELEASE="$fixture/os-release" \
    "$doctor" "$@"
}


make_golden_fixture() {
  local destination=$1
  make_fixture "$destination"
  mkdir -p "$destination/bin"
  cp "$base_bin/uname" "$destination/bin/uname"
  cat >"$destination/bin/opencode" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
  chmod +x "$destination/bin/opencode"
  cat >"$destination/bin/curl" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
  chmod +x "$destination/bin/curl"
  cat >"$destination/bin/git" <<'EOF'
#!/usr/bin/env bash
printf 'git version fixture\n'
EOF
  chmod +x "$destination/bin/git"
  cat >"$destination/bin/go" <<'EOF'
#!/usr/bin/env bash
printf 'go version fixture\n'
EOF
  chmod +x "$destination/bin/go"
  for command_name in claude codex paperclip workbuddy ulw pi ollama comfyui paseo; do
    cat >"$destination/bin/$command_name" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
    chmod +x "$destination/bin/$command_name"
  done
}

run_golden_fixture() {
  local fixture=$1
  shift
  env -u HTTPS_PROXY -u https_proxy -u HTTP_PROXY -u http_proxy -u ALL_PROXY -u all_proxy \
    PATH="$fixture/bin:/usr/bin:/bin" \
    OMYAIPC_PROC_ROOT="$fixture/proc" \
    OMYAIPC_SYS_ROOT="$fixture/sys" \
    OMYAIPC_OS_RELEASE="$fixture/os-release" \
    "$doctor" "$@"
}

assert_common_fields() {
  local output=$1
  for field in os arch opencode commands git go disk network proxy support system cpu memory storage gpus; do
    grep -Fq "\"$field\"" <<<"$output" || fail "doctor JSON is missing field: $field"
  done
  for id in opencode claude codex paperclip workbuddy ulw pi ollama comfyui paseo; do
    grep -Fq "\"$id\"" <<<"$output" || fail "doctor JSON is missing command status: $id"
  done
  grep -Fq '"status":"unavailable"' <<<"$output" || fail "offline doctor did not report unavailable network status"
}

linux_fixture="$fixture_root/linux"
make_fixture "$linux_fixture"
mkdir -p "$linux_fixture/bin"
cp "$base_bin/uname" "$linux_fixture/bin/uname"
cat >"$linux_fixture/bin/nvidia-smi" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
exit 1
EOF
chmod +x "$linux_fixture/bin/nvidia-smi"

output=$(run_fixture "$linux_fixture") || fail "Linux fixture doctor returned a non-zero status"
assert_common_fields "$output"
grep -Fq '"support":{"status":"supported"' <<<"$output" || fail "Linux fixture was not marked supported"
grep -Fq '"system":{"name":"Fixture Linux 42","version":"42","kernel":"fixture-kernel"}' <<<"$output" || fail "Linux system fields were not parsed from fixtures"
grep -Fq '"cpu":{"model":"Fixture CPU","cores":"2"}' <<<"$output" || fail "Linux CPU fields were not parsed from fixtures"
grep -Fq '"memory":{"total_kib":"16384","available_kib":"8192","swap_total_kib":"4096","swap_free_kib":"2048"}' \
  <<<"$output" || fail "Linux memory and swap fields were not parsed from fixtures"
grep -Fq '"storage":{"status":"ok","total_kib":"999999","available_kib":"899999"}' \
  <<<"$output" || fail "storage total and available fields were not parsed from fixtures"
grep -Fq '"gpus":[]' <<<"$output" || fail "no-GPU fixture did not report an empty GPU array"

nvidia_fixture="$fixture_root/nvidia"
make_fixture "$nvidia_fixture"
mkdir -p "$nvidia_fixture/bin"
cp "$base_bin/uname" "$nvidia_fixture/bin/uname"
cat >"$nvidia_fixture/bin/nvidia-smi" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
printf 'Fixture NVIDIA GPU, 8192\n'
EOF
chmod +x "$nvidia_fixture/bin/nvidia-smi"
output=$(run_fixture "$nvidia_fixture") || fail "NVIDIA fixture doctor returned a non-zero status"
grep -Fq '"vendor":"nvidia"' <<<"$output" || fail "NVIDIA fixture was not detected through nvidia-smi"
grep -Fq '"memory_mib":"8192"' <<<"$output" || fail "NVIDIA memory was not parsed"

amd_fixture="$fixture_root/amd"
make_fixture "$amd_fixture"
mkdir -p "$amd_fixture/bin" "$amd_fixture/sys/class/drm/card0/device"
cp "$base_bin/uname" "$amd_fixture/bin/uname"
cat >"$amd_fixture/bin/nvidia-smi" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
exit 1
EOF
chmod +x "$amd_fixture/bin/nvidia-smi"
printf '0x1002\n' >"$amd_fixture/sys/class/drm/card0/device/vendor"
printf 'Fixture AMD GPU\n' >"$amd_fixture/sys/class/drm/card0/device/product_name"
printf '4294967296\n' >"$amd_fixture/sys/class/drm/card0/device/mem_info_vram_total"
output=$(run_fixture "$amd_fixture") || fail "AMD fixture doctor returned a non-zero status"
grep -Fq '"vendor":"amd"' <<<"$output" || fail "AMD fixture was not detected through sysfs"
grep -Fq '"memory_mib":"4096"' <<<"$output" || fail "AMD VRAM was not converted to MiB"

gpu_fixture="$fixture_root/intel"
make_fixture "$gpu_fixture"
mkdir -p "$gpu_fixture/bin" "$gpu_fixture/sys/class/drm/card0/device"
cp "$base_bin/uname" "$gpu_fixture/bin/uname"
cat >"$gpu_fixture/bin/nvidia-smi" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
exit 1
EOF
chmod +x "$gpu_fixture/bin/nvidia-smi"
printf '0x8086\n' >"$gpu_fixture/sys/class/drm/card0/device/vendor"
printf 'Fixture Intel GPU\n' >"$gpu_fixture/sys/class/drm/card0/device/product_name"
output=$(run_fixture "$gpu_fixture") || fail "Intel fixture doctor returned a non-zero status"
grep -Fq '"vendor":"intel"' <<<"$output" || fail "Intel fixture was not detected through sysfs"
grep -Fq '"memory_type":"shared"' <<<"$output" || fail "Intel GPU was not marked as shared memory"

fallback_gpu_fixture="$fixture_root/fallback-gpu-names"
make_fixture "$fallback_gpu_fixture"
mkdir -p \
  "$fallback_gpu_fixture/sys/class/drm/card0/device" \
  "$fallback_gpu_fixture/sys/class/drm/card1/device"
printf '0x1002\n' >"$fallback_gpu_fixture/sys/class/drm/card0/device/vendor"
printf '0x8086\n' >"$fallback_gpu_fixture/sys/class/drm/card1/device/vendor"
output=$(run_fixture "$fallback_gpu_fixture") || fail "unnamed GPU fixture doctor returned a non-zero status"
python3 - "$output" <<'PY'
import json
import sys

payload = json.loads(sys.argv[1])
names = {(gpu["vendor"], gpu["name"]) for gpu in payload["gpus"]}
assert ("amd", "AMD GPU") in names
assert ("intel", "Intel GPU") in names
PY

control_fixture="$fixture_root/control-bytes"
make_fixture "$control_fixture"
mkdir -p "$control_fixture/bin" "$control_fixture/sys/class/drm/card0/device"
cp "$base_bin/uname" "$control_fixture/bin/uname"
printf '0x8086\n' >"$control_fixture/sys/class/drm/card0/device/vendor"
printf 'Fixture \001\002\003\004\005\006\007\010\011\012\013\014\015\016\017\020\021\022\023\024\025\026\027\030\031\032\033\034\035\036\037 中文' >"$control_fixture/sys/class/drm/card0/device/product_name"

# DOC-JSON-001: every RFC8259 control byte is escaped; UTF-8 remains intact.
control_output=$(run_fixture "$control_fixture") || fail "control-byte fixture doctor returned a non-zero status"
python3 - "$control_output" <<'PY'
import json
import sys

payload = json.loads(sys.argv[1])
expected_name = "Fixture " + "".join(chr(code) for code in range(1, 32)) + " 中文"
assert payload["gpus"][0]["name"] == expected_name
for code in range(1, 32):
    assert chr(code) not in sys.argv[1]
assert "\\u0001" in sys.argv[1]
assert "\\u001f" in sys.argv[1]
PY

set +e
non_linux_output=$(
  FAKE_UNAME_OS=Darwin \
  PATH="$base_bin:$PATH" \
  OMYAIPC_OFFLINE=1 \
  OMYAIPC_PROC_ROOT="$linux_fixture/proc" \
  OMYAIPC_SYS_ROOT="$linux_fixture/sys" \
  OMYAIPC_OS_RELEASE="$linux_fixture/os-release" \
  "$doctor" --json 2>&1
)
non_linux_status=$?
set -e
[[ $non_linux_status -eq 2 ]] || fail "non-Linux doctor did not return stable unsupported status 2"
grep -Fq '"support":{"status":"unsupported"' <<<"$non_linux_output" || fail "non-Linux response did not report unsupported"
grep -Fq '"network":{"status":"unavailable","reason":"offline"}' <<<"$non_linux_output" || fail "non-Linux response changed offline network semantics"

offline_output=$(OMYAIPC_OFFLINE=1 "$doctor" --json) || fail "offline doctor returned a non-zero status"
grep -Fq '"status":"unavailable"' <<<"$offline_output" || fail "offline doctor did not report unavailable network status"

happy_fixture="$fixture_root/happy"
make_fixture "$happy_fixture"
mkdir -p "$happy_fixture/bin"
cp "$base_bin/uname" "$happy_fixture/bin/uname"
cat >"$happy_fixture/bin/opencode" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
chmod +x "$happy_fixture/bin/opencode"
cat >"$happy_fixture/bin/curl" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
chmod +x "$happy_fixture/bin/curl"

# DOC-REC-001: happy Linux recommendations are deterministic and preserve facts.
happy_first=$(run_fixture_with_args "$happy_fixture" --json --recommend) || fail "happy Linux recommendation fixture returned a non-zero status"
happy_second=$(run_fixture_with_args "$happy_fixture" --recommend --json) || fail "reordered recommendation fixture returned a non-zero status"
[[ "$happy_first" == "$happy_second" ]] || fail "same recommendation fixture was not byte-identical"
python3 - "$happy_first" <<'PY'
import json
import sys

payload = json.loads(sys.argv[1])
assert payload["support"]["status"] == "supported"
assert payload["assessment"] == {"rule_id": "builtin-v1", "status": "informational"}
assert payload["recommendations"] == [
    {
        "id": "gpu-not-detected",
        "severity": "informational",
        "evidence": "gpus-empty",
        "message": "No GPU facts were detected; no hardware conclusion is made.",
    }
]
assert list(payload) == [
    "status", "os", "arch", "opencode", "commands", "git", "go", "disk",
    "network", "proxy", "support", "system", "cpu", "memory", "storage",
    "gpus", "assessment", "recommendations",
]
PY
happy_text=$(run_fixture_with_args "$happy_fixture" --recommend) || fail "human recommendation fixture returned a non-zero status"
grep -Fq 'assessment: informational (rule builtin-v1)' <<<"$happy_text" || fail "human output did not explain assessment"
grep -Fq 'recommendation: [informational] gpu-not-detected - No GPU facts were detected; no hardware conclusion is made.' <<<"$happy_text" || fail "human output did not explain recommendation"

# DOC-REC-002: non-Linux remains blocked and exits 2 after emitting recommendations.
set +e
non_linux_recommend=$(FAKE_UNAME_OS=Darwin run_fixture_with_args "$happy_fixture" --json --recommend 2>&1)
non_linux_status=$?
set -e
[[ $non_linux_status -eq 2 ]] || fail "non-Linux recommendation doctor did not return stable status 2"
python3 - "$non_linux_recommend" <<'PY'
import json
import sys

payload = json.loads(sys.argv[1])
assert payload["support"]["status"] == "unsupported"
assert payload["assessment"] == {"rule_id": "builtin-v1", "status": "blocked"}
assert payload["recommendations"][0]["id"] == "linux-required"
PY

incomplete_fixture="$fixture_root/incomplete"
make_fixture "$incomplete_fixture"
mkdir -p "$incomplete_fixture/bin"
cp "$base_bin/uname" "$incomplete_fixture/bin/uname"
cat >"$incomplete_fixture/bin/df" <<'EOF'
#!/usr/bin/env bash
printf 'Filesystem 1024-blocks Used Available Capacity Mounted on\\n'
EOF
chmod +x "$incomplete_fixture/bin/df"
rm "$incomplete_fixture/proc/meminfo"

incomplete_online_fixture="$fixture_root/incomplete-online"
make_fixture "$incomplete_online_fixture"
mkdir -p "$incomplete_online_fixture/bin"
cp "$base_bin/uname" "$incomplete_online_fixture/bin/uname"
cat >"$incomplete_online_fixture/bin/curl" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
chmod +x "$incomplete_online_fixture/bin/curl"
rm "$incomplete_online_fixture/os-release" "$incomplete_online_fixture/proc/meminfo"

# DOC-STATUS-001: missing proc/os facts warn even when network reachability is online.
incomplete_online_output=$(run_fixture_with_args "$incomplete_online_fixture" --json) || fail "incomplete online fixture doctor returned a non-zero status"
python3 - "$incomplete_online_output" <<'PY'
import json
import sys

payload = json.loads(sys.argv[1])
assert payload["status"] == "warning"
assert payload["network"] == {"status": "online", "reason": "reachable"}
assert payload["system"]["name"] == "unavailable"
assert payload["memory"]["total_kib"] == "unavailable"
PY

# DOC-REC-003: rule ordering is stable and recommendation content is not execution-shaped.
incomplete_output=$(FAKE_UNAME_OS=Darwin run_fixture_with_args "$incomplete_fixture" --recommend --json 2>&1) || {
  status=$?
  [[ $status -eq 2 ]] || fail "incomplete non-Linux fixture returned unexpected status $status"
}
python3 - "$incomplete_output" <<'PY'
import json
import re
import sys

payload = json.loads(sys.argv[1])
recommendations = payload["recommendations"]
assert [item["id"] for item in recommendations] == [
    "linux-required", "opencode-prerequisite", "gpu-not-detected", "facts-incomplete"
]
for item in recommendations:
    assert set(item) == {"id", "severity", "evidence", "message"}
    text = " ".join(item.values()).lower()
    assert not re.search(r"https?://|/home/|/tmp/|`|\\$|\\b(?:curl|wget|sudo|install|execute|apply|rollback|credential|password|token)\\b", text)
assert "network-unavailable" not in [item["id"] for item in recommendations]
PY

# DOC-LIB-001: split libraries preserve byte-identical default and recommendation fixtures.
golden_fixture="$fixture_root/golden"
make_golden_fixture "$golden_fixture"
golden_default=$(OMYAIPC_OFFLINE=1 run_golden_fixture "$golden_fixture" --json) || fail "golden default fixture doctor returned a non-zero status"
golden_recommend=$(run_golden_fixture "$golden_fixture" --json --recommend) || fail "golden recommendation fixture doctor returned a non-zero status"
golden_default_expected=$(<"$root_dir/tests/fixtures/doctor/default.json")
golden_recommend_expected=$(<"$root_dir/tests/fixtures/doctor/recommend.json")
[[ "$golden_default" == "$golden_default_expected" ]] || fail "default Doctor fixture changed byte-for-byte"
[[ "$golden_recommend" == "$golden_recommend_expected" ]] || fail "recommend Doctor fixture changed byte-for-byte"

# DOC-REC-004: default modes stay facts-only unless --recommend is explicit.
default_text_output=$(run_fixture_with_args "$happy_fixture") || fail "default text fixture doctor returned a non-zero status"
grep -Fq 'assessment:' <<<"$default_text_output" && fail "default text mode unexpectedly emitted assessment output"
grep -Fq 'recommendation:' <<<"$default_text_output" && fail "default text mode unexpectedly emitted recommendation output"

default_recommendation_output=$(run_fixture "$happy_fixture") || fail "default fixture doctor returned a non-zero status"
assert_common_fields "$default_recommendation_output"
if grep -Fq '"assessment"' <<<"$default_recommendation_output" || grep -Fq '"recommendations"' <<<"$default_recommendation_output"; then
  fail "default JSON mode unexpectedly emitted recommendation fields"
fi

set +e
"$doctor" --json --json >/dev/null 2>&1
duplicate_json_status=$?
"$doctor" --recommend --recommend >/dev/null 2>&1
duplicate_recommend_status=$?
"$doctor" --unknown >/dev/null 2>&1
unknown_status=$?
set -e
[[ $duplicate_json_status -eq 2 ]] || fail "duplicate --json did not exit 2"
[[ $duplicate_recommend_status -eq 2 ]] || fail "duplicate --recommend did not exit 2"
[[ $unknown_status -eq 2 ]] || fail "unknown flag did not exit 2"

printf 'doctor fixture tests passed\\n'
