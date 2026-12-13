#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2736/run.exit || exit 0
test "$(cat ma2732/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$base/zeros3.go")" = "$(cat ma2729/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2736/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2736/src/;done
python3 ma2736/diagnostic.py "$owner" "$base/zeros3.go" ma2736/src/zeros3.go
python3 ma2736/harness.py ma2732/maintenance_ensemble_test.go ma2736/src/maintenance_ensemble_test.go
gofmt -w ma2736/{small_sampler_test.go,src/zeros3.go,src/maintenance_ensemble_test.go}
cp ma2736/small_sampler_test.go ma2736/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2736/src/{zeros3.go,small_sampler_test.go,maintenance_ensemble_test.go,zeros3_test.go} ma2736/run.sh);$GOMAXPROCS"
cd ma2736/src
run_phase build ../raw/build.log go test -c -o ../tmp/replay .
sha256sum ../tmp/replay >../raw/runner.sha256
run_phase math ../raw/math.log ../tmp/replay -test.v -test.run '^TestMA2736SmallOffsetsExact$' -test.timeout=60s
run_phase bench ../raw/bench.log ../tmp/replay -test.run '^$' -test.bench '^BenchmarkMA2736SmallOffsets$' -test.benchmem -test.benchtime=80ms -test.count=4 -test.timeout=150s
run_phase paired ../raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 5 2 4 3)
 labels=(old-a old-b sampler batch both hybrid)
 arms=(old old sampler batch both hybrid)
 for size in 0 1;do
  for worker in 1 4;do
   for pair in {0..5};do
    for off in "${order[@]}";do
     i=$(((off+pair)%6))
     env MA2736_ARM="${arms[i]}" MA2736_WIDE="$size" MA2732_LANE=raw-pricing MA2732_ARM="${labels[i]}" MA2732_PAIR="$size-$pair" ZEROS3_MAINT_WORKERS="$worker" ../tmp/replay -test.v -test.run "^TestMA2732PackMaintenanceEnsemble$" -test.timeout=100s
    done
   done
  done
 done
 '
printf '0\n' >../run.exit
