#!/bin/bash
# F18 dev matrix: one maintained lane per configuration, run sequentially (never two at once).
# usage: run_matrix.sh BIN INGESTED_STORE OUT.jsonl CONFIG...   CONFIG = label|ENV=V,ENV=V|flag flag
set -u
BIN=$1; ING=$2; OUT=$3; shift 3
D=$(cd "$(dirname "$0")" && pwd)
for cfg in "$@"; do
  IFS='|' read -r label envs flags <<<"$cfg"
  work=$(dirname "$ING")/work-$label
  rm -rf "$work"
  envargs=()
  IFS=',' read -ra kv <<<"$envs"
  for e in "${kv[@]}"; do [ -n "$e" ] && envargs+=("$e"); done
  # shellcheck disable=SC2086
  env "${envargs[@]}" python3 -I "$D/engine_lane.py" "$BIN" "$ING" "$work" "$OUT" "$label" -- $flags || echo "lane $label failed" >&2
  rm -rf "$work"
done
