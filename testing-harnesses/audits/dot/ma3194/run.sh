#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3194/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3192/run.exit)" = 0
test "$(git hash-object ma3192/src/zeros3.go)" = "$(cat ma3192/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2400000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3194/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2500MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3194/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3194/src/$n";done
test ! -L ma3194/src/zeros3.go
cp ma3192/src/zeros3.go ma3194/src/zeros3.go
python3 ma3194/build-test.py ma3188/native_test.go ma3194/test-body.in ma3194/src/audit_recovered_frame_test.go
sha256sum -c lr868/archive-inputs.sha256
export MA3192_ROOT="$r"
cd ma3194/src
gofmt -w audit_recovered_frame_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_recovered_frame_test.go ../../lr868/archive-inputs.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3194' -count=1 -timeout=200s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3194' -count=1 -timeout=220s
for p in focus race;do grep -q 'MA3194 exact signed recovered frame' "../raw/$p.log";done
printf '0\n' >../run.exit
