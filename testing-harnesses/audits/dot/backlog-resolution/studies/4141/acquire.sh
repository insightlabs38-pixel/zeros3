#!/usr/bin/env bash
set -euo pipefail
d="$1";mkdir -p "$d";cd "$(dirname "$0")"
while IFS=$'\t' read -r name url sha size;do
 if ! test -f "$d/$name" || test "$(git hash-object "$d/$name")" != "$sha";then
  curl -fLSs --max-time 45 --retry 1 "$url" -o "$d/$name.part"
  test "$(git hash-object "$d/$name.part")" = "$sha"
  test "$(stat -c %s "$d/$name.part")" = "$size"
  mv "$d/$name.part" "$d/$name"
 fi
 test "$(git hash-object "$d/$name")" = "$sha"
done < producer-sources.tsv
