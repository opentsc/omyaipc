#!/usr/bin/env bash
set -euo pipefail

marker='OPENTSC_DISCUSSION_HASH:'
marker_pattern='OPENTSC_DISCUSSION_HASH:[0-9a-fA-F]{64}'
zero_pattern='OPENTSC_DISCUSSION_HASH:0{64}'

usage() {
  printf 'usage: %s <source-document> <publish-copy>\n' "${BASH_SOURCE[0]}"
  printf '       %s --verify <publish-copy>\n' "${BASH_SOURCE[0]}"
}

fail() {
  printf 'discussion-hash: %s\n' "$1" >&2
  exit 1
}

marker_count() {
  grep -cE "$marker_pattern" "$1" || true
}

digest_without_markers() {
  grep -vE "$marker_pattern" "$1" | sha256sum | cut -d' ' -f1
}

verify_payload() {
  local payload=$1
  [[ -f "$payload" ]] || fail "publish copy does not exist: $payload"
  local count
  count=$(marker_count "$payload")
  [[ "$count" -gt 0 ]] || fail "no complete discussion marker found"
  local expected hash
  expected=$(digest_without_markers "$payload")
  mapfile -t hashes < <(grep -oE "$marker_pattern" "$payload" | sed "s/^$marker//" | sort -u)
  [[ ${#hashes[@]} -eq 1 ]] || fail "discussion markers do not agree"
  hash=${hashes[0]}
  [[ "$hash" != 0000000000000000000000000000000000000000000000000000000000000000 ]] || \
    fail "all-zero discussion marker is not publishable"
  [[ "$hash" == "$expected" ]] || fail "discussion marker does not match document digest"
}

if [[ ${1:-} == --verify ]]; then
  [[ $# -eq 2 ]] || { usage >&2; exit 2; }
  verify_payload "$2"
  exit 0
fi

[[ $# -eq 2 ]] || { usage >&2; exit 2; }
source_document=$1
publish_copy=$2
[[ -f "$source_document" ]] || fail "source document does not exist: $source_document"
if [[ -e "$publish_copy" && "$source_document" -ef "$publish_copy" ]]; then
  fail "source document and publish copy must differ"
fi

count=$(marker_count "$source_document")
[[ "$count" -gt 0 ]] || fail "source document has no complete discussion marker"
zero_count=$(grep -cE "$zero_pattern" "$source_document" || true)
[[ "$zero_count" -eq "$count" ]] || fail "source document markers must remain explicit zero placeholders"

digest=$(digest_without_markers "$source_document")
temporary_copy=$(mktemp "${publish_copy}.tmp.XXXXXX")
cleanup() {
  rm -f -- "$temporary_copy"
}
trap cleanup EXIT INT TERM HUP
sed -E "s/(OPENTSC_DISCUSSION_HASH:)0{64}/\\1$digest/g" "$source_document" >"$temporary_copy"
mv -- "$temporary_copy" "$publish_copy"
trap - EXIT INT TERM HUP
verify_payload "$publish_copy"
