#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4340/run.exit || exit 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
mkdir -p ma4340/{src,raw}
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false" GO111MODULE=off
python3 - <<'PY'
from pathlib import Path
s=Path('ma3984/upstream/zeros3.go').read_text()
a=s.index('type xmlContent struct');b=s.index('\n}',a)+2
p=Path('ma4340/heap.go.template').read_text()
assert p.count('/* OWNER_ROW */')==1
Path('ma4340/src/heap_test.go').write_text(p.replace('/* OWNER_ROW */',s[a:b]))
PY
cd ma4340/src
gofmt -w heap_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum heap_test.go);$GOMAXPROCS;standalone-lifetime"
run_phase focus ../raw/focus.log go test -v -count=1 -timeout=60s
run_phase race ../raw/race.log go test -race -v -count=1 -timeout=90s
for p in focus race;do
 grep -q 'MA4340 exact active authority rows 1600 of 160000' "../raw/$p.log"
 test "$(grep -c 'MA4340 heap' "../raw/$p.log")" = 16
done
printf '0\n' >../run.exit
