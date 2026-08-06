#!/usr/bin/env bash
set -euo pipefail

destination=${1:?destination is required}
rm -rf -- "$destination"
mkdir -p "$destination"
git -C "$destination" init --quiet --initial-branch=main
git -C "$destination" config user.name 'OMyAIPC Fixture'
git -C "$destination" config user.email 'fixture@example.invalid'

mkdir -p "$destination/logs" "$destination/.omo"
credential="sk-""FAKECREDENTIALVALUE123456789"
user_name="local-""fixture-user"
host_name="fixture"".local"
ip_address=$(printf '%s.%s.%s.%s' 192 168 50 17)
home_path=$(printf '/%s/%s/%s' home "$user_name" state)
printf 'api%s%s\n' '_' "key=$credential" > "$destination/snapshot.txt"
printf 'username: %s\nhostname: %s\naddress: %s\nstate_path: %s\n' \
  "$user_name" "$host_name" "$ip_address" "$home_path" >> "$destination/snapshot.txt"
printf 'raw session record\n' > "$destination/logs/session.log"
printf 'private inventory\n' > "$destination/.omo/inventory.md"
git -C "$destination" add -A
git -C "$destination" commit --quiet -m 'unsafe fixture seed'

rm -rf -- "$destination/logs" "$destination/.omo" "$destination/snapshot.txt"
printf 'current safe fixture\n' > "$destination/README.md"
git -C "$destination" add -A
git -C "$destination" commit --quiet -m 'remove unsafe fixture data'
printf '%s\n' "$destination"
