#!/usr/bin/env bash
set -euo pipefail

destination=${1:?destination is required}
rm -rf -- "$destination"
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
