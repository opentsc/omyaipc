#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
injector="$root_dir/scripts/inject-discussion-hash.sh"
source_doc="$root_dir/docs/opentsc-discussion.zh-CN.md"
temporary_root=$(mktemp -d)
trap 'rm -rf -- "$temporary_root"' EXIT INT TERM HUP

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

[[ -x "$injector" ]] || fail "discussion hash injector is missing or not executable"
source_digest=$(sha256sum "$source_doc")
payload="$temporary_root/discussion.md"
second_payload="$temporary_root/discussion-second.md"

"$injector" "$source_doc" "$payload" || fail "discussion hash injection failed"
[[ "$(sha256sum "$source_doc")" == "$source_digest" ]] || fail "source discussion document was modified"

expected_digest=$(grep -vE 'OPENTSC_DISCUSSION_HASH:[0-9a-fA-F]{64}' "$source_doc" | sha256sum | cut -d' ' -f1)
marker_count=$(grep -cE 'OPENTSC_DISCUSSION_HASH:[0-9a-f]{64}' "$payload")
[[ "$marker_count" -eq 2 ]] || fail "expected both discussion markers in publish payload"
mapfile -t markers < <(grep -E 'OPENTSC_DISCUSSION_HASH:[0-9a-f]{64}' "$payload")
for marker in "${markers[@]}"; do
  [[ "$marker" == *"OPENTSC_DISCUSSION_HASH:$expected_digest"* ]] || fail "payload marker does not contain expected digest"
done

"$injector" --verify "$payload" || fail "generated payload failed publication verification"
if "$injector" --verify "$source_doc" >/dev/null 2>&1; then
  fail "source placeholder unexpectedly passed publication verification"
fi

"$injector" "$source_doc" "$second_payload" || fail "second discussion hash injection failed"
cmp -s "$payload" "$second_payload" || fail "discussion hash injection was not deterministic"

printf 'discussion hash tests passed\n'
