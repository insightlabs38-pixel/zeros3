#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr790/run.exit || exit 0
test "$(cat ma2683/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2683/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2683/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr790/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" lr790/src/;done
export LR790_CURL_0="$r/lr735/fixture/curl-8.23.0.tar.gz" LR790_CURL_1="$r/lr735/fixture/curl-8.24.0.tar.gz"
export LR790_CMAKE_0="$r/lr735/fixture/cmake-4.3.5.tar.gz" LR790_CMAKE_1="$r/lr735/fixture/cmake-4.3.6.tar.gz"
cp "$source" lr790/src/zeros3.go
gofmt -w lr790/real_policy_test.go
cp lr790/real_policy_test.go lr790/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr790/src/{zeros3.go,real_policy_test.go} "$LR790_CURL_0" "$LR790_CURL_1" "$LR790_CMAKE_0" "$LR790_CMAKE_1");$GOMAXPROCS"
cd lr790/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR790RealVerificationSchedules$' -count=1 -timeout=255s
run_phase race ../raw/race.log go test -race -short -v -run '^TestLR790RealVerificationSchedules$/^CURL' -count=1 -timeout=230s
printf '0\n' >../run.exit
