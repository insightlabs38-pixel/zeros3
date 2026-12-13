#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2829/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2829/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
true
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944

for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2829/src/;done
python3 ma2829/generate.py ma2667/stage/baseline.go ma2829/src/zeros3.go
cp ma2829/swap_test.go ma2829/src/
gofmt -w ma2829/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2829/src/{zeros3.go,swap_test.go})"
(cd ma2829/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2829/tmp/runner ma2829/run.sh)"
(cd ma2829/src
 core='TestMA2829NoPhysicalRetirement|TestB4OldReadersSurviveRetirement|TestB4OnlineReclaimsDeadData|TestB4DeadDigestReusedDuringPass|TestB4ConcurrentWorkloadDuringPasses'
 run_phase stock ../raw/stock.log env MA2829_MODE=stock ../tmp/runner -test.v -test.run '^TestMA2829NoPhysicalRetirement$' -test.timeout=120s
 run_phase candidate ../raw/candidate.log env MA2829_MODE=no-empty ../tmp/runner -test.v -test.run "^($core)$" -test.timeout=180s
 run_phase race ../raw/race.log env MA2829_MODE=no-empty go test -race -short -v -run "^($core)$" -count=1 -timeout=280s
)
printf '0\n' >ma2829/run.exit
