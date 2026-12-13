#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2400 9
test ! -f ma2680/run.exit || exit 0
for n in 2674 2677;do test "$(cat ma$n/run.exit)" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache"
base="$r/ma2674/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2674/raw/engine.blob)"
test "$(git hash-object ma2677/src/zeros3.go)" = "$(cat ma2677/raw/engine.blob)"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2680/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2680_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
export MA2674_CMAKE="$MA2680_CMAKE"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2680/src/;done
python3 ma2680/generate.py "$source" ma2677/src/zeros3.go ma2680/src/zeros3.go ma2680/old_reply_test.go
python3 ma2680/derive-test.py ma2677/branch_reply_test.go ma2680/branch_reply_test.go
gofmt -w ma2680/{old_reply_test.go,branch_reply_test.go,src/zeros3.go}
cp ma2680/{old_reply_test.go,branch_reply_test.go} ma2680/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2680/src/zeros3.go || [[ $? == 1 ]]) >ma2680/sparse-only-sized-branch-replies.patch
git hash-object ma2680/src/zeros3.go >ma2680/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2680/src/{zeros3.go,old_reply_test.go,branch_reply_test.go} "$MA2680_CMAKE");$GOMAXPROCS"
cd ma2680/src
tests='^(TestMA2680SizedBranchReplyMatchesAppend|TestMA2674ExactDispatchAcrossCutovers|TestFB16SignedProjectionReplication)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=150s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2680Branch$' -benchmem -benchtime=55ms -count=5 -timeout=190s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=145s
printf '0\n' >../run.exit
