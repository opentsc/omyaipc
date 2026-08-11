#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
output_dir="$root_dir/dist/omyaipc-installer"
dry_run=true

usage() {
  printf 'usage: %s [--dry-run] [--output DIRECTORY]\n' "${BASH_SOURCE[0]}"
}

while (($# > 0)); do
  case "$1" in
    --dry-run)
      dry_run=true
      shift
      ;;
    --output)
      [[ $# -ge 2 && -n ${2:-} ]] || { usage >&2; exit 2; }
      output_dir=$2
      dry_run=false
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      usage >&2
      exit 2
      ;;
  esac
done

output_dir=$(realpath -m -- "$output_dir")
if [[ "$output_dir" == "$root_dir" || "$output_dir" == / ]]; then
  printf 'build-installer: unsafe output directory: %s\n' "$output_dir" >&2
  exit 1
fi
if [[ "$dry_run" == true ]]; then
  printf 'build-installer: dry-run output=%s tags=desktop,production,webkit2_41\n' "$output_dir"
  exit 0
fi
if [[ -e "$output_dir" ]]; then
  printf 'build-installer: output already exists: %s\n' "$output_dir" >&2
  exit 1
fi
output_parent=$(dirname -- "$output_dir")
if [[ ! -d "$output_parent" ]]; then
  printf 'build-installer: output parent does not exist: %s\n' "$output_parent" >&2
  exit 1
fi

build_root=$(mktemp -d "/tmp/omyaipc-installer-build.XXXXXX")
package_stage=$(mktemp -d "$output_parent/.omyaipc-installer-package.XXXXXX")
cleanup_build() {
  rm -rf -- "$package_stage"
  rm -rf -- "$build_root"
}
trap cleanup_build EXIT INT TERM HUP
"$root_dir/scripts/export-public.sh" --output "$build_root/payload" >/dev/null

mkdir -p -- "$package_stage/resources/scripts/lib"
CGO_ENABLED=1 go -C "$root_dir" build \
  -tags 'desktop,production,webkit2_41' \
  -trimpath \
  -ldflags '-w -s' \
  -o "$package_stage/omyaipc-installer" \
  ./cmd/installer

cp -- "$root_dir/scripts/doctor.sh" "$package_stage/resources/scripts/doctor.sh"
for library in doctor-arguments.sh doctor-common.sh doctor-probes.sh doctor-recommend.sh doctor-render.sh; do
  cp -- "$root_dir/scripts/lib/$library" "$package_stage/resources/scripts/lib/$library"
done
cp -a -- "$build_root/payload" "$package_stage/resources/payload"
manifest="$package_stage/resources/payload-manifest.sha256"
: >"$manifest"
while IFS= read -r -d '' relative_path; do
  digest=$(sha256sum -- "$package_stage/resources/payload/$relative_path")
  mode=$(stat -c '%a' -- "$package_stage/resources/payload/$relative_path")
  printf '%s %04o  %s\n' "${digest%% *}" "$((8#$mode))" "$relative_path" >>"$manifest"
done < <(find "$package_stage/resources/payload" -type f -printf '%P\0' | sort -z)
cp -- "$root_dir/cmd/installer/frontend/dist/icon.png" "$package_stage/omyaipc-installer.png"
chmod 0755 -- "$package_stage/omyaipc-installer" "$package_stage/resources/scripts/doctor.sh"

desktop_file="$package_stage/OMyAIPC Installer.desktop"
{
  printf '%s\n' '[Desktop Entry]'
  printf '%s\n' 'Type=Application'
  printf '%s\n' 'Name=OMyAIPC Installer'
  printf '%s\n' 'Comment=Install OMyAIPC on this computer'
  printf '%s\n' 'Exec=sh -c "p=\$1; p=\${p#file://}; d=\$(dirname -- \"\$p\"); exec \"\$d/omyaipc-installer\"" sh %k'
  printf 'Icon=%s\n' "$output_dir/omyaipc-installer.png"
  printf '%s\n' 'Terminal=false'
  printf '%s\n' 'Categories=Development;'
} >"$desktop_file"
chmod 0755 -- "$desktop_file"
if ! mv -T --no-clobber -- "$package_stage" "$output_dir"; then
  printf 'build-installer: cannot publish package without replacing output: %s\n' "$output_dir" >&2
  exit 1
fi
package_stage=

printf 'build-installer: built %s\n' "$output_dir/omyaipc-installer"
printf 'build-installer: launcher %s\n' "$output_dir/OMyAIPC Installer.desktop"
