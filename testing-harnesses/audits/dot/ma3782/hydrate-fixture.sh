#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
f=testing-harnesses/testdata/i1c-git/lab-git.json
sha=c4f8e9d32d32b314d5ffd0c897bec35241e11b92
mkdir -p "upstream/$(dirname "$f")"
if [[ ! -f "upstream/$f" || "$(git hash-object "upstream/$f")" != "$sha" ]];then
 file="$(mktemp "upstream/$(dirname "$f")/.fixture.XXXXXX")"
 trap 'rm -f "$file"' EXIT
 curl -fsS --retry 2 --max-time 30 --max-filesize 67727 \
  "https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/a3312015460ea99e451a681aafd875b38edab760/$f" >"$file"
 test "$(git hash-object "$file")" = "$sha"
 mv -f "$file" "upstream/$f"
fi
test "$(wc -c <"upstream/$f")" = 67727
test "$(git hash-object "upstream/$f")" = "$sha"
printf '%s  %s\n' "$sha" "$f"
