#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2826/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2826/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
true
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944

for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2826/src/;done
python3 ma2826/generate.py ma2667/stage/baseline.go ma2826/src/zeros3.go
cp ma2826/retire_test.go ma2826/src/
gofmt -w ma2826/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2826/src/{zeros3.go,retire_test.go})"
(cd ma2826/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2826/tmp/runner ma2826/run.sh)"
core='TestMA2826Ordinals|TestB4OldReadersSurviveRetirement|TestB4OnlineReclaimsDeadData|TestB4DeadDigestReusedDuringPass|TestB4ConcurrentWorkloadDuringPasses'
(cd ma2826/src;run_phase focused ../raw/focused.log env MA2826_MODE=indexed go test -short -v -run "^($core)$" -count=1 -timeout=180s)
run_phase paired ma2826/raw/paired.log bash -c '
set -euo pipefail
for kind in tiny singleton medium large many;do
 for i in {0..5};do
  if ((i%2));then arms=(indexed stock);else arms=(stock indexed);fi
  for a in "${arms[@]}";do
   env MA2826_SHAPE="$kind" MA2826_PAIR="$i" MA2826_MODE="$a" ma2826/tmp/runner -test.v -test.run "^TestMA2826Costs$" -test.timeout=100s
  done
 done
done'
printf '0\n' >ma2826/run.exit
