#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr794/run.exit || exit 0
test "$(cat ma2683/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2683/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2683/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr794/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" lr794/src/;done
export LR790_CMAKE_0="$r/lr735/fixture/cmake-4.3.5.tar.gz" LR790_CMAKE_1="$r/lr735/fixture/cmake-4.3.6.tar.gz" LR790_CURL_1="$r/lr735/fixture/curl-8.24.0.tar.gz"
cp "$source" lr794/src/zeros3.go
python3 lr794/generate.py "$source" lr791/pressure_verify_test.go lr794/same_policy_test.go
gofmt -w lr794/{same_policy_test.go,aligned_archives_test.go,align_test.go}
cp lr794/{same_policy_test.go,aligned_archives_test.go,align_test.go} lr794/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr794/src/{zeros3.go,same_policy_test.go,aligned_archives_test.go,align_test.go} "$LR790_CMAKE_0" "$LR790_CMAKE_1" "$LR790_CURL_1");$GOMAXPROCS"
cd lr794/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR794AlignedArchiveVerification$' -count=1 -timeout=275s
run_phase race ../raw/race.log go test -race -short -v -run '^TestLR794AlignedArchiveVerification$/^(rotated-2|aligned-control)$' -count=1 -timeout=265s
printf '0\n' >../run.exit
