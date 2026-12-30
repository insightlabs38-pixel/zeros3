#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
root="$1";bin="$2";dst="$3";mkdir -p "$dst";w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
for f in "$root"/000*.bin;do cp "$f" "$w/$(basename "$f" .bin)";done
set +e
"$bin/pg_waldump" -p "$w" 00000001000000000000000A 00000001000000000000000E > "$dst/continuous.dump" 2>"$dst/continuous.stderr"
x=$?;set -e;echo "$x" > "$dst/dump.exit"
