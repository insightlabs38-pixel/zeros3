#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2415/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2415/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2415/src/; done
rm -f ma2415/src/zeros3.go
cp "$base/zeros3.go" ma2415/src/
test "$(cat ma2412/run.exit)" = 0
python3 ma2411/generate.py ma2415/src/zeros3.go
python3 ma2412/generate.py ma2415/src/zeros3.go
python3 ma2412/generate-test.py ma2408/ma2408_test.go ma2415/src/ma2412_test.go
python3 ma2411/generate-test.py "$base/zeros3.go" ma2408/ma2408_test.go ma2415/src/ma2411_test.go
cp ma2415/ma2415_test.go ma2415/src/
gofmt -w ma2415/src/{zeros3,ma2411_test,ma2412_test,ma2415_test}.go
cd ma2415/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2411_test.go ma2412_test.go ma2415_test.go);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2415ScheduledWriterWait$' -count=1 -timeout=120s
grep -q '^--- PASS: TestMA2415ScheduledWriterWait' ../raw/native.log
printf '0\n' >../run.exit
