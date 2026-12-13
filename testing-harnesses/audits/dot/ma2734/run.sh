#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2734/run.exit || exit 0
test "$(cat ma2729/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2734/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2734/src/;done
python3 ma2734/generate.py "$owner" ma2734/src/zeros3.go
gofmt -w ma2734/{reconcile_test.go,src/zeros3.go}
cp ma2734/reconcile_test.go ma2734/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2734/src/zeros3.go || [[ $? == 1 ]]) >ma2734/reconcile-repack-pack-identities.patch
git hash-object ma2734/src/zeros3.go >ma2734/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2734/src/{zeros3.go,reconcile_test.go,zeros3_test.go,zeros3_df47_test.go,zeros3_p3_test.go});$GOMAXPROCS"
cd ma2734/src
tests='^(TestMA2734(ReconciliationExact|PhysicalIdenticalAndChanged)|TestRepack_KeepUnchangedChecksReplacement|TestLocality_RepackKeepsSurvivorsInSourceOrder|TestP3_RepackPipelineWritesIdenticalPacks)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=230s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2734CarryReconcile$' -benchmem -benchtime=110ms -count=4 -timeout=195s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=215s
printf '0\n' >../run.exit
