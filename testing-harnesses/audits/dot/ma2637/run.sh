#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2637/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2637/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2626/src/zeros3.go)" = 125ba05c01451c4912ca0ee98dc4fb9c3e105be0
for name in baseline src; do
 for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" "ma2637/$name/";done
 cp ma2601/original/zeros3_df88_test.go ma2637/ma2637_test.go "ma2637/$name/"
 gofmt -w "ma2637/$name/ma2637_test.go"
done
cp ma2626/src/zeros3.go ma2637/baseline/
python3 ma2637/patch.py ma2626/src/zeros3.go ma2637/src/zeros3.go
gofmt -w ma2637/src/zeros3.go
git hash-object ma2637/src/zeros3.go >ma2637/raw/engine.blob
launch_baseline() {
 local rc=0
 go test -short -v -run '^TestMA2637NativeReplicaPreservesNewerGeneration$' -count=2 -timeout=205s || rc=$?
 printf 'MA2637 test_exit=%d\n' "$rc"
}
bind() { export AUDIT_INPUT_KEY="$(go version);$(sha256sum {zeros3,zeros3_df88_test,ma2637_test}.go);$GOMAXPROCS"; }
(cd ma2637/baseline;bind;run_phase before ../raw/baseline.log launch_baseline;test "$(grep -c 'MA2637 lane=' ../raw/baseline.log)" = 8)
cd ma2637/src
bind
tests='^(TestMA2637NativeReplicaPreservesNewerGeneration|TestDF86ReplicationWindowsOverlap|TestDF86ReplicationWindowFailureFallsBack)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=2 -timeout=205s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=205s
printf '0\n' >../run.exit
