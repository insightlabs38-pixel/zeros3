#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2397/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2397/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
. ./run-tools/run_build_phase.sh
export AUDIT_BUILD_TMP="$tmp"
test "$(cat ma2393/run.exit)" = 0
test "$(git hash-object ma2397/src/zeros3.go)" = 2ed3ed5aa6d4274537196f9d4a4d506d3b6cee8b
test -s ma2397/raw/focus.log.focus.sha256
grep -q '^--- PASS: TestDF84WindowedReuseExact' ma2397/raw/focus.log
set -- ma2397/raw/race.log.race.attempt.*
attempt="$1"
grep -q '^panic: test timed out after 3m0s' "$attempt"
if grep -q '^WARNING: DATA RACE' "$attempt"; then exit 5; fi
grep -E '^--- PASS: (TestMA2397CleanAnchorStaging|TestDF84WinPoolConcurrent) ' "$attempt" >ma2397/raw/race-prior-pass.txt
test "$(wc -l <ma2397/raw/race-prior-pass.txt)" = 2
base="$PWD/recovery-df84-85-1e83878"
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2397/df84-85-packed-window-anchor-staging.patch
cmp "$tmp/zeros3.go" ma2397/src/zeros3.go
cd ma2397/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2397_test.go "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase race-finish ../raw/race-finish.log go test -race -short -v -run '^TestDF84FrameSumsMemo$' -count=1 -timeout=65s
grep -q '^--- PASS: TestDF84FrameSumsMemo' ../raw/race-finish.log
for arch in amd64 arm64; do
 audit_linux_build_phase "$arch" "../raw/build-$arch.log"
done
printf '0\n' >../run.exit
