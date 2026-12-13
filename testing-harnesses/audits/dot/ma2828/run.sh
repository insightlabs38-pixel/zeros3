#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2828/run.exit || exit 0
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2828/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
true
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944

for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2828/src/;done
python3 ma2826/generate.py ma2667/stage/baseline.go ma2828/tmp/inverted.go
python3 ma2828/grouped.py ma2828/tmp/inverted.go ma2828/src/zeros3.go
cp ma2828/retire_test.go ma2828/src/
gofmt -w ma2828/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2828/src/{zeros3.go,retire_test.go})"
(cd ma2828/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2828/tmp/runner ma2828/run.sh)"
core='TestMA2826Ordinals|TestB4OldReadersSurviveRetirement|TestB4OnlineReclaimsDeadData|TestB4DeadDigestReusedDuringPass|TestB4ConcurrentWorkloadDuringPasses'
(cd ma2828/src;run_phase focused ../raw/focused.log env MA2826_MODE=grouped go test -short -v -run "^($core)$" -count=1 -timeout=180s)
retire_pair() {
 local shape="$1" i="$2" j idx
 local -a arms=(stock indexed grouped guarded)
 for j in 0 1 2 3;do
  if ((i%2));then idx=$(((i+4-j)%4));else idx=$(((i+j)%4));fi
  env MA2826_SHAPE="$shape" MA2826_PAIR="$i" MA2826_MODE="${arms[idx]}" ma2828/tmp/runner -test.v -test.run '^TestMA2826Costs$' -test.timeout=120s || return
 done
}
for shape in tiny singleton medium mostly-hot crossover large many;do
 run_audit_pairs ma2828/raw 6 "$shape" retire_pair "$shape"
done
printf '0\n' >ma2828/run.exit
