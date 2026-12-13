#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr796/run.exit || exit 0
test "$(cat ma2683/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2683/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2683/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr796/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" lr796/src/;done
test "$(cat lr794/run.exit)" = 0
export LR790_CMAKE_0="$r/lr735/fixture/cmake-4.3.5.tar.gz" LR790_CMAKE_1="$r/lr735/fixture/cmake-4.3.6.tar.gz" LR790_CURL_1="$r/lr735/fixture/curl-8.24.0.tar.gz"
cp "$source" lr796/src/zeros3.go
python3 lr796/generate.py lr794/aligned_archives_test.go lr796/sparse_archives_test.go
gofmt -w lr796/{sparse_archives_test.go,sparse_align_test.go}
cp lr794/{same_policy_test.go,align_test.go} lr796/{sparse_archives_test.go,sparse_align_test.go} lr796/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr796/src/{zeros3.go,sparse_archives_test.go,sparse_align_test.go,same_policy_test.go,align_test.go} "$LR790_CMAKE_0" "$LR790_CMAKE_1" "$LR790_CURL_1");$GOMAXPROCS"
cd lr796/src
tests='^(TestLR796ExactSparseSolver|TestLR796SparseArchiveSchedules)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=255s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkLR796PlannerOnly$' -benchmem -benchtime=140ms -count=5 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=270s
printf '0\n' >../run.exit
