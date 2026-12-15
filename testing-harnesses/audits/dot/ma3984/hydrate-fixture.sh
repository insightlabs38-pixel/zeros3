#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
f=testing-harnesses/z4/testdata/a4-managed/lab-managed.json.gz
sha=835450741963d83580c19775d3ae8c379cb5f082
mkdir -p "upstream/$(dirname "$f")"
if [[ ! -f "upstream/$f" || "$(git hash-object "upstream/$f")" != "$sha" ]];then
 file="$(mktemp "upstream/$(dirname "$f")/.fixture.XXXXXX")"
 trap 'rm -f "$file"' EXIT
 curl -fsS --retry 2 --max-time 30 --max-filesize 55816 \
  "https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/aad58753eed8bee18da5e77d9fccb7a55d18a853/$f" >"$file"
 test "$(git hash-object "$file")" = "$sha"
 mv -f "$file" "upstream/$f"
fi
test "$(wc -c <"upstream/$f")" = 55816
test "$(git hash-object "upstream/$f")" = "$sha"
printf '%s  %s\n' "$sha" "$f"
