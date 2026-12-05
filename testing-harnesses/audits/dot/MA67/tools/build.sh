#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for k in "$@"; do
  mkdir -p "tmp/$k"
  items=$k; [[ "$k" != combined ]] || items=gzip,range,directory,raw,cache
  [[ "$k" != deep ]] || items=gzip,range,directory,raw,cache,storebuild,stream,batch
  [[ "$k" != clippedring ]] || items=gzip,range,directory,raw,cache,ring
  python3 tools/candidates.py base/zeros3.go "tmp/$k/zeros3.go" "$items"
  gofmt -w "tmp/$k/zeros3.go"
  if [[ "$k" != stock ]]; then
    diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "tmp/$k/zeros3.go" > "patches/$k.patch" || test "$?" = 1
  fi
  if [[ -n "${ROOT_TESTS:-}" ]]; then
    for f in "$ROOT_TESTS"/zeros3_*test.go; do
      [[ -f "tmp/$k/${f##*/}" ]] || { ln "$f" "tmp/$k/" || cp "$f" "tmp/$k/"; }
    done
    cp "$ROOT_TESTS/go.mod" "tmp/$k/"
    cp harness/ma67_test.go "tmp/$k/"
    if [[ ",$items," == *,gzip,* ]]; then cp harness/ma67_gzip_edges_test.go "tmp/$k/"; fi
    python3 - "tmp/$k/zeros3.go" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='\t\t\tg.canonSt.CacheHits++\n'
i=s.index(a,s.index('func (g *rgGraph) canonOpts('))+len(a)
p.write_text(s[:i]+'\t\t\tma67CanonProbe(canon)\n'+s[i:])
PY
    ( cd "tmp/$k"; go test -c -o engine.test )
  fi
done
