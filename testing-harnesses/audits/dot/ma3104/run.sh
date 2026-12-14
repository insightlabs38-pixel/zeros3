#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3104/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3104/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3104/src/;done
test ! -L ma3104/src/zeros3.go
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
python3 ma3104/generate.py ma3044/upstream/zeros3.go ma3104/src/zeros3.go
cp ma3104/dirty_test.go ma3104/src/audit_dirty_test.go
gofmt -w ma3104/src/audit_dirty_test.go
cd ma3104/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_dirty_test.go);$GOMAXPROCS"
targets='^(TestMA3104ExactGraph|TestDF49GraphMatchesFullScan|TestDF49GraphRebuildsOnBrokenPremise|TestDF49GraphTransientRoots|TestDF49GraphConcurrentWrites)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -timeout=700s -count=1
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -timeout=880s -count=1
for p in focus race;do
 grep -q 'MA3104 exact live graph epochs=12' "../raw/$p.log"
 test "$(grep -c MA3104_EPOCH "../raw/$p.log")" = 12
done
printf '0\n' >../run.exit
