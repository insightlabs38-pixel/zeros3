#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
test ! -f ma2666/run.exit || exit 0
base="$r/ma2508/tmp/base"; original="$r/ma2658/src/zeros3.go"
test "$(git hash-object "$original")" = 344741835c6bc6940fc14c92275758a88a195155
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2666/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2666/src/;done
python3 ma2666/generate.py "$original" ma2666/src/zeros3.go
python3 ma2666/extract-stock.py "$original" ma2666/stock_tree_test.go
gofmt -w ma2666/{sparse_tree_test.go,stock_tree_test.go,src/zeros3.go}
cp ma2666/{sparse_tree_test.go,stock_tree_test.go} ma2666/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$original" ma2666/src/zeros3.go || [[ $? == 1 ]]) >ma2666/banked-projection-tree.patch
git hash-object ma2666/src/zeros3.go >ma2666/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2666/src/{zeros3.go,sparse_tree_test.go,stock_tree_test.go});$GOMAXPROCS"
cd ma2666/src
tests='^(TestMA2666SparseProjectionExactRootWireAndPromotion|TestFB16ProjectionRandomized|TestFB16SignedProjectionReplication|TestFB16ActualOlderPeer)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=160s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2666Tree$' -benchmem -benchtime=70ms -count=5 -timeout=175s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=170s
printf '0\n' >../run.exit
