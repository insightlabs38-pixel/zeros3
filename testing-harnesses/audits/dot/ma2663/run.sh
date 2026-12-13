#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
test ! -f ma2663/run.exit || exit 0
base="$r/ma2508/tmp/base"; original="$r/ma2658/src/zeros3.go"
test "$(git hash-object "$original")" = 344741835c6bc6940fc14c92275758a88a195155
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2663/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2663_curl="$r/lr735/fixture/curl-8.24.0.tar.gz" MA2663_cmake="$r/lr735/fixture/cmake-4.3.6.tar.gz" MA2663_nginx="$r/lr621/corpus/nginx-1.28.3.tar.gz"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2663/src/;done
gofmt -w ma2663/plan_test.go
cp ma2663/plan_test.go ma2663/src/
python3 ma2663/generate.py "$original" ma2663/src/zeros3.go
gofmt -w ma2663/src/zeros3.go
(diff -u --label a/zeros3.go --label b/zeros3.go "$original" ma2663/src/zeros3.go || [[ $? == 1 ]]) >ma2663/single-map.patch
git hash-object ma2663/src/zeros3.go >ma2663/raw/engine.blob
(for f in "$MA2663_curl" "$MA2663_cmake" "$MA2663_nginx";do sha256sum "$f"|sed 's_  .*/_  _';done) >ma2663/raw/fixtures.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2663/src/{zeros3.go,plan_test.go} ma2663/raw/fixtures.sha256);$GOMAXPROCS"
cd ma2663/src
tests='^(TestMA2663ExactPlans|TestDF86DirSyncWindowsMatchPerFile|TestSync_LocalMutationDuringOperationAborts|TestReplicate_SourceOverwrittenDuringReplicationDoesNotProduceMixedRevision|TestDF86ReplicationWindowsOverlap)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=80s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2663Plan$' -benchmem -benchtime=65ms -count=5 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=145s
printf '0\n' >../run.exit
