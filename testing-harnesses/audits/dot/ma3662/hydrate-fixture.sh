#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/upstream"
rel=testing-harnesses/testdata/b2-seek/text.l9.gz
want=a6aa5fa67ead06932039ab37368b85cbb878ae8a
if [[ ! -f "$rel" || "$(git hash-object "$rel")" != "$want" ]];then
 mkdir -p "$(dirname "$rel")"
 tmp=$(mktemp "$(dirname "$rel")/.df107.XXXXXX")
 trap 'rm -f "$tmp"' EXIT
 curl -fsSL --max-time 30 --retry 2 --max-filesize 200000 "https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/4064266c79cff4e8998e370d24894d95fe975aaa/$rel" -o "$tmp"
 test "$(git hash-object "$tmp")" = "$want"
 mv -f "$tmp" "$rel"
fi
git hash-object "$rel"
sha256sum "$rel"
