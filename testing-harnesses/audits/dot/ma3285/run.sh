#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3285/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3278/run.exit)" = 0
test "$(git hash-object ma3278/src/zeros3.go)" = "$(cat ma3278/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1700000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3285/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3285/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3285/src/$n";done
test ! -L ma3285/src/zeros3.go
cp ma3278/src/audit_*_test.go ma3285/src/
python3 ma3285/derive.py ma3278/src/zeros3.go ma3285/src/zeros3.go ma3285/src/audit_capture_density_test.go
python3 - <<'PY'
from pathlib import Path
import re
for p in (Path('ma3285/src/audit_capture_observed_test.go'),Path('ma3285/src/audit_capture_sort_test.go')):
 s=p.read_text()
 s,n=re.subn(r'(func Test[^\n]*\n)',r'\1ma3285ExactReserve.Store(true)\ndefer ma3285ExactReserve.Store(false)\n',s,count=1)
 assert n==1
 p.write_text(s)
PY
cd ma3285/src
gofmt -w zeros3.go audit_*test.go
git hash-object zeros3.go >../raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA3285RootCaptureKeepsAllVisibleSessions|TestMA3278PartSortExact|TestMA3268CleanObservedRun|TestMA3238ActualLooseExpiryReclaim)$' -count=1 -timeout=210s
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkMA3285' -count=3 -benchmem -benchtime=65ms -timeout=300s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA3285RootCaptureKeepsAllVisibleSessions|TestMA3278PartSortExact|TestMA3268CleanObservedRun|TestMA3238ActualLooseExpiryReclaim)$' -count=1 -timeout=240s
for p in focus race; do
 grep -q 'MA3285 exact current' "../raw/$p.log"
 test "$(grep -c 'MA3278 exact rosters=' "../raw/$p.log")" = 4
 grep -q 'MA3268 exact six observed roots' "../raw/$p.log"
done
printf '0\n' >../run.exit
