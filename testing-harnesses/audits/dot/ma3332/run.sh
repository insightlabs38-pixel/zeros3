#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3332/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3327/run.exit)" = 0
owner=ma3306/upstream/zeros3.go
test "$(git hash-object "$owner")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p ma3332/{src,tmp,raw}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3332/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3306/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3332/src/; done
python3 ma3327/generate.py "$owner" ma3332/src/zeros3.go
python3 - <<'PY'
from pathlib import Path
p=Path("ma3327/ma3327_test.go")
s=p.read_text()
for x,y in (("make([]string,384)","make([]string,3072)"),("range 24","range 192"),('Prefix:"g/0"','Prefix:"g/"')):
    assert s.count(x)==1,x
    s=s.replace(x,y)
s=s.replace("MA3327","MA3332")
Path("ma3332/src/audit_wide_plan_test.go").write_text(s)
PY
cd ma3332/src
gofmt -w zeros3.go audit_wide_plan_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../run.sh zeros3.go audit_wide_plan_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3332StreamingPlanCheckpointOverlay$' -count=1 -timeout=230s
test "$(grep -c 'MA3332 sample' ../raw/focus.log)" = 54
test "$(grep -c 'MA3332 exact' ../raw/focus.log)" = 1
printf '0\n' >../run.exit
