#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2719/run.exit || exit 0
test "$(cat ma2709/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2709/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2709/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2719/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2719/src/;done
python3 ma2719/generate.py "$source" ma2719/src/zeros3.go
gofmt -w ma2719/{select_packs_test.go,src/zeros3.go}
cp ma2719/select_packs_test.go ma2719/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2719/src/zeros3.go || [[ $? == 1 ]]) >ma2719/bounded-repack-pack-selection.patch
git hash-object ma2719/src/zeros3.go >ma2719/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2719/src/{zeros3.go,select_packs_test.go,zeros3_test.go,zeros3_df72_test.go});$GOMAXPROCS"
cd ma2719/src
tests='^(TestMA2719StableRepackSelection|TestMA2719WideRepackAppliesExactly|TestRepack_SourcePackLimitAcrossReopen|TestRepack_ControlledUtilizationMatrix|TestDF20RepackMinBenefit|TestDF72RepackRawMinBenefit)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=220s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2719SourceLimit$' -benchmem -benchtime=115ms -count=4 -timeout=195s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=215s
printf '0\n' >../run.exit
