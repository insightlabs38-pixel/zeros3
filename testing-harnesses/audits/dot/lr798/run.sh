#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr798/run.exit || exit 0
test "$(cat ma2683/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2683/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2683/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr798/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" lr798/src/;done
test "$(cat lr796/run.exit)" = 0
export LR790_CMAKE_0="$r/lr735/fixture/cmake-4.3.5.tar.gz" LR790_CMAKE_1="$r/lr735/fixture/cmake-4.3.6.tar.gz" LR790_CURL_1="$r/lr735/fixture/curl-8.24.0.tar.gz"
cp "$source" lr798/src/zeros3.go
python3 lr798/generate.py lr796/sparse_archives_test.go lr798/paired_verify_test.go
gofmt -w lr798/paired_verify_test.go
cp lr794/same_policy_test.go lr796/sparse_align_test.go lr794/align_test.go lr798/paired_verify_test.go lr798/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr798/src/{zeros3.go,paired_verify_test.go,same_policy_test.go,sparse_align_test.go,align_test.go} "$LR790_CMAKE_0" "$LR790_CMAKE_1" "$LR790_CURL_1");$GOMAXPROCS"
cd lr798/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR798PairedVerificationPlanningAndReads$' -count=1 -timeout=275s
printf '0\n' >../run.exit
