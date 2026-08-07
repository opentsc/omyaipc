#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

for fixture in plan-self-dependency.json plan-cycle.json; do
  output=$(cd -- "$root_dir" && go run ./cmd/schema-check plan "fixtures/schema/invalid/$fixture" 2>&1) && \
    fail "schema-check accepted invalid plan fixture: $fixture"
  grep -Fq 'dependency cycle:' <<<"$output" || \
    fail "schema-check did not report a dependency cycle for: $fixture"
done

printf 'plan cycle CLI fixtures rejected\n'
