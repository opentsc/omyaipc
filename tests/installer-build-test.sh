#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
builder="$root_dir/scripts/build-installer.sh"

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

[[ -x "$builder" ]] || fail 'installer builder is missing or not executable'
output=$($builder --dry-run)
[[ "$output" == *'dry-run'* ]] || fail 'default build did not remain dry-run'
[[ "$output" == *'desktop,production,webkit2_41'* ]] || fail 'build tags are incomplete'

existing=$(mktemp -d)
build_root=$(mktemp -d)
package_dir="$build_root/package"
trap 'rm -rf -- "$existing" "$build_root"' EXIT INT TERM HUP
set +e
result=$($builder --output "$existing" 2>&1)
status=$?
set -e
[[ $status -ne 0 ]] || fail 'builder accepted an existing output directory'
[[ "$result" == *'output already exists'* ]] || fail 'existing output used the wrong rejection'

$builder --output "$package_dir" >/dev/null
[[ -x "$package_dir/omyaipc-installer" ]] || fail 'production installer executable is missing'
[[ -x "$package_dir/OMyAIPC Installer.desktop" ]] || fail 'desktop launcher is missing or not executable'
[[ -s "$package_dir/omyaipc-installer.png" ]] || fail 'PNG application icon is missing'
[[ ! -e "$package_dir/omyaipc-installer.svg" ]] || fail 'retired SVG icon is still packaged'
[[ -x "$package_dir/resources/scripts/doctor.sh" ]] || fail 'packaged Doctor is missing or not executable'
[[ -d "$package_dir/resources/payload" ]] || fail 'public OMyAIPC payload is missing'
[[ -s "$package_dir/resources/payload-manifest.sha256" ]] || fail 'payload manifest is missing or empty'
desktop_content=$(<"$package_dir/OMyAIPC Installer.desktop")
[[ "$desktop_content" == *'%k'* ]] || fail 'desktop launcher is not relative to its own package location'
exec_line=$(printf '%s\n' "$desktop_content" | sed -n '/^Exec=/p')
[[ "$exec_line" != *"$package_dir/omyaipc-installer"* ]] || fail 'desktop launcher Exec captured the build output path'
[[ "$desktop_content" == *"Icon=$package_dir/omyaipc-installer.png"* ]] || fail 'desktop launcher does not use the packaged PNG icon'
[[ "$desktop_content" != *'Icon=system-software-install'* ]] || fail 'desktop launcher still uses the generic system installer icon'
if command -v desktop-file-validate >/dev/null 2>&1; then
  desktop_validation=$(desktop-file-validate "$package_dir/OMyAIPC Installer.desktop" 2>&1) \
    || fail "desktop launcher is invalid: $desktop_validation"
  [[ -z "$desktop_validation" ]] || fail "desktop launcher emitted validation diagnostics: $desktop_validation"
fi
(
  cd /
  OMYAIPC_OFFLINE=1 "$package_dir/resources/scripts/doctor.sh" --json
) | jq -e '.status and .support and .system and (.gpus | type == "array")' >/dev/null \
  || fail 'packaged Doctor did not produce the required JSON outside the repository'
OMYAIPC_TEST_INSTALLER_PACKAGE="$package_dir" go -C "$root_dir" test ./internal/workspace -run '^TestPackagedPayloadInstalls' >/dev/null \
  || fail 'packaged public workspace did not install in isolation'

printf 'installer build contract tests passed\n'
