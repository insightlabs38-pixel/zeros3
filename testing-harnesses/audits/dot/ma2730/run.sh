#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2730/run.exit || exit 0
test "$(cat ma2709/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2709/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2709/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2730/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2730/src/;done
python3 ma2730/generate.py "$source" ma2730/src/zeros3.go
gofmt -w ma2730/{cached_index_test.go,src/zeros3.go}
cp ma2730/cached_index_test.go ma2730/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2730/src/zeros3.go || [[ $? == 1 ]]) >ma2730/reuse-verified-pack-index-preflight.patch
git hash-object ma2730/src/zeros3.go >ma2730/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2730/src/{zeros3.go,cached_index_test.go,zeros3_test.go,zeros3_df47_test.go,zeros3_p3_test.go});$GOMAXPROCS"
cd ma2730/src
tests='^(TestMA2730CachedIndexShapeExact|TestRepack_KeepUnchangedChecksReplacement|TestDF47KeepRefusedForDeletedBytes|TestP3_RepackPipelineWritesIdenticalPacks)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=220s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2730RepackShapePreflight$' -benchmem -benchtime=115ms -count=4 -timeout=195s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=215s
printf '0\n' >../run.exit
